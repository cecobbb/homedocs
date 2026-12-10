package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cecobbb/homedocs/internal/models"
	"github.com/oklog/ulid/v2"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(uploadsDir string) (*LocalStorage, error) {
	if err := os.MkdirAll(uploadsDir, 0o750); err != nil {
		return nil, fmt.Errorf("create uploads dir %q: %w", uploadsDir, err)
	}
	return &LocalStorage{baseDir: uploadsDir}, nil
}

func (l *LocalStorage) Upload(_ context.Context, _ string, fileName, _ string, r io.Reader) (*UploadResult, error) {
	safeName := SanitizeFileName(fileName)
	storedName := ulid.Make().String() + "_" + safeName
	fullPath := filepath.Join(l.baseDir, storedName)

	f, err := os.OpenFile(fullPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, fmt.Errorf("create local file: %w", err)
	}

	n, copyErr := io.Copy(f, r)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("write local file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(fullPath)
		return nil, fmt.Errorf("close local file: %w", closeErr)
	}

	return &UploadResult{
		Backend:   models.StorageBackendLocal,
		LocalPath: storedName,
		SizeBytes: n,
	}, nil
}

func (l *LocalStorage) Open(_ context.Context, att *models.Attachment) (io.ReadCloser, error) {
	fullPath, err := l.resolvePath(att.LocalPath)
	if err != nil {
		return nil, err
	}
	return os.Open(fullPath)
}

func (l *LocalStorage) Trash(_ context.Context, att *models.Attachment) error {
	if att.LocalPath == "" {
		return nil
	}
	fullPath, err := l.resolvePath(att.LocalPath)
	if err != nil {
		return err
	}
	if err := os.Remove(fullPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (l *LocalStorage) resolvePath(rel string) (string, error) {
	cleanRel := filepath.Clean(rel)
	if cleanRel == "." || cleanRel == ".." || filepath.IsAbs(cleanRel) || strings.HasPrefix(cleanRel, "..") {
		return "", fmt.Errorf("invalid local attachment path %q", rel)
	}
	full := filepath.Join(l.baseDir, cleanRel)
	absBase, err := filepath.Abs(l.baseDir)
	if err != nil {
		return "", err
	}
	absFull, err := filepath.Abs(full)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absFull, absBase+string(filepath.Separator)) {
		return "", fmt.Errorf("path escapes uploads dir: %q", rel)
	}
	return full, nil
}
