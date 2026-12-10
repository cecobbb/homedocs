package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cecobbb/homedocs/internal/models"
)

func (r *Repo) ListCategories(ctx context.Context) ([]models.Category, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT c.id, c.name, c.item_type, c.color, c.icon, c.created_at, COUNT(i.id)
		FROM categories c
		LEFT JOIN items i ON i.category_id = c.id
		GROUP BY c.id
		ORDER BY c.item_type ASC, c.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	cats := make([]models.Category, 0)
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.ItemType, &c.Color, &c.Icon, &c.CreatedAt, &c.ItemCount); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, rows.Err()
}

func (r *Repo) GetCategory(ctx context.Context, id string) (*models.Category, error) {
	var c models.Category
	err := r.db.QueryRowContext(
		ctx,
		`SELECT id, name, item_type, color, icon, created_at FROM categories WHERE id = ?`,
		id,
	).Scan(&c.ID, &c.Name, &c.ItemType, &c.Color, &c.Icon, &c.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *Repo) CreateCategory(ctx context.Context, name, itemType, color, icon string) (*models.Category, error) {
	name = strings.TrimSpace(name)
	if itemType == "" {
		itemType = "both"
	}
	if color == "" {
		color = "#64748b"
	}
	if icon == "" {
		icon = "folder"
	}

	c := &models.Category{
		ID:        newID(),
		Name:      name,
		ItemType:  itemType,
		Color:     color,
		Icon:      icon,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}

	_, err := r.db.ExecContext(
		ctx,
		`INSERT INTO categories (id, name, item_type, color, icon, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		c.ID, c.Name, c.ItemType, c.Color, c.Icon, c.CreatedAt,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("create category: %w", err)
	}
	return c, nil
}

func (r *Repo) UpdateCategory(ctx context.Context, id, name, itemType, color, icon string) (*models.Category, error) {
	name = strings.TrimSpace(name)
	res, err := r.db.ExecContext(
		ctx,
		`UPDATE categories SET name = ?, item_type = ?, color = ?, icon = ? WHERE id = ?`,
		name, itemType, color, icon, id,
	)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, ErrConflict
		}
		return nil, fmt.Errorf("update category: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return r.GetCategory(ctx, id)
}

func (r *Repo) DeleteCategory(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM categories WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *Repo) ListTags(ctx context.Context) ([]models.Tag, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT t.id, t.name, COUNT(it.item_id)
		FROM tags t
		LEFT JOIN item_tags it ON it.tag_id = t.id
		GROUP BY t.id
		ORDER BY t.name ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list tags: %w", err)
	}
	defer rows.Close()

	tags := make([]models.Tag, 0)
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name, &t.ItemCount); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	return tags, rows.Err()
}

func (r *Repo) CreateTag(ctx context.Context, name string) (*models.Tag, error) {
	clean := normalizeTagName(name)
	if clean == "" {
		return nil, errors.New("tag name cannot be empty")
	}

	var existing models.Tag
	err := r.db.QueryRowContext(ctx, `SELECT id, name FROM tags WHERE LOWER(name) = LOWER(?)`, clean).
		Scan(&existing.ID, &existing.Name)
	if err == nil {
		return &existing, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	t := &models.Tag{ID: newID(), Name: clean}
	if _, err := r.db.ExecContext(ctx, `INSERT INTO tags (id, name) VALUES (?, ?)`, t.ID, t.Name); err != nil {
		return nil, fmt.Errorf("create tag: %w", err)
	}
	return t, nil
}

func (r *Repo) DeleteTag(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM tags WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete tag: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func normalizeTagName(name string) string {
	return strings.TrimSpace(strings.ToLower(name))
}

func syncItemTagsTx(ctx context.Context, tx *sql.Tx, itemID string, tagNames []string) error {
	if _, err := tx.ExecContext(ctx, `DELETE FROM item_tags WHERE item_id = ?`, itemID); err != nil {
		return err
	}

	seen := make(map[string]struct{}, len(tagNames))
	for _, raw := range tagNames {
		clean := normalizeTagName(raw)
		if clean == "" {
			continue
		}
		if _, ok := seen[clean]; ok {
			continue
		}
		seen[clean] = struct{}{}

		var tagID string
		err := tx.QueryRowContext(ctx, `SELECT id FROM tags WHERE LOWER(name) = LOWER(?)`, clean).Scan(&tagID)
		if errors.Is(err, sql.ErrNoRows) {
			tagID = newID()
			if _, err := tx.ExecContext(ctx, `INSERT INTO tags (id, name) VALUES (?, ?)`, tagID, clean); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO item_tags (item_id, tag_id) VALUES (?, ?)`, itemID, tagID); err != nil {
			return err
		}
	}
	return nil
}
