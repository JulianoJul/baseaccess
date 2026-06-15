CREATE TABLE IF NOT EXISTS papelera (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    modulo TEXT NOT NULL,
    id_registro INTEGER NOT NULL,
    datos_json TEXT NOT NULL,
    fecha_eliminacion TEXT NOT NULL DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_papelera_modulo ON papelera(modulo);
