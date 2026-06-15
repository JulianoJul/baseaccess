-- 018: frentes adicionales de expedientes.
-- Frente A permanece en expedientes; los frentes B en adelante viven en esta
-- tabla hija y el historial guarda su snapshot serializado.

CREATE TABLE IF NOT EXISTS expediente_frentes_adicionales (
    id_frente               INTEGER PRIMARY KEY AUTOINCREMENT,
    id_expediente           INTEGER NOT NULL REFERENCES expedientes(id_expediente) ON DELETE CASCADE,
    orden                   INTEGER NOT NULL CHECK (orden >= 2),
    id_empresa              INTEGER REFERENCES cat_empresas(id) ON DELETE RESTRICT,
    monto_adjudicado_bs     REAL CHECK (monto_adjudicado_bs IS NULL OR monto_adjudicado_bs >= 0),
    monto_adjudicado_usd    REAL CHECK (monto_adjudicado_usd IS NULL OR monto_adjudicado_usd >= 0),
    UNIQUE (id_expediente, orden)
);

CREATE INDEX IF NOT EXISTS idx_exp_frentes_exp_orden
    ON expediente_frentes_adicionales(id_expediente, orden);
CREATE INDEX IF NOT EXISTS idx_exp_frentes_empresa
    ON expediente_frentes_adicionales(id_empresa);

ALTER TABLE historial_movimientos ADD COLUMN frentes_adicionales TEXT NOT NULL DEFAULT '[]';
