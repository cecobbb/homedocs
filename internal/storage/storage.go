package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/cecobbb/homedocs/internal/models"
	"github.com/cecobbb/homedocs/internal/repo"
)

var (
	ErrDriveNotConfigured = errors.New("google drive OAuth credentials are not configured")
	ErrDriveNotConnected  = errors.New("google drive is not connected")
)

type UploadResult struct {
	Backend          string
	DriveFileID      string
	DriveWebViewLink string
	LocalPath        string
	SizeBytes        int64
}

type Provider interface {
	Upload(ctx context.Context, itemType, fileName, mimeType string, r io.Reader) (*UploadResult, error)
	Open(ctx context.Context, att *models.Attachment) (io.ReadCloser, error)
	Trash(ctx context.Context, att *models.Attachment) error
}

// Router routes uploads to Google Drive when connected or LocalStorage as fallback,
// and routes reads/deletes according to each attachment's recorded backend.
type Router struct {
	Local  *LocalStorage
	GDrive *GDriveManager
	Repo   *repo.Repo
}

func NewRouter(local *LocalStorage, gdrive *GDriveManager, r *repo.Repo) *Router {
	return &Router{
		Local:  local,
		GDrive: gdrive,
		Repo:   r,
	}
}

func (rt *Router) Upload(ctx context.Context, itemType, fileName, mimeType string, r io.Reader) (*UploadResult, error) {
	if rt.GDrive != nil && rt.GDrive.IsConnected(ctx) {
		return rt.GDrive.Upload(ctx, itemType, fileName, mimeType, r)
	}
	return rt.Local.Upload(ctx, itemType, fileName, mimeType, r)
}

func (rt *Router) Open(ctx context.Context, att *models.Attachment) (io.ReadCloser, error) {
	switch att.StorageBackend {
	case models.StorageBackendGDrive:
		if rt.GDrive == nil {
			return nil, ErrDriveNotConnected
		}
		return rt.GDrive.Open(ctx, att)
	case models.StorageBackendLocal:
		return rt.Local.Open(ctx, att)
	default:
		return nil, fmt.Errorf("unknown storage backend %q", att.StorageBackend)
	}
}

func (rt *Router) Trash(ctx context.Context, att *models.Attachment) error {
	switch att.StorageBackend {
	case models.StorageBackendGDrive:
		if rt.GDrive == nil {
			return nil
		}
		return rt.GDrive.Trash(ctx, att)
	case models.StorageBackendLocal:
		return rt.Local.Trash(ctx, att)
	default:
		return fmt.Errorf("unknown storage backend %q", att.StorageBackend)
	}
}

func (rt *Router) MigrateLocalToGDrive(ctx context.Context) (int, error) {
	if rt.GDrive == nil || !rt.GDrive.IsConfigured() {
		return 0, ErrDriveNotConfigured
	}
	if !rt.GDrive.IsConnected(ctx) {
		return 0, ErrDriveNotConnected
	}

	locals, err := rt.Repo.ListLocalAttachments(ctx)
	if err != nil {
		return 0, err
	}

	migrated := 0
	for _, rec := range locals {
		att := rec.Attachment
		rc, err := rt.Local.Open(ctx, &att)
		if err != nil {
			return migrated, fmt.Errorf("open local attachment %s: %w", att.ID, err)
		}

		res, err := rt.GDrive.Upload(ctx, rec.ItemType, att.FileName, att.MimeType, rc)
		_ = rc.Close()
		if err != nil {
			return migrated, fmt.Errorf("upload attachment %s to Google Drive: %w", att.ID, err)
		}

		if err := rt.Repo.UpdateAttachmentToGDrive(ctx, att.ID, res.DriveFileID, res.DriveWebViewLink); err != nil {
			return migrated, fmt.Errorf("update attachment %s record: %w", att.ID, err)
		}

		_ = rt.Local.Trash(ctx, &att)
		migrated++
	}
	return migrated, nil
}

// SanitizeFileName strips directory segments and unsafe characters, preserving the extension.
func SanitizeFileName(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		return "file"
	}

	clean := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '/' || r == '\\' || r == 0 {
			return '_'
		}
		return r
	}, base)

	if len(clean) > 180 {
		ext := filepath.Ext(clean)
		stem := strings.TrimSuffix(clean, ext)
		if len(ext) > 20 {
			ext = ext[:20]
		}
		if len(stem) > 180-len(ext) {
			stem = stem[:180-len(ext)]
		}
		clean = stem + ext
	}
	if clean == "" || clean == "." || clean == ".." {
		return "file"
	}
	return clean
}
