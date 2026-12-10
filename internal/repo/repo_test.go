package repo

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/models"
)

func openTestRepo(t *testing.T) *Repo {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "repo.db"))
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return New(conn)
}

func strP(s string) *string { return &s }
func intP(i int) *int       { return &i }

func TestAuthAndSettingsRepo(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)

	u, err := r.SetupSingleUser(ctx, "admin", "$argon2id$hash")
	if err != nil {
		t.Fatalf("SetupSingleUser: %v", err)
	}
	if _, err := r.SetupSingleUser(ctx, "other", "hash"); !errors.Is(err, ErrAlreadySetup) {
		t.Fatalf("expected ErrAlreadySetup, got %v", err)
	}

	if err := r.CreateSession(ctx, "tokhash", u.ID, time.Now().UTC().Add(time.Hour)); err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	gotU, err := r.GetSessionUser(ctx, "tokhash")
	if err != nil || gotU.Username != "admin" {
		t.Fatalf("GetSessionUser: got=%+v err=%v", gotU, err)
	}

	updated, err := r.UpdateAppSettings(ctx, models.AppSettings{
		DefaultWarningDays: []int{7, 60, 30, 7},
		DefaultCurrency:    "EUR",
		Timezone:           "Europe/Berlin",
	})
	if err != nil {
		t.Fatalf("UpdateAppSettings: %v", err)
	}
	if len(updated.DefaultWarningDays) != 3 || updated.DefaultWarningDays[0] != 60 || updated.DefaultCurrency != "EUR" {
		t.Fatalf("unexpected settings: %+v", updated)
	}

	if err := r.CreateOAuthState(ctx, "state123", time.Minute); err != nil {
		t.Fatalf("CreateOAuthState: %v", err)
	}
	ok, err := r.ConsumeOAuthState(ctx, "state123")
	if err != nil || !ok {
		t.Fatalf("first ConsumeOAuthState ok=%v err=%v", ok, err)
	}
	ok, _ = r.ConsumeOAuthState(ctx, "state123")
	if ok {
		t.Fatalf("expected second ConsumeOAuthState to be false")
	}
}

func TestItemsSearchDashboardAndRenewRepo(t *testing.T) {
	ctx := context.Background()
	r := openTestRepo(t)

	now := time.Date(2026, 6, 15, 10, 0, 0, 0, time.UTC)

	docCat := "cat_identity"
	warCat := "cat_electronics"

	// 1. Passport expiring in 45 days with 90d custom override -> expiring_soon
	passport, err := r.CreateItem(ctx, ItemInput{
		Type:        models.ItemTypeDocument,
		Title:       "Bulgarian Passport",
		CategoryID:  &docCat,
		ExpiresAt:   strP("2026-07-30"),
		WarningDays: []int{90, 30, 7},
		Issuer:      "Ministry of Interior",
		DocNumber:   "BG-998877",
		Tags:        []string{"travel", "ID"},
	})
	if err != nil {
		t.Fatalf("CreateItem passport: %v", err)
	}

	// 2. Expired insurance
	_, err = r.CreateItem(ctx, ItemInput{
		Type:       models.ItemTypeDocument,
		Title:      "Car Insurance Policy",
		ExpiresAt:  strP("2026-06-10"),
		Issuer:     "Allianz",
		Tags:       []string{"car"},
	})
	if err != nil {
		t.Fatalf("CreateItem insurance: %v", err)
	}

	// 3. Laptop warranty active beyond window
	laptop, err := r.CreateItem(ctx, ItemInput{
		Type:           models.ItemTypeWarranty,
		Title:          "ThinkPad X1 Carbon",
		CategoryID:     &warCat,
		PurchasedAt:    strP("2025-01-15"),
		WarrantyMonths: intP(24),
		ExpiresAt:      strP("2027-01-15"),
		Brand:          "Lenovo",
		SerialNumber:   "PF4X9981",
		Vendor:         "Amazon",
		Tags:           []string{"work", "laptop"},
	})
	if err != nil {
		t.Fatalf("CreateItem laptop: %v", err)
	}

	// Attachment on laptop
	att, err := r.CreateAttachment(ctx, AttachmentInput{
		ItemID:         laptop.ID,
		FileName:       "invoice.pdf",
		MimeType:       "application/pdf",
		SizeBytes:      2048,
		StorageBackend: models.StorageBackendLocal,
		LocalPath:      "abc_invoice.pdf",
	})
	if err != nil {
		t.Fatalf("CreateAttachment: %v", err)
	}

	// Dashboard summary & buckets
	dash, err := r.GetDashboardAt(ctx, models.GDriveStatus{LocalPendingCount: 1}, now)
	if err != nil {
		t.Fatalf("GetDashboardAt: %v", err)
	}
	if dash.Summary.TotalActive != 3 || dash.Summary.Expired != 1 || dash.Summary.ExpiringSoon != 1 {
		t.Fatalf("unexpected dashboard summary: %+v", dash.Summary)
	}
	if len(dash.ExpiringSoon) != 1 || dash.ExpiringSoon[0].ID != passport.ID {
		t.Fatalf("expected passport in ExpiringSoon, got %+v", dash.ExpiringSoon)
	}

	// FTS5 search by serial number
	found, err := r.ListItemsAt(ctx, ItemFilter{Query: "PF4X9981"}, now)
	if err != nil || len(found) != 1 || found[0].ID != laptop.ID || found[0].AttachmentCount != 1 {
		t.Fatalf("FTS search failed: len=%d err=%v", len(found), err)
	}

	// Filter by tag
	tagged, err := r.ListItemsAt(ctx, ItemFilter{Tag: "id"}, now)
	if err != nil || len(tagged) != 1 || tagged[0].ID != passport.ID {
		t.Fatalf("tag filter failed: %+v err=%v", tagged, err)
	}

	// Renew passport -> old becomes archived, new links to old
	renewed, err := r.RenewItem(ctx, passport.ID, ItemInput{
		Type:        models.ItemTypeDocument,
		Title:       "Bulgarian Passport (2026)",
		CategoryID:  &docCat,
		ExpiresAt:   strP("2036-07-30"),
		WarningDays: []int{90, 30, 7},
		Issuer:      "Ministry of Interior",
		Tags:        []string{"travel", "id"},
	})
	if err != nil {
		t.Fatalf("RenewItem: %v", err)
	}
	if renewed.RenewedFrom == nil || renewed.RenewedFrom.ID != passport.ID {
		t.Fatalf("expected RenewedFrom link on new item, got %+v", renewed.RenewedFrom)
	}

	oldAfter, err := r.GetItemAt(ctx, passport.ID, now)
	if err != nil || oldAfter.Status != models.ItemStatusArchived || oldAfter.RenewedBy == nil || oldAfter.RenewedBy.ID != renewed.ID {
		t.Fatalf("expected old item archived with RenewedBy link, got %+v err=%v", oldAfter, err)
	}

	// Update attachment to GDrive
	if err := r.UpdateAttachmentToGDrive(ctx, att.ID, "drv_123", "https://drive.google.com/file/d/drv_123/view"); err != nil {
		t.Fatalf("UpdateAttachmentToGDrive: %v", err)
	}
	localCnt, _ := r.CountLocalAttachments(ctx)
	if localCnt != 0 {
		t.Fatalf("expected 0 local attachments after update, got %d", localCnt)
	}
}
