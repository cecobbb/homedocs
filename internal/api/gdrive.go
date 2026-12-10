package api

import (
	"errors"
	"net/http"
	"net/url"
	"time"

	"github.com/cecobbb/homedocs/internal/crypto"
	"github.com/cecobbb/homedocs/internal/storage"
)

func (s *Server) handleGDriveStatus(w http.ResponseWriter, r *http.Request) {
	st, err := s.gdrive.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get Google Drive status")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleGDriveAuthURL(w http.ResponseWriter, r *http.Request) {
	if !s.gdrive.IsConfigured() {
		writeError(w, http.StatusBadRequest, storage.ErrDriveNotConfigured.Error())
		return
	}

	state, err := crypto.GenerateToken(24)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to generate OAuth state")
		return
	}
	if err := s.repo.CreateOAuthState(r.Context(), state, 10*time.Minute); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to persist OAuth state")
		return
	}

	authURL, err := s.gdrive.AuthURL(state)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": authURL})
}

func (s *Server) handleGDriveCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if errMsg := q.Get("error"); errMsg != "" {
		http.Redirect(w, r, "/settings?gdrive=error&msg="+url.QueryEscape(errMsg), http.StatusFound)
		return
	}

	state := q.Get("state")
	code := q.Get("code")
	if state == "" || code == "" {
		http.Redirect(w, r, "/settings?gdrive=error&msg="+url.QueryEscape("missing code or state"), http.StatusFound)
		return
	}

	valid, err := s.repo.ConsumeOAuthState(r.Context(), state)
	if err != nil || !valid {
		http.Redirect(w, r, "/settings?gdrive=error&msg="+url.QueryEscape("invalid or expired OAuth state"), http.StatusFound)
		return
	}

	if _, err := s.gdrive.HandleCallback(r.Context(), code); err != nil {
		s.logger.Error("gdrive callback failed", "err", err)
		http.Redirect(w, r, "/settings?gdrive=error&msg="+url.QueryEscape("failed to connect Google Drive"), http.StatusFound)
		return
	}

	http.Redirect(w, r, "/settings?gdrive=connected", http.StatusFound)
}

func (s *Server) handleGDriveDisconnect(w http.ResponseWriter, r *http.Request) {
	if err := s.gdrive.Disconnect(r.Context()); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to disconnect Google Drive")
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGDriveMigrateLocal(w http.ResponseWriter, r *http.Request) {
	migrated, err := s.storage.MigrateLocalToGDrive(r.Context())
	if err != nil {
		if errors.Is(err, storage.ErrDriveNotConfigured) || errors.Is(err, storage.ErrDriveNotConnected) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"migrated": migrated})
}
