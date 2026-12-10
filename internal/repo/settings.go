package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/cecobbb/homedocs/internal/models"
)

const (
	SettingDefaultWarningDays     = "default_warning_days"
	SettingDefaultCurrency        = "default_currency"
	SettingTimezone               = "timezone"
	SettingGDriveOAuthTokenEnc    = "gdrive_oauth_token_enc"
	SettingGDriveAccountEmail     = "gdrive_account_email"
	SettingGDriveRootFolderID     = "gdrive_root_folder_id"
	SettingGDriveDocsFolderID     = "gdrive_docs_folder_id"
	SettingGDriveWarrantiesFolder = "gdrive_warranties_folder_id"
)

func (r *Repo) GetSetting(ctx context.Context, key string) (string, error) {
	var val string
	err := r.db.QueryRowContext(ctx, `SELECT value_json FROM app_settings WHERE key = ?`, key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", fmt.Errorf("get setting %q: %w", key, err)
	}
	return val, nil
}

func (r *Repo) SetSetting(ctx context.Context, key, valueJSON string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO app_settings (key, value_json, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value_json = excluded.value_json, updated_at = excluded.updated_at
	`, key, valueJSON, now)
	if err != nil {
		return fmt.Errorf("set setting %q: %w", key, err)
	}
	return nil
}

func (r *Repo) DeleteSetting(ctx context.Context, key string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM app_settings WHERE key = ?`, key)
	return err
}

func (r *Repo) GetAppSettings(ctx context.Context) (models.AppSettings, error) {
	settings := models.AppSettings{
		DefaultWarningDays: []int{30, 7, 1},
		DefaultCurrency:    "USD",
		Timezone:           "UTC",
	}

	if raw, err := r.GetSetting(ctx, SettingDefaultWarningDays); err == nil {
		var days []int
		if json.Unmarshal([]byte(raw), &days) == nil {
			if norm := models.NormalizeWarningDays(days); len(norm) > 0 {
				settings.DefaultWarningDays = norm
			}
		}
	} else if !errors.Is(err, ErrNotFound) {
		return settings, err
	}

	if raw, err := r.GetSetting(ctx, SettingDefaultCurrency); err == nil {
		var cur string
		if json.Unmarshal([]byte(raw), &cur) == nil && cur != "" {
			settings.DefaultCurrency = cur
		}
	} else if !errors.Is(err, ErrNotFound) {
		return settings, err
	}

	if raw, err := r.GetSetting(ctx, SettingTimezone); err == nil {
		var tz string
		if json.Unmarshal([]byte(raw), &tz) == nil && tz != "" {
			settings.Timezone = tz
		}
	} else if !errors.Is(err, ErrNotFound) {
		return settings, err
	}

	return settings, nil
}

func (r *Repo) UpdateAppSettings(ctx context.Context, s models.AppSettings) (models.AppSettings, error) {
	normDays := models.NormalizeWarningDays(s.DefaultWarningDays)
	if len(normDays) == 0 {
		normDays = []int{30, 7, 1}
	}
	if s.DefaultCurrency == "" {
		s.DefaultCurrency = "USD"
	}
	if s.Timezone == "" {
		s.Timezone = "UTC"
	} else if _, err := time.LoadLocation(s.Timezone); err != nil {
		return models.AppSettings{}, fmt.Errorf("invalid timezone %q: %w", s.Timezone, err)
	}

	daysJSON, _ := json.Marshal(normDays)
	curJSON, _ := json.Marshal(s.DefaultCurrency)
	tzJSON, _ := json.Marshal(s.Timezone)

	if err := r.SetSetting(ctx, SettingDefaultWarningDays, string(daysJSON)); err != nil {
		return models.AppSettings{}, err
	}
	if err := r.SetSetting(ctx, SettingDefaultCurrency, string(curJSON)); err != nil {
		return models.AppSettings{}, err
	}
	if err := r.SetSetting(ctx, SettingTimezone, string(tzJSON)); err != nil {
		return models.AppSettings{}, err
	}

	return models.AppSettings{
		DefaultWarningDays: normDays,
		DefaultCurrency:    s.DefaultCurrency,
		Timezone:           s.Timezone,
	}, nil
}

func (r *Repo) CreateOAuthState(ctx context.Context, state string, ttl time.Duration) error {
	now := time.Now().UTC()
	_, _ = r.db.ExecContext(ctx, `DELETE FROM oauth_states WHERE expires_at <= ?`, now.Format(time.RFC3339))
	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO oauth_states (state, expires_at) VALUES (?, ?)`,
		state, now.Add(ttl).Format(time.RFC3339),
	)
	return err
}

func (r *Repo) ConsumeOAuthState(ctx context.Context, state string) (bool, error) {
	var expiresAtStr string
	err := r.db.QueryRowContext(ctx, `SELECT expires_at FROM oauth_states WHERE state = ?`, state).Scan(&expiresAtStr)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	_, _ = r.db.ExecContext(ctx, `DELETE FROM oauth_states WHERE state = ?`, state)

	exp, err := time.Parse(time.RFC3339, expiresAtStr)
	if err != nil || time.Now().UTC().After(exp) {
		return false, nil
	}
	return true, nil
}
