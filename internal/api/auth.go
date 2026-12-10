package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cecobbb/homedocs/internal/crypto"
	"github.com/cecobbb/homedocs/internal/repo"
)

const sessionTTL = 30 * 24 * time.Hour

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.repo.UserCount(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check auth status")
		return
	}

	resp := map[string]any{
		"setupComplete": count > 0,
		"authenticated": false,
	}

	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		if user, err := s.repo.GetSessionUser(r.Context(), crypto.HashToken(cookie.Value)); err == nil {
			resp["authenticated"] = true
			resp["username"] = user.Username
		}
	}

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleAuthSetup(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("setup:" + clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too many attempts, please wait a minute")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	username := strings.TrimSpace(req.Username)
	if len(username) < 2 || len(username) > 64 {
		writeError(w, http.StatusBadRequest, "username must be between 2 and 64 characters")
		return
	}
	if len(req.Password) < 8 || len(req.Password) > 128 {
		writeError(w, http.StatusBadRequest, "password must be between 8 and 128 characters")
		return
	}

	hash, err := crypto.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}

	user, err := s.repo.SetupSingleUser(r.Context(), username, hash)
	if err != nil {
		if errors.Is(err, repo.ErrAlreadySetup) {
			writeError(w, http.StatusConflict, "household account is already set up")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create account")
		return
	}

	if err := s.issueSessionCookie(w, r, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"setupComplete": true,
		"authenticated": true,
		"username":      user.Username,
	})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	if !s.limiter.allow("login:" + clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "too many login attempts, please wait a minute")
		return
	}

	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	user, err := s.repo.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	ok, err := crypto.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "invalid username or password")
		return
	}

	if err := s.issueSessionCookie(w, r, user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create session")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"username":      user.Username,
	})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		_ = s.repo.DeleteSession(r.Context(), crypto.HashToken(cookie.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.isSecureRequest(r),
	})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	user := userFromContext(r.Context())
	var req struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	ok, err := crypto.VerifyPassword(req.CurrentPassword, user.PasswordHash)
	if err != nil || !ok {
		writeError(w, http.StatusUnauthorized, "current password is incorrect")
		return
	}
	if len(req.NewPassword) < 8 || len(req.NewPassword) > 128 {
		writeError(w, http.StatusBadRequest, "new password must be between 8 and 128 characters")
		return
	}

	newHash, err := crypto.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to hash password")
		return
	}
	if err := s.repo.UpdatePassword(r.Context(), user.ID, newHash); err != nil {
		mapRepoErr(w, err)
		return
	}

	if cookie, err := r.Cookie(sessionCookieName); err == nil && cookie.Value != "" {
		_ = s.repo.DeleteOtherSessions(r.Context(), user.ID, crypto.HashToken(cookie.Value))
	}

	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) issueSessionCookie(w http.ResponseWriter, r *http.Request, userID string) error {
	rawToken, err := crypto.GenerateToken(32)
	if err != nil {
		return err
	}
	expiresAt := time.Now().UTC().Add(sessionTTL)
	if err := s.repo.CreateSession(r.Context(), crypto.HashToken(rawToken), userID, expiresAt); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    rawToken,
		Path:     "/",
		Expires:  expiresAt,
		MaxAge:   int(sessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   s.isSecureRequest(r),
	})
	return nil
}

func (s *Server) isSecureRequest(r *http.Request) bool {
	if s.cfg.CookieSecure {
		return true
	}
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}
