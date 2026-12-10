package models

import (
	"fmt"
	"sort"
	"time"
)

type ExpirationInfo struct {
	ComputedStatus         string
	DaysRemaining          *int
	EffectiveWarningDays   []int
	ActiveWarningThreshold *int
}

// NormalizeWarningDays cleans, deduplicates, and sorts positive warning lead days descending (e.g. [90, 30, 7, 1]).
func NormalizeWarningDays(days []int) []int {
	if len(days) == 0 {
		return nil
	}
	seen := make(map[int]struct{}, len(days))
	out := make([]int, 0, len(days))
	for _, d := range days {
		if d <= 0 {
			continue
		}
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] > out[j] })
	return out
}

// ComputeExpiration calculates computed status, calendar days remaining, and triggered warning tier.
func ComputeExpiration(status string, expiresAt *string, itemWarningDays []int, defaultWarningDays []int, now time.Time, loc *time.Location) ExpirationInfo {
	if loc == nil {
		loc = time.UTC
	}

	effective := NormalizeWarningDays(itemWarningDays)
	if len(effective) == 0 {
		effective = NormalizeWarningDays(defaultWarningDays)
	}
	if len(effective) == 0 {
		effective = []int{30, 7, 1}
	}

	if status == ItemStatusArchived {
		return ExpirationInfo{
			ComputedStatus:       ComputedStatusArchived,
			EffectiveWarningDays: effective,
		}
	}

	if expiresAt == nil || *expiresAt == "" {
		return ExpirationInfo{
			ComputedStatus:       ComputedStatusNoExpiry,
			EffectiveWarningDays: effective,
		}
	}

	expDate, err := time.ParseInLocation("2006-01-02", *expiresAt, loc)
	if err != nil {
		return ExpirationInfo{
			ComputedStatus:       ComputedStatusNoExpiry,
			EffectiveWarningDays: effective,
		}
	}

	localNow := now.In(loc)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, loc)
	expDay := time.Date(expDate.Year(), expDate.Month(), expDate.Day(), 0, 0, 0, 0, loc)

	// Use UTC calendar-day difference to avoid DST 23h/25h truncation drift.
	todayUTC := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	expUTC := time.Date(expDay.Year(), expDay.Month(), expDay.Day(), 0, 0, 0, 0, time.UTC)
	days := int(expUTC.Sub(todayUTC) / (24 * time.Hour))

	if days < 0 {
		return ExpirationInfo{
			ComputedStatus:       ComputedStatusExpired,
			DaysRemaining:        &days,
			EffectiveWarningDays: effective,
		}
	}

	maxWindow := effective[0] // sorted descending
	if days <= maxWindow {
		// Pick the smallest threshold >= days (e.g., if days=5 and thresholds=[30,7,1], active tier is 7).
		tier := maxWindow
		for _, t := range effective {
			if days <= t && t <= tier {
				tier = t
			}
		}
		return ExpirationInfo{
			ComputedStatus:         ComputedStatusExpiringSoon,
			DaysRemaining:          &days,
			EffectiveWarningDays:   effective,
			ActiveWarningThreshold: &tier,
		}
	}

	return ExpirationInfo{
		ComputedStatus:       ComputedStatusActive,
		DaysRemaining:        &days,
		EffectiveWarningDays: effective,
	}
}

// AddMonthsCalendar adds months to an ISO YYYY-MM-DD date string while clamping
// to the last day of the target month (e.g. 2025-01-31 + 1 -> 2025-02-28).
func AddMonthsCalendar(dateStr string, months int) (string, error) {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return "", fmt.Errorf("invalid date %q: %w", dateStr, err)
	}
	totalMonths := (t.Year()*12 + int(t.Month()) - 1) + months
	targetYear := totalMonths / 12
	targetMonth := time.Month(totalMonths%12 + 1)

	// Find last day of targetMonth by going to day 0 of the following month.
	lastDay := time.Date(targetYear, targetMonth+1, 0, 0, 0, 0, 0, time.UTC).Day()
	day := t.Day()
	if day > lastDay {
		day = lastDay
	}
	res := time.Date(targetYear, targetMonth, day, 0, 0, 0, 0, time.UTC)
	return res.Format("2006-01-02"), nil
}
