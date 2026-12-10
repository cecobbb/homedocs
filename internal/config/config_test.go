package config

import (
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAutoGeneratesAndReloadsSecretKey(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOMEDOCS_DATA_DIR", dir)
	t.Setenv("HOMEDOCS_SECRET_KEY", "")
	t.Setenv("HOMEDOCS_BASE_URL", "https://docs.example.com/")

	cfg1, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(cfg1.SecretKey) != 32 {
		t.Fatalf("expected 32-byte secret key, got %d", len(cfg1.SecretKey))
	}
	if cfg1.BaseURL != "https://docs.example.com" {
		t.Fatalf("expected trailing slash trimmed, got %q", cfg1.BaseURL)
	}
	if !cfg1.CookieSecure {
		t.Fatalf("expected CookieSecure=true for https base URL")
	}

	info, err := os.Stat(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatalf("stat secret.key: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 perms on secret.key, got %o", info.Mode().Perm())
	}

	cfg2, err := Load()
	if err != nil {
		t.Fatalf("second Load() error = %v", err)
	}
	if hex.EncodeToString(cfg1.SecretKey) != hex.EncodeToString(cfg2.SecretKey) {
		t.Fatalf("expected reloaded secret key to match generated key")
	}
}

func TestLoadExplicitKeys(t *testing.T) {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i + 1)
	}

	t.Run("hex", func(t *testing.T) {
		t.Setenv("HOMEDOCS_DATA_DIR", t.TempDir())
		t.Setenv("HOMEDOCS_SECRET_KEY", hex.EncodeToString(raw))
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if hex.EncodeToString(cfg.SecretKey) != hex.EncodeToString(raw) {
			t.Fatalf("key mismatch")
		}
	})

	t.Run("base64", func(t *testing.T) {
		t.Setenv("HOMEDOCS_DATA_DIR", t.TempDir())
		t.Setenv("HOMEDOCS_SECRET_KEY", base64.StdEncoding.EncodeToString(raw))
		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error = %v", err)
		}
		if hex.EncodeToString(cfg.SecretKey) != hex.EncodeToString(raw) {
			t.Fatalf("key mismatch")
		}
	})

	t.Run("invalid", func(t *testing.T) {
		t.Setenv("HOMEDOCS_DATA_DIR", t.TempDir())
		t.Setenv("HOMEDOCS_SECRET_KEY", "too-short")
		if _, err := Load(); err == nil {
			t.Fatalf("expected error for invalid secret key")
		}
	})
}
