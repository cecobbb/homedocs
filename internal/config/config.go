package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Addr               string
	DataDir            string
	BaseURL            string
	SecretKey          []byte
	MaxUploadBytes     int64
	GDriveClientID     string
	GDriveClientSecret string
	CookieSecure       bool
	GeminiAPIKey       string
	GeminiModel        string
	GeminiBaseURL      string
}

// Load reads configuration from environment variables, creating the data directory
// and auto-generating a persistent secret key if one is not configured.
func Load() (*Config, error) {
	addr := envOrDefault("HOMEDOCS_ADDR", ":8080")
	dataDir := envOrDefault("HOMEDOCS_DATA_DIR", "./data")
	baseURL := strings.TrimRight(envOrDefault("HOMEDOCS_BASE_URL", "http://localhost:8080"), "/")

	if err := os.MkdirAll(dataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create data dir %q: %w", dataDir, err)
	}

	secretKey, err := loadOrCreateSecretKey(os.Getenv("HOMEDOCS_SECRET_KEY"), dataDir)
	if err != nil {
		return nil, err
	}

	maxUploadMB := 25
	if raw := strings.TrimSpace(os.Getenv("HOMEDOCS_MAX_UPLOAD_MB")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("invalid HOMEDOCS_MAX_UPLOAD_MB %q: must be a positive integer", raw)
		}
		maxUploadMB = v
	}

	cookieSecure := strings.HasPrefix(strings.ToLower(baseURL), "https://")
	if raw := strings.TrimSpace(os.Getenv("HOMEDOCS_COOKIE_SECURE")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return nil, fmt.Errorf("invalid HOMEDOCS_COOKIE_SECURE %q: %w", raw, err)
		}
		cookieSecure = v
	}

	geminiAPIKey := envOrDefault("HOMEDOCS_GEMINI_API_KEY", strings.TrimSpace(os.Getenv("GEMINI_API_KEY")))
	geminiModel := envOrDefault("HOMEDOCS_GEMINI_MODEL", "gemini-3.8-flash")
	geminiBaseURL := strings.TrimRight(envOrDefault("HOMEDOCS_GEMINI_BASE_URL", "https://generativelanguage.googleapis.com"), "/")

	return &Config{
		Addr:               addr,
		DataDir:            dataDir,
		BaseURL:            baseURL,
		SecretKey:          secretKey,
		MaxUploadBytes:     int64(maxUploadMB) * 1024 * 1024,
		GDriveClientID:     strings.TrimSpace(os.Getenv("HOMEDOCS_GDRIVE_CLIENT_ID")),
		GDriveClientSecret: strings.TrimSpace(os.Getenv("HOMEDOCS_GDRIVE_CLIENT_SECRET")),
		CookieSecure:       cookieSecure,
		GeminiAPIKey:       geminiAPIKey,
		GeminiModel:        geminiModel,
		GeminiBaseURL:      geminiBaseURL,
	}, nil
}

// DBPath returns the SQLite database file path inside DataDir.
func (c *Config) DBPath() string {
	return filepath.Join(c.DataDir, "homedocs.db")
}

// UploadsDir returns the local fallback uploads directory path inside DataDir.
func (c *Config) UploadsDir() string {
	return filepath.Join(c.DataDir, "uploads")
}

// GDriveRedirectURL returns the OAuth2 callback URL for Google Drive.
func (c *Config) GDriveRedirectURL() string {
	return c.BaseURL + "/api/v1/gdrive/callback"
}

func envOrDefault(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func loadOrCreateSecretKey(envVal, dataDir string) ([]byte, error) {
	trimmed := strings.TrimSpace(envVal)
	if trimmed != "" {
		return decodeSecretKey(trimmed)
	}

	keyPath := filepath.Join(dataDir, "secret.key")
	if data, err := os.ReadFile(keyPath); err == nil {
		return decodeSecretKey(strings.TrimSpace(string(data)))
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read secret key %q: %w", keyPath, err)
	}

	rawKey := make([]byte, 32)
	if _, err := rand.Read(rawKey); err != nil {
		return nil, fmt.Errorf("generate secret key: %w", err)
	}

	encoded := hex.EncodeToString(rawKey)
	if err := os.WriteFile(keyPath, []byte(encoded+"\n"), 0o600); err != nil {
		return nil, fmt.Errorf("write secret key %q: %w", keyPath, err)
	}

	return rawKey, nil
}

func decodeSecretKey(raw string) ([]byte, error) {
	if b, err := hex.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding,
		base64.RawStdEncoding,
		base64.URLEncoding,
		base64.RawURLEncoding,
	} {
		if b, err := enc.DecodeString(raw); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	return nil, fmt.Errorf("secret key must be 32 bytes encoded as 64-char hex or base64")
}
