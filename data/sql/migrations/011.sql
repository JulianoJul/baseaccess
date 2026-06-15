-- Hojas: permitir nombres de texto libres (años u otros identificadores).
-- El campo anio se conserva como clave numérica (NOT NULL UNIQUE); para
-- nombres no numéricos se asigna un valor sintético creciente y el rótulo
-- real se guarda en nombre.
ALTER TABLE bd_hojas ADD COLUMN nombre TEXT;
