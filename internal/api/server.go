package api

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/cecobbb/homedocs/internal/config"
	"github.com/cecobbb/homedocs/internal/repo"
	"github.com/cecobbb/homedocs/internal/storage"
)

const sessionCookieName = "homedocs_session"

type Server struct {
	cfg     *config.Config
	repo    *repo.Repo
	storage *storage.Router
	gdrive  *storage.GDriveManager
	distFS  fs.FS
	logger  *slog.Logger
	limiter *rateLimiter
}

func NewServer(
	cfg *config.Config,
	r *repo.Repo,
	sr *storage.Router,
	gd *storage.GDriveManager,
	distFS fs.FS,
	logger *slog.Logger,
) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	s := &Server{
		cfg:     cfg,
		repo:    r,
		storage: sr,
		gdrive:  gd,
		distFS:  distFS,
		logger:  logger,
		limiter: newRateLimiter(15, time.Minute),
	}

	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("GET /api/v1/health", s.handleHealth)
	mux.HandleFunc("GET /api/v1/auth/status", s.handleAuthStatus)
	mux.HandleFunc("POST /api/v1/auth/setup", s.withCSRF(s.handleAuthSetup))
	mux.HandleFunc("POST /api/v1/auth/login", s.withCSRF(s.handleAuthLogin))
	mux.HandleFunc("POST /api/v1/auth/logout", s.withCSRF(s.handleAuthLogout))

	// Protected routes
	mux.HandleFunc("PUT /api/v1/auth/password", s.withAuth(s.withCSRF(s.handleChangePassword)))

	mux.HandleFunc("GET /api/v1/dashboard", s.withAuth(s.handleDashboard))

	mux.HandleFunc("GET /api/v1/items", s.withAuth(s.handleListItems))
	mux.HandleFunc("POST /api/v1/items", s.withAuth(s.withCSRF(s.handleCreateItem)))
	mux.HandleFunc("GET /api/v1/items/{id}", s.withAuth(s.handleGetItem))
	mux.HandleFunc("PUT /api/v1/items/{id}", s.withAuth(s.withCSRF(s.handleUpdateItem)))
	mux.HandleFunc("DELETE /api/v1/items/{id}", s.withAuth(s.withCSRF(s.handleDeleteItem)))
	mux.HandleFunc("POST /api/v1/items/{id}/archive", s.withAuth(s.withCSRF(s.handleArchiveItem)))
	mux.HandleFunc("POST /api/v1/items/{id}/renew", s.withAuth(s.withCSRF(s.handleRenewItem)))

	mux.HandleFunc("POST /api/v1/items/{id}/attachments", s.withAuth(s.withCSRF(s.handleUploadAttachment)))
	mux.HandleFunc("GET /api/v1/attachments/{id}/content", s.withAuth(s.handleDownloadAttachment))
	mux.HandleFunc("DELETE /api/v1/attachments/{id}", s.withAuth(s.withCSRF(s.handleDeleteAttachment)))

	mux.HandleFunc("GET /api/v1/scan/status", s.withAuth(s.handleScanStatus))
	mux.HandleFunc("POST /api/v1/scan", s.withAuth(s.withCSRF(s.handleAIScan)))

	mux.HandleFunc("GET /api/v1/categories", s.withAuth(s.handleListCategories))
	mux.HandleFunc("POST /api/v1/categories", s.withAuth(s.withCSRF(s.handleCreateCategory)))
	mux.HandleFunc("PUT /api/v1/categories/{id}", s.withAuth(s.withCSRF(s.handleUpdateCategory)))
	mux.HandleFunc("DELETE /api/v1/categories/{id}", s.withAuth(s.withCSRF(s.handleDeleteCategory)))

	mux.HandleFunc("GET /api/v1/tags", s.withAuth(s.handleListTags))
	mux.HandleFunc("POST /api/v1/tags", s.withAuth(s.withCSRF(s.handleCreateTag)))
	mux.HandleFunc("DELETE /api/v1/tags/{id}", s.withAuth(s.withCSRF(s.handleDeleteTag)))

	mux.HandleFunc("GET /api/v1/settings", s.withAuth(s.handleGetSettings))
	mux.HandleFunc("PUT /api/v1/settings", s.withAuth(s.withCSRF(s.handleUpdateSettings)))

	mux.HandleFunc("GET /api/v1/gdrive/status", s.withAuth(s.handleGDriveStatus))
	mux.HandleFunc("GET /api/v1/gdrive/auth-url", s.withAuth(s.handleGDriveAuthURL))
	mux.HandleFunc("GET /api/v1/gdrive/callback", s.withAuth(s.handleGDriveCallback))
	mux.HandleFunc("POST /api/v1/gdrive/disconnect", s.withAuth(s.withCSRF(s.handleGDriveDisconnect)))
	mux.HandleFunc("POST /api/v1/gdrive/migrate-local", s.withAuth(s.withCSRF(s.handleGDriveMigrateLocal)))

	// Catch unknown /api/ paths cleanly as JSON 404, serve embedded SPA otherwise
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "endpoint not found")
	})
	mux.HandleFunc("/", s.serveSPA)

	return s.recoverMiddleware(s.loggingMiddleware(s.securityHeadersMiddleware(mux)))
}

func (s *Server) serveSPA(w http.ResponseWriter, r *http.Request) {
	if s.distFS == nil {
		http.NotFound(w, r)
		return
	}

	reqPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if reqPath == "" || reqPath == "." {
		reqPath = "index.html"
	}

	if info, err := fs.Stat(s.distFS, reqPath); err == nil && !info.IsDir() {
		if strings.HasPrefix(reqPath, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else if reqPath == "index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.FileServer(http.FS(s.distFS)).ServeHTTP(w, r)
		return
	}

	// SPA history fallback: serve index.html for client-side routes
	indexBytes, err := fs.ReadFile(s.distFS, "index.html")
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(indexBytes)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func mapRepoErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repo.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, repo.ErrConflict):
		writeError(w, http.StatusConflict, "already exists")
	case errors.Is(err, repo.ErrAlreadySetup):
		writeError(w, http.StatusConflict, "household account already exists")
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MB JSON body cap
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload: "+err.Error())
		return false
	}
	return true
}

type rateLimiter struct {
	mu      sync.Mutex
	limit   int
	window  time.Duration
	entries map[string][]time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:   limit,
		window:  window,
		entries: make(map[string][]time.Time),
	}
}

func (rl *rateLimiter) allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-rl.window)

	rl.mu.Lock()
	defer rl.mu.Unlock()

	hits := rl.entries[key]
	kept := hits[:0]
	for _, ts := range hits {
		if ts.After(cutoff) {
			kept = append(kept, ts)
		}
	}
	if len(kept) >= rl.limit {
		rl.entries[key] = kept
		return false
	}
	rl.entries[key] = append(kept, now)
	return true
}
