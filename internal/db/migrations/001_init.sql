CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at TEXT NOT NULL,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE IF NOT EXISTS categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE,
    item_type TEXT NOT NULL CHECK(item_type IN ('document', 'warranty', 'both')),
    color TEXT NOT NULL DEFAULT '#64748b',
    icon TEXT NOT NULL DEFAULT 'folder',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS items (
    id TEXT PRIMARY KEY,
    type TEXT NOT NULL CHECK(type IN ('document', 'warranty')),
    title TEXT NOT NULL,
    category_id TEXT REFERENCES categories(id) ON DELETE SET NULL,
    status TEXT NOT NULL DEFAULT 'active' CHECK(status IN ('active', 'archived')),
    expires_at TEXT,
    warning_days_json TEXT,
    notes TEXT NOT NULL DEFAULT '',
    issuer TEXT NOT NULL DEFAULT '',
    doc_number TEXT NOT NULL DEFAULT '',
    issued_at TEXT,
    renewal_url TEXT NOT NULL DEFAULT '',
    brand TEXT NOT NULL DEFAULT '',
    serial_number TEXT NOT NULL DEFAULT '',
    vendor TEXT NOT NULL DEFAULT '',
    purchased_at TEXT,
    warranty_months INTEGER,
    purchase_price_cents INTEGER,
    currency TEXT NOT NULL DEFAULT 'USD',
    renewed_from_id TEXT REFERENCES items(id) ON DELETE SET NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_items_expires_at ON items(expires_at);
CREATE INDEX IF NOT EXISTS idx_items_type_status ON items(type, status);
CREATE INDEX IF NOT EXISTS idx_items_category_id ON items(category_id);
CREATE INDEX IF NOT EXISTS idx_items_renewed_from ON items(renewed_from_id);

CREATE TABLE IF NOT EXISTS attachments (
    id TEXT PRIMARY KEY,
    item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    file_name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes INTEGER NOT NULL,
    storage_backend TEXT NOT NULL CHECK(storage_backend IN ('gdrive', 'local')),
    drive_file_id TEXT NOT NULL DEFAULT '',
    drive_web_view_link TEXT NOT NULL DEFAULT '',
    local_path TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_attachments_item_id ON attachments(item_id);

CREATE TABLE IF NOT EXISTS tags (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS item_tags (
    item_id TEXT NOT NULL REFERENCES items(id) ON DELETE CASCADE,
    tag_id TEXT NOT NULL REFERENCES tags(id) ON DELETE CASCADE,
    PRIMARY KEY (item_id, tag_id)
);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value_json TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS oauth_states (
    state TEXT PRIMARY KEY,
    expires_at TEXT NOT NULL
);

CREATE VIRTUAL TABLE IF NOT EXISTS items_fts USING fts5(
    title,
    notes,
    issuer,
    doc_number,
    brand,
    serial_number,
    vendor,
    content='items',
    content_rowid='rowid'
);

CREATE TRIGGER IF NOT EXISTS items_ai AFTER INSERT ON items BEGIN
    INSERT INTO items_fts(rowid, title, notes, issuer, doc_number, brand, serial_number, vendor)
    VALUES (new.rowid, new.title, new.notes, new.issuer, new.doc_number, new.brand, new.serial_number, new.vendor);
END;

CREATE TRIGGER IF NOT EXISTS items_ad AFTER DELETE ON items BEGIN
    INSERT INTO items_fts(items_fts, rowid, title, notes, issuer, doc_number, brand, serial_number, vendor)
    VALUES ('delete', old.rowid, old.title, old.notes, old.issuer, old.doc_number, old.brand, old.serial_number, old.vendor);
END;

CREATE TRIGGER IF NOT EXISTS items_au AFTER UPDATE ON items BEGIN
    INSERT INTO items_fts(items_fts, rowid, title, notes, issuer, doc_number, brand, serial_number, vendor)
    VALUES ('delete', old.rowid, old.title, old.notes, old.issuer, old.doc_number, old.brand, old.serial_number, old.vendor);
    INSERT INTO items_fts(rowid, title, notes, issuer, doc_number, brand, serial_number, vendor)
    VALUES (new.rowid, new.title, new.notes, new.issuer, new.doc_number, new.brand, new.serial_number, new.vendor);
END;

INSERT OR IGNORE INTO categories (id, name, item_type, color, icon, created_at) VALUES
    ('cat_identity', 'Identity & IDs', 'document', '#0ea5e9', 'id-card', '2026-01-01T00:00:00Z'),
    ('cat_insurance', 'Insurance', 'document', '#10b981', 'shield-check', '2026-01-01T00:00:00Z'),
    ('cat_housing', 'Housing & Utilities', 'document', '#f59e0b', 'home', '2026-01-01T00:00:00Z'),
    ('cat_vehicles', 'Vehicles', 'document', '#6366f1', 'car', '2026-01-01T00:00:00Z'),
    ('cat_finance', 'Finance & Legal', 'document', '#14b8a6', 'landmark', '2026-01-01T00:00:00Z'),
    ('cat_health', 'Health', 'document', '#ec4899', 'heart-pulse', '2026-01-01T00:00:00Z'),
    ('cat_electronics', 'Electronics', 'warranty', '#3b82f6', 'laptop', '2026-01-01T00:00:00Z'),
    ('cat_appliances', 'Appliances', 'warranty', '#8b5cf6', 'refrigerator', '2026-01-01T00:00:00Z'),
    ('cat_furniture', 'Furniture & Home', 'warranty', '#d97706', 'armchair', '2026-01-01T00:00:00Z'),
    ('cat_tools', 'Tools & Garden', 'warranty', '#65a30d', 'wrench', '2026-01-01T00:00:00Z'),
    ('cat_other', 'Other', 'both', '#64748b', 'folder', '2026-01-01T00:00:00Z');

INSERT OR IGNORE INTO app_settings (key, value_json, updated_at) VALUES
    ('default_warning_days', '[30,7,1]', '2026-01-01T00:00:00Z'),
    ('default_currency', '"USD"', '2026-01-01T00:00:00Z'),
    ('timezone', '"UTC"', '2026-01-01T00:00:00Z');
