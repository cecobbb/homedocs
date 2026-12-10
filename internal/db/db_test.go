package db

import (
	"path/filepath"
	"testing"
)

func TestOpenAndMigrationsAndFTS5(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	conn, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer conn.Close()

	var journalMode string
	if err := conn.QueryRow(`PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("pragma journal_mode error = %v", err)
	}
	if journalMode != "wal" {
		t.Fatalf("expected wal journal_mode, got %q", journalMode)
	}

	var catCount int
	if err := conn.QueryRow(`SELECT COUNT(*) FROM categories`).Scan(&catCount); err != nil {
		t.Fatalf("count categories error = %v", err)
	}
	if catCount < 10 {
		t.Fatalf("expected seeded categories, got %d", catCount)
	}

	// Verify FTS5 trigger sync works
	_, err = conn.Exec(`
		INSERT INTO items (id, type, title, notes, issuer, doc_number, brand, serial_number, vendor, created_at, updated_at)
		VALUES ('item_1', 'warranty', 'MacBook Pro M4', 'AppleCare coverage', '', '', 'Apple', 'SN-XYZ-123', 'Apple Store', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')
	`)
	if err != nil {
		t.Fatalf("insert item error = %v", err)
	}

	q := SanitizeFTSQuery("MacBook SN-XYZ")
	var id string
	err = conn.QueryRow(`
		SELECT i.id FROM items i
		JOIN items_fts fts ON fts.rowid = i.rowid
		WHERE items_fts MATCH ?
	`, q).Scan(&id)
	if err != nil || id != "item_1" {
		t.Fatalf("fts search failed: id=%q err=%v", id, err)
	}

	// Verify reopen is idempotent
	conn.Close()
	conn2, err := Open(dbPath)
	if err != nil {
		t.Fatalf("re-Open() error = %v", err)
	}
	conn2.Close()
}

func TestSanitizeFTSQuery(t *testing.T) {
	cases := map[string]string{
		"":              "",
		"   ":           "",
		`hello "world"`: `"hello"* "world"*`,
		"SN-123/456":    `"SN"* "123"* "456"*`,
		"OR AND NOT *":  `"OR"* "AND"* "NOT"*`,
		"---":           "",
	}
	for in, want := range cases {
		if got := SanitizeFTSQuery(in); got != want {
			t.Errorf("SanitizeFTSQuery(%q) = %q, want %q", in, got, want)
		}
	}
}
