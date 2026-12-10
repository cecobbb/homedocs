package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/cecobbb/homedocs/internal/db"
	"github.com/cecobbb/homedocs/internal/models"
)

type ItemInput struct {
	Type               string
	Title              string
	CategoryID         *string
	ExpiresAt          *string
	WarningDays        []int
	Notes              string
	Issuer             string
	DocNumber          string
	IssuedAt           *string
	RenewalURL         string
	Brand              string
	SerialNumber       string
	Vendor             string
	PurchasedAt        *string
	WarrantyMonths     *int
	PurchasePriceCents *int64
	Currency           string
	Tags               []string
}

type ItemFilter struct {
	Type       string
	Status     string
	CategoryID string
	Tag        string
	Query      string
	Sort       string
}

func (r *Repo) CreateItem(ctx context.Context, in ItemInput) (*models.Item, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	id, err := insertItemTx(ctx, tx, in, nil)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetItem(ctx, id)
}

func (r *Repo) RenewItem(ctx context.Context, oldID string, in ItemInput) (*models.Item, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM items WHERE id = ?`, oldID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrNotFound
	}

	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := tx.ExecContext(ctx, `UPDATE items SET status = ?, updated_at = ? WHERE id = ?`, models.ItemStatusArchived, now, oldID); err != nil {
		return nil, fmt.Errorf("archive old item: %w", err)
	}

	newItemID, err := insertItemTx(ctx, tx, in, &oldID)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetItem(ctx, newItemID)
}

func insertItemTx(ctx context.Context, tx *sql.Tx, in ItemInput, renewedFromID *string) (string, error) {
	id := newID()
	now := time.Now().UTC().Format(time.RFC3339)

	warningJSON, err := marshalWarningDays(in.WarningDays)
	if err != nil {
		return "", err
	}

	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = "USD"
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO items (
			id, type, title, category_id, status, expires_at, warning_days_json,
			notes, issuer, doc_number, issued_at, renewal_url,
			brand, serial_number, vendor, purchased_at, warranty_months,
			purchase_price_cents, currency, renewed_from_id, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		id, in.Type, strings.TrimSpace(in.Title), nullableStr(in.CategoryID), models.ItemStatusActive,
		nullableStr(in.ExpiresAt), warningJSON,
		strings.TrimSpace(in.Notes), strings.TrimSpace(in.Issuer), strings.TrimSpace(in.DocNumber),
		nullableStr(in.IssuedAt), strings.TrimSpace(in.RenewalURL),
		strings.TrimSpace(in.Brand), strings.TrimSpace(in.SerialNumber), strings.TrimSpace(in.Vendor),
		nullableStr(in.PurchasedAt), nullableInt(in.WarrantyMonths),
		nullableInt64(in.PurchasePriceCents), currency, nullableStr(renewedFromID),
		now, now,
	)
	if err != nil {
		return "", fmt.Errorf("insert item: %w", err)
	}

	if err := syncItemTagsTx(ctx, tx, id, in.Tags); err != nil {
		return "", fmt.Errorf("sync item tags: %w", err)
	}
	return id, nil
}

func (r *Repo) UpdateItem(ctx context.Context, id string, in ItemInput) (*models.Item, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	warningJSON, err := marshalWarningDays(in.WarningDays)
	if err != nil {
		return nil, err
	}

	currency := strings.TrimSpace(in.Currency)
	if currency == "" {
		currency = "USD"
	}

	now := time.Now().UTC().Format(time.RFC3339)
	res, err := tx.ExecContext(ctx, `
		UPDATE items SET
			type = ?, title = ?, category_id = ?, expires_at = ?, warning_days_json = ?,
			notes = ?, issuer = ?, doc_number = ?, issued_at = ?, renewal_url = ?,
			brand = ?, serial_number = ?, vendor = ?, purchased_at = ?, warranty_months = ?,
			purchase_price_cents = ?, currency = ?, updated_at = ?
		WHERE id = ?
	`,
		in.Type, strings.TrimSpace(in.Title), nullableStr(in.CategoryID), nullableStr(in.ExpiresAt), warningJSON,
		strings.TrimSpace(in.Notes), strings.TrimSpace(in.Issuer), strings.TrimSpace(in.DocNumber),
		nullableStr(in.IssuedAt), strings.TrimSpace(in.RenewalURL),
		strings.TrimSpace(in.Brand), strings.TrimSpace(in.SerialNumber), strings.TrimSpace(in.Vendor),
		nullableStr(in.PurchasedAt), nullableInt(in.WarrantyMonths),
		nullableInt64(in.PurchasePriceCents), currency, now, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update item: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}

	if err := syncItemTagsTx(ctx, tx, id, in.Tags); err != nil {
		return nil, fmt.Errorf("sync item tags: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return r.GetItem(ctx, id)
}

func (r *Repo) SetItemStatus(ctx context.Context, id, status string) (*models.Item, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := r.db.ExecContext(ctx, `UPDATE items SET status = ?, updated_at = ? WHERE id = ?`, status, now, id)
	if err != nil {
		return nil, fmt.Errorf("set item status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return r.GetItem(ctx, id)
}

func (r *Repo) DeleteItem(ctx context.Context, id string) ([]models.Attachment, error) {
	atts, err := r.ListAttachmentsByItem(ctx, id)
	if err != nil {
		return nil, err
	}
	res, err := r.db.ExecContext(ctx, `DELETE FROM items WHERE id = ?`, id)
	if err != nil {
		return nil, fmt.Errorf("delete item: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return atts, nil
}

func (r *Repo) GetItem(ctx context.Context, id string) (*models.Item, error) {
	return r.GetItemAt(ctx, id, time.Now())
}

func (r *Repo) GetItemAt(ctx context.Context, id string, now time.Time) (*models.Item, error) {
	row := r.db.QueryRowContext(ctx, itemSelectColumns()+` WHERE i.id = ?`, id)
	item, err := scanItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	items := []models.Item{*item}
	if err := r.hydrateItems(ctx, items, now); err != nil {
		return nil, err
	}
	hydrated := items[0]

	if hydrated.RenewedFromID != nil {
		ref, err := r.getItemRef(ctx, `SELECT id, title, type, status, expires_at, created_at FROM items WHERE id = ?`, *hydrated.RenewedFromID)
		if err == nil {
			hydrated.RenewedFrom = ref
		}
	}
	refBy, err := r.getItemRef(ctx, `SELECT id, title, type, status, expires_at, created_at FROM items WHERE renewed_from_id = ? ORDER BY created_at DESC LIMIT 1`, hydrated.ID)
	if err == nil {
		hydrated.RenewedBy = refBy
	}

	return &hydrated, nil
}

func (r *Repo) ListItems(ctx context.Context, f ItemFilter) ([]models.Item, error) {
	return r.ListItemsAt(ctx, f, time.Now())
}

func (r *Repo) ListItemsAt(ctx context.Context, f ItemFilter, now time.Time) ([]models.Item, error) {
	var joins []string
	var where []string
	var args []any

	if q := strings.TrimSpace(f.Query); q != "" {
		fts := db.SanitizeFTSQuery(q)
		if fts == "" {
			return []models.Item{}, nil
		}
		joins = append(joins, `JOIN items_fts fts ON fts.rowid = i.rowid`)
		where = append(where, `items_fts MATCH ?`)
		args = append(args, fts)
	}

	if f.Type == models.ItemTypeDocument || f.Type == models.ItemTypeWarranty {
		where = append(where, `i.type = ?`)
		args = append(args, f.Type)
	}

	switch f.Status {
	case "all":
		// no status pre-filter
	case models.ItemStatusArchived:
		where = append(where, `i.status = 'archived'`)
	default:
		where = append(where, `i.status = 'active'`)
	}

	if f.CategoryID != "" {
		where = append(where, `i.category_id = ?`)
		args = append(args, f.CategoryID)
	}

	if f.Tag != "" {
		joins = append(joins, `JOIN item_tags itf ON itf.item_id = i.id JOIN tags tf ON tf.id = itf.tag_id`)
		where = append(where, `LOWER(tf.name) = LOWER(?)`)
		args = append(args, strings.TrimSpace(f.Tag))
	}

	query := itemSelectColumns()
	if len(joins) > 0 {
		query += " " + strings.Join(joins, " ")
	}
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " GROUP BY i.id"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list items: %w", err)
	}
	defer rows.Close()

	var items []models.Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, *it)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := r.hydrateItems(ctx, items, now); err != nil {
		return nil, err
	}

	// Post-filter computed statuses if requested
	switch f.Status {
	case models.ComputedStatusExpired, models.ComputedStatusExpiringSoon, models.ComputedStatusActive, models.ComputedStatusNoExpiry:
		filtered := make([]models.Item, 0, len(items))
		for _, it := range items {
			if it.ComputedStatus == f.Status {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}

	sortItems(items, f.Sort)
	if items == nil {
		items = []models.Item{}
	}
	return items, nil
}

func (r *Repo) GetDashboard(ctx context.Context, gdriveStatus models.GDriveStatus) (*models.DashboardResponse, error) {
	return r.GetDashboardAt(ctx, gdriveStatus, time.Now())
}

func (r *Repo) GetDashboardAt(ctx context.Context, gdriveStatus models.GDriveStatus, now time.Time) (*models.DashboardResponse, error) {
	all, err := r.ListItemsAt(ctx, ItemFilter{Status: "all", Sort: "expires_asc"}, now)
	if err != nil {
		return nil, err
	}

	resp := &models.DashboardResponse{
		GDrive:       gdriveStatus,
		Expired:      []models.Item{},
		ExpiringSoon: []models.Item{},
		Upcoming:     []models.Item{},
	}

	for _, it := range all {
		if it.Status == models.ItemStatusArchived {
			resp.Summary.Archived++
			continue
		}
		resp.Summary.TotalActive++
		if it.Type == models.ItemTypeDocument {
			resp.Summary.DocumentsActive++
		} else {
			resp.Summary.WarrantiesActive++
		}

		switch it.ComputedStatus {
		case models.ComputedStatusExpired:
			resp.Summary.Expired++
			resp.Expired = append(resp.Expired, it)
		case models.ComputedStatusExpiringSoon:
			resp.Summary.ExpiringSoon++
			resp.ExpiringSoon = append(resp.ExpiringSoon, it)
		case models.ComputedStatusNoExpiry:
			resp.Summary.NoExpiry++
		case models.ComputedStatusActive:
			if len(resp.Upcoming) < 10 {
				resp.Upcoming = append(resp.Upcoming, it)
			}
		}
	}

	return resp, nil
}

func (r *Repo) hydrateItems(ctx context.Context, items []models.Item, now time.Time) error {
	if len(items) == 0 {
		return nil
	}

	appSettings, err := r.GetAppSettings(ctx)
	if err != nil {
		return err
	}
	loc, err := time.LoadLocation(appSettings.Timezone)
	if err != nil {
		loc = time.UTC
	}

	cats, err := r.ListCategories(ctx)
	if err != nil {
		return err
	}
	catMap := make(map[string]models.Category, len(cats))
	for _, c := range cats {
		catMap[c.ID] = c
	}

	ids := make([]string, len(items))
	placeholders := make([]string, len(items))
	args := make([]any, len(items))
	for i, it := range items {
		ids[i] = it.ID
		placeholders[i] = "?"
		args[i] = it.ID
	}
	inClause := strings.Join(placeholders, ",")

	// Hydrate tags
	tagsByItem := make(map[string][]models.Tag, len(items))
	tagRows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT it.item_id, t.id, t.name
		FROM item_tags it
		JOIN tags t ON t.id = it.tag_id
		WHERE it.item_id IN (%s)
		ORDER BY t.name ASC
	`, inClause), args...)
	if err != nil {
		return fmt.Errorf("hydrate tags: %w", err)
	}
	for tagRows.Next() {
		var itemID string
		var t models.Tag
		if err := tagRows.Scan(&itemID, &t.ID, &t.Name); err != nil {
			tagRows.Close()
			return err
		}
		tagsByItem[itemID] = append(tagsByItem[itemID], t)
	}
	tagRows.Close()

	// Hydrate attachments
	attsByItem := make(map[string][]models.Attachment, len(items))
	attRows, err := r.db.QueryContext(ctx, fmt.Sprintf(`
		SELECT id, item_id, file_name, mime_type, size_bytes, storage_backend, drive_file_id, drive_web_view_link, local_path, created_at
		FROM attachments
		WHERE item_id IN (%s)
		ORDER BY created_at ASC
	`, inClause), args...)
	if err != nil {
		return fmt.Errorf("hydrate attachments: %w", err)
	}
	for attRows.Next() {
		var a models.Attachment
		if err := attRows.Scan(&a.ID, &a.ItemID, &a.FileName, &a.MimeType, &a.SizeBytes, &a.StorageBackend, &a.DriveFileID, &a.DriveWebViewLink, &a.LocalPath, &a.CreatedAt); err != nil {
			attRows.Close()
			return err
		}
		attsByItem[a.ItemID] = append(attsByItem[a.ItemID], a)
	}
	attRows.Close()

	for i := range items {
		it := &items[i]
		if it.CategoryID != nil {
			if c, ok := catMap[*it.CategoryID]; ok {
				catCopy := c
				it.Category = &catCopy
			}
		}
		if tags := tagsByItem[it.ID]; tags != nil {
			it.Tags = tags
		} else {
			it.Tags = []models.Tag{}
		}
		if atts := attsByItem[it.ID]; atts != nil {
			it.Attachments = atts
			it.AttachmentCount = len(atts)
		} else {
			it.Attachments = []models.Attachment{}
			it.AttachmentCount = 0
		}

		exp := models.ComputeExpiration(it.Status, it.ExpiresAt, it.WarningDays, appSettings.DefaultWarningDays, now, loc)
		it.ComputedStatus = exp.ComputedStatus
		it.DaysRemaining = exp.DaysRemaining
		it.EffectiveWarningDays = exp.EffectiveWarningDays
		it.ActiveWarningThreshold = exp.ActiveWarningThreshold
	}

	return nil
}

func (r *Repo) getItemRef(ctx context.Context, query string, id string) (*models.ItemRef, error) {
	var ref models.ItemRef
	var exp sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(&ref.ID, &ref.Title, &ref.Type, &ref.Status, &exp, &ref.CreatedAt)
	if err != nil {
		return nil, err
	}
	if exp.Valid && exp.String != "" {
		ref.ExpiresAt = &exp.String
	}
	return &ref, nil
}

func itemSelectColumns() string {
	return `
		SELECT
			i.id, i.type, i.title, i.category_id, i.status, i.expires_at, i.warning_days_json,
			i.notes, i.issuer, i.doc_number, i.issued_at, i.renewal_url,
			i.brand, i.serial_number, i.vendor, i.purchased_at, i.warranty_months,
			i.purchase_price_cents, i.currency, i.renewed_from_id, i.created_at, i.updated_at
		FROM items i
	`
}

type scanner interface {
	Scan(dest ...any) error
}

func scanItem(s scanner) (*models.Item, error) {
	var it models.Item
	var catID, expiresAt, warningJSON, issuedAt, purchasedAt, renewedFrom sql.NullString
	var warrantyMonths sql.NullInt64
	var priceCents sql.NullInt64

	err := s.Scan(
		&it.ID, &it.Type, &it.Title, &catID, &it.Status, &expiresAt, &warningJSON,
		&it.Notes, &it.Issuer, &it.DocNumber, &issuedAt, &it.RenewalURL,
		&it.Brand, &it.SerialNumber, &it.Vendor, &purchasedAt, &warrantyMonths,
		&priceCents, &it.Currency, &renewedFrom, &it.CreatedAt, &it.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if catID.Valid && catID.String != "" {
		v := catID.String
		it.CategoryID = &v
	}
	if expiresAt.Valid && expiresAt.String != "" {
		v := expiresAt.String
		it.ExpiresAt = &v
	}
	if warningJSON.Valid && warningJSON.String != "" {
		var days []int
		if json.Unmarshal([]byte(warningJSON.String), &days) == nil {
			it.WarningDays = models.NormalizeWarningDays(days)
		}
	}
	if issuedAt.Valid && issuedAt.String != "" {
		v := issuedAt.String
		it.IssuedAt = &v
	}
	if purchasedAt.Valid && purchasedAt.String != "" {
		v := purchasedAt.String
		it.PurchasedAt = &v
	}
	if warrantyMonths.Valid {
		v := int(warrantyMonths.Int64)
		it.WarrantyMonths = &v
	}
	if priceCents.Valid {
		v := priceCents.Int64
		it.PurchasePriceCents = &v
	}
	if renewedFrom.Valid && renewedFrom.String != "" {
		v := renewedFrom.String
		it.RenewedFromID = &v
	}

	return &it, nil
}

func sortItems(items []models.Item, sortBy string) {
	switch sortBy {
	case "expires_desc":
		sort.SliceStable(items, func(i, j int) bool {
			ei, ej := items[i].ExpiresAt, items[j].ExpiresAt
			if ei == nil && ej == nil {
				return items[i].UpdatedAt > items[j].UpdatedAt
			}
			if ei == nil {
				return false
			}
			if ej == nil {
				return true
			}
			if *ei != *ej {
				return *ei > *ej
			}
			return items[i].Title < items[j].Title
		})
	case "updated_desc":
		sort.SliceStable(items, func(i, j int) bool {
			return items[i].UpdatedAt > items[j].UpdatedAt
		})
	case "title_asc":
		sort.SliceStable(items, func(i, j int) bool {
			return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
		})
	default: // "expires_asc"
		sort.SliceStable(items, func(i, j int) bool {
			ei, ej := items[i].ExpiresAt, items[j].ExpiresAt
			if ei == nil && ej == nil {
				return items[i].UpdatedAt > items[j].UpdatedAt
			}
			if ei == nil {
				return false
			}
			if ej == nil {
				return true
			}
			if *ei != *ej {
				return *ei < *ej
			}
			return items[i].Title < items[j].Title
		})
	}
}

func marshalWarningDays(days []int) (sql.NullString, error) {
	norm := models.NormalizeWarningDays(days)
	if len(norm) == 0 {
		return sql.NullString{}, nil
	}
	b, err := json.Marshal(norm)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: string(b), Valid: true}, nil
}

func nullableStr(s *string) sql.NullString {
	if s == nil || strings.TrimSpace(*s) == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: strings.TrimSpace(*s), Valid: true}
}

func nullableInt(v *int) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: int64(*v), Valid: true}
}

func nullableInt64(v *int64) sql.NullInt64 {
	if v == nil {
		return sql.NullInt64{}
	}
	return sql.NullInt64{Int64: *v, Valid: true}
}
