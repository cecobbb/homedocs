package models

import (
	"testing"
	"time"
)

func strPtr(s string) *string { return &s }

func TestComputeExpiration(t *testing.T) {
	loc, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		loc = time.UTC
	}
	// 2026-06-15 23:30 in LA (already 2026-06-16 in UTC!)
	now := time.Date(2026, 6, 15, 23, 30, 0, 0, loc)
	defaults := []int{30, 7, 1}

	t.Run("archived", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusArchived, strPtr("2026-06-01"), nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusArchived {
			t.Fatalf("got %q want archived", info.ComputedStatus)
		}
	})

	t.Run("no_expiry", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, nil, nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusNoExpiry || info.DaysRemaining != nil {
			t.Fatalf("unexpected no_expiry info: %+v", info)
		}
	})

	t.Run("expired", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-06-10"), nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusExpired || info.DaysRemaining == nil || *info.DaysRemaining != -5 {
			t.Fatalf("unexpected expired info: %+v", info)
		}
	})

	t.Run("expiring_today", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-06-15"), nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusExpiringSoon || *info.DaysRemaining != 0 || *info.ActiveWarningThreshold != 1 {
			t.Fatalf("unexpected today info: %+v", info)
		}
	})

	t.Run("expiring_within_7d", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-06-20"), nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusExpiringSoon || *info.DaysRemaining != 5 || *info.ActiveWarningThreshold != 7 {
			t.Fatalf("unexpected 5d info: %+v", info)
		}
	})

	t.Run("custom_override_90d", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-08-01"), []int{90, 30, 7}, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusExpiringSoon || *info.DaysRemaining != 47 || *info.ActiveWarningThreshold != 90 {
			t.Fatalf("unexpected custom override info: %+v", info)
		}
	})

	t.Run("active_beyond_window", func(t *testing.T) {
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-08-01"), nil, defaults, now, loc)
		if info.ComputedStatus != ComputedStatusActive || *info.DaysRemaining != 47 {
			t.Fatalf("unexpected active info: %+v", info)
		}
	})

	t.Run("dst_crossing_accuracy", func(t *testing.T) {
		// Crossing US DST spring-forward in March should still compute exact calendar days
		preDST := time.Date(2026, 3, 1, 12, 0, 0, 0, loc)
		info := ComputeExpiration(ItemStatusActive, strPtr("2026-03-31"), nil, defaults, preDST, loc)
		if *info.DaysRemaining != 30 {
			t.Fatalf("expected exactly 30 days across DST, got %d", *info.DaysRemaining)
		}
	})
}

func TestAddMonthsCalendar(t *testing.T) {
	cases := []struct {
		start  string
		months int
		want   string
	}{
		{"2025-01-31", 1, "2025-02-28"},
		{"2024-01-31", 1, "2024-02-29"},
		{"2024-02-29", 12, "2025-02-28"},
		{"2025-05-15", 24, "2027-05-15"},
	}
	for _, tc := range cases {
		got, err := AddMonthsCalendar(tc.start, tc.months)
		if err != nil {
			t.Fatalf("AddMonthsCalendar(%q, %d) error = %v", tc.start, tc.months, err)
		}
		if got != tc.want {
			t.Errorf("AddMonthsCalendar(%q, %d) = %q, want %q", tc.start, tc.months, got, tc.want)
		}
	}
}
