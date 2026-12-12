package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cecobbb/homedocs/internal/api"
	"github.com/cecobbb/homedocs/internal/config"
	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/repo"
	"github.com/cecobbb/homedocs/internal/storage"
	"github.com/cecobbb/homedocs/web"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("load config", "err", err)
		os.Exit(1)
	}

	sqlDB, err := db.Open(cfg.DBPath())
	if err != nil {
		logger.Error("open database", "err", err)
		os.Exit(1)
	}
	defer func() { _ = sqlDB.Close() }()

	repository := repo.New(sqlDB)

	localStore, err := storage.NewLocalStorage(cfg.UploadsDir())
	if err != nil {
		logger.Error("init local storage", "err", err)
		os.Exit(1)
	}

	gdriveMgr := storage.NewGDriveManager(storage.GDriveConfig{
		ClientID:     cfg.GDriveClientID,
		ClientSecret: cfg.GDriveClientSecret,
		RedirectURL:  cfg.GDriveRedirectURL(),
		SecretKey:    cfg.SecretKey,
		Repo:         repository,
	})
	storageRouter := storage.NewRouter(localStore, gdriveMgr, repository)

	distFS, err := web.DistFS()
	if err != nil {
		logger.Error("load embedded web assets", "err", err)
		os.Exit(1)
	}

	handler := api.NewServer(cfg, repository, storageRouter, gdriveMgr, distFS, logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Prune expired sessions periodically
	go func() {
		_ = repository.PruneExpiredSessions(ctx)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = repository.PruneExpiredSessions(ctx)
			}
		}
	}()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 15 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("HomeDocs server starting",
			"addr", cfg.Addr,
			"data_dir", cfg.DataDir,
			"gdrive_configured", gdriveMgr.IsConfigured(),
			"gemini_ai_configured", cfg.GeminiAPIKey != "",
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			logger.Error("server exited with error", "err", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		logger.Info("shutting down gracefully")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "err", err)
		}
	}
}
