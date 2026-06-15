CREATE TABLE IF NOT EXISTS app_undo_entries (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    scope       TEXT NOT NULL,
    action      TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id   TEXT,
    description TEXT NOT NULL,
    before_state TEXT NOT NULL,
    after_state  TEXT NOT NULL,
    created_at  TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_app_undo_entries_scope_id
    ON app_undo_entries(scope, id);

CREATE TABLE IF NOT EXISTS app_undo_cursors (
    scope TEXT PRIMARY KEY,
    entry_id INTEGER NOT NULL DEFAULT 0
);
