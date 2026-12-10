package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/cecobbb/homedocs/internal/models"
)

type AttachmentInput struct {
	ItemID           string
	FileName         string
	MimeType         string
	SizeBytes        int64
	StorageBackend   string
	DriveFileID      string
	DriveWebViewLink string
	LocalPath        string
}

func (r *Repo) CreateAttachment(ctx context.Context, in AttachmentInput) (*models.Attachment, error) {
	att := &models.Attachment{
		ID:               newID(),
		ItemID:           in.ItemID,
		FileName:         in.FileName,
		MimeType:         in.MimeType,
		SizeBytes:        in.SizeBytes,
		StorageBackend:   in.StorageBackend,
		DriveFileID:      in.DriveFileID,
		DriveWebViewLink: in.DriveWebViewLink,
		LocalPath:        in.LocalPath,
		CreatedAt:        time.Now().UTC().Format(time.RFC3339),
	}

	_, err := r.db.ExecContext(ctx, `
		INSERT INTO attachments (
			id, item_id, file_name, mime_type, size_bytes, storage_backend,
			drive_file_id, drive_web_view_link, local_path, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		att.ID, att.ItemID, att.FileName, att.MimeType, att.SizeBytes, att.StorageBackend,
		att.DriveFileID, att.DriveWebViewLink, att.LocalPath, att.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("create attachment: %w", err)
	}
	return att, nil
}

func (r *Repo) GetAttachment(ctx context.Context, id string) (*models.Attachment, error) {
	var a models.Attachment
	err := r.db.QueryRowContext(ctx, `
		SELECT id, item_id, file_name, mime_type, size_bytes, storage_backend, drive_file_id, drive_web_view_link, local_path, created_at
		FROM attachments
		WHERE id = ?
	`, id).Scan(&a.ID, &a.ItemID, &a.FileName, &a.MimeType, &a.SizeBytes, &a.StorageBackend, &a.DriveFileID, &a.DriveWebViewLink, &a.LocalPath, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get attachment: %w", err)
	}
	return &a, nil
}

func (r *Repo) ListAttachmentsByItem(ctx context.Context, itemID string) ([]models.Attachment, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, item_id, file_name, mime_type, size_bytes, storage_backend, drive_file_id, drive_web_view_link, local_path, created_at
		FROM attachments
		WHERE item_id = ?
		ORDER BY created_at ASC
	`, itemID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var atts []models.Attachment
	for rows.Next() {
		var a models.Attachment
		if err := rows.Scan(&a.ID, &a.ItemID, &a.FileName, &a.MimeType, &a.SizeBytes, &a.StorageBackend, &a.DriveFileID, &a.DriveWebViewLink, &a.LocalPath, &a.CreatedAt); err != nil {
			return nil, err
		}
		atts = append(atts, a)
	}
	return atts, rows.Err()
}

type LocalAttachmentWithType struct {
	Attachment models.Attachment
	ItemType   string
}

func (r *Repo) ListLocalAttachments(ctx context.Context) ([]LocalAttachmentWithType, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT a.id, a.item_id, a.file_name, a.mime_type, a.size_bytes, a.storage_backend, a.drive_file_id, a.drive_web_view_link, a.local_path, a.created_at, i.type
		FROM attachments a
		JOIN items i ON i.id = a.item_id
		WHERE a.storage_backend = 'local'
		ORDER BY a.created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []LocalAttachmentWithType
	for rows.Next() {
		var rec LocalAttachmentWithType
		if err := rows.Scan(
			&rec.Attachment.ID, &rec.Attachment.ItemID, &rec.Attachment.FileName, &rec.Attachment.MimeType,
			&rec.Attachment.SizeBytes, &rec.Attachment.StorageBackend, &rec.Attachment.DriveFileID,
			&rec.Attachment.DriveWebViewLink, &rec.Attachment.LocalPath, &rec.Attachment.CreatedAt, &rec.ItemType,
		); err != nil {
			return nil, err
		}
		list = append(list, rec)
	}
	return list, rows.Err()
}

func (r *Repo) CountLocalAttachments(ctx context.Context) (int, error) {
	var count int
	if err := r.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM attachments WHERE storage_backend = 'local'`).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (r *Repo) UpdateAttachmentToGDrive(ctx context.Context, id, driveFileID, webViewLink string) error {
	res, err := r.db.ExecContext(ctx, `
		UPDATE attachments
		SET storage_backend = 'gdrive', drive_file_id = ?, drive_web_view_link = ?, local_path = ''
		WHERE id = ?
	`, driveFileID, webViewLink, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) DeleteAttachment(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM attachments WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
