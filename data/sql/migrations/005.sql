DROP VIEW IF EXISTS vw_reporte_recobros;
DROP TRIGGER IF EXISTS trg_rec_inicial;
DROP TRIGGER IF EXISTS trg_rec_auditoria;

ALTER TABLE recobros RENAME TO recobros_legacy_text;
ALTER TABLE recobros_documentos RENAME TO recobros_documentos_legacy_text;
ALTER TABLE hist_recobros RENAME TO hist_recobros_legacy_text;

CREATE TABLE recobros (
    id_recobro INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia INTEGER,
    id_superintendencia INTEGER,
    id_emisor INTEGER,
    asunto TEXT,
    fecha_inicio DATE,
    fecha_final DATE,
    servicios REAL,
    beneficios REAL,
    nota_debito_reverso REAL,
    costo_servicio_usd REAL,
    id_estatus INTEGER DEFAULT 1,
    fecha_recibido DATE,
    fecha_devuelto DATE,
    id_receptor INTEGER,
    observaciones TEXT,
    notas TEXT,
    fecha_creacion DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion DATE DEFAULT CURRENT_DATE,
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

INSERT INTO recobros
SELECT id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final,
    CASE WHEN TRIM(COALESCE(servicios, '')) = '' THEN NULL
         WHEN INSTR(servicios, ',') > INSTR(servicios, '.') THEN CAST(REPLACE(REPLACE(servicios, '.', ''), ',', '.') AS REAL)
         ELSE CAST(REPLACE(servicios, ',', '') AS REAL) END,
    CASE WHEN TRIM(COALESCE(beneficios, '')) = '' THEN NULL
         WHEN INSTR(beneficios, ',') > INSTR(beneficios, '.') THEN CAST(REPLACE(REPLACE(beneficios, '.', ''), ',', '.') AS REAL)
         ELSE CAST(REPLACE(beneficios, ',', '') AS REAL) END,
    nota_debito_reverso,
    ROUND(
        COALESCE(CASE WHEN TRIM(COALESCE(servicios, '')) = '' THEN NULL
                      WHEN INSTR(servicios, ',') > INSTR(servicios, '.') THEN CAST(REPLACE(REPLACE(servicios, '.', ''), ',', '.') AS REAL)
                      ELSE CAST(REPLACE(servicios, ',', '') AS REAL) END, 0)
        + COALESCE(CASE WHEN TRIM(COALESCE(beneficios, '')) = '' THEN NULL
                        WHEN INSTR(beneficios, ',') > INSTR(beneficios, '.') THEN CAST(REPLACE(REPLACE(beneficios, '.', ''), ',', '.') AS REAL)
                        ELSE CAST(REPLACE(beneficios, ',', '') AS REAL) END, 0)
        - COALESCE(nota_debito_reverso, 0),
        2
    ),
    id_estatus, fecha_recibido, fecha_devuelto,
    id_receptor, observaciones, notas, fecha_creacion, fecha_actualizacion
FROM recobros_legacy_text;

CREATE TABLE recobros_documentos (
    id_recobro INTEGER NOT NULL REFERENCES recobros(id_recobro) ON DELETE CASCADE,
    id_documento INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_recobro, id_documento)
);
INSERT INTO recobros_documentos SELECT * FROM recobros_documentos_legacy_text;

CREATE TABLE hist_recobros (
    id_movimiento INTEGER PRIMARY KEY AUTOINCREMENT,
    id_recobro INTEGER NOT NULL,
    id_gerencia INTEGER,
    id_superintendencia INTEGER,
    id_emisor INTEGER,
    asunto TEXT,
    fecha_inicio DATE,
    fecha_final DATE,
    servicios REAL,
    beneficios REAL,
    nota_debito_reverso REAL,
    costo_servicio_usd REAL,
    id_estatus INTEGER,
    documentos TEXT,
    fecha_recibido DATE,
    fecha_devuelto DATE,
    id_receptor INTEGER,
    observaciones TEXT,
    notas TEXT,
    FOREIGN KEY (id_recobro) REFERENCES recobros(id_recobro),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);
INSERT INTO hist_recobros
SELECT id_movimiento, id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final,
    CASE WHEN TRIM(COALESCE(servicios, '')) = '' THEN NULL
         WHEN INSTR(servicios, ',') > INSTR(servicios, '.') THEN CAST(REPLACE(REPLACE(servicios, '.', ''), ',', '.') AS REAL)
         ELSE CAST(REPLACE(servicios, ',', '') AS REAL) END,
    CASE WHEN TRIM(COALESCE(beneficios, '')) = '' THEN NULL
         WHEN INSTR(beneficios, ',') > INSTR(beneficios, '.') THEN CAST(REPLACE(REPLACE(beneficios, '.', ''), ',', '.') AS REAL)
         ELSE CAST(REPLACE(beneficios, ',', '') AS REAL) END,
    nota_debito_reverso,
    ROUND(
        COALESCE(CASE WHEN TRIM(COALESCE(servicios, '')) = '' THEN NULL
                      WHEN INSTR(servicios, ',') > INSTR(servicios, '.') THEN CAST(REPLACE(REPLACE(servicios, '.', ''), ',', '.') AS REAL)
                      ELSE CAST(REPLACE(servicios, ',', '') AS REAL) END, 0)
        + COALESCE(CASE WHEN TRIM(COALESCE(beneficios, '')) = '' THEN NULL
                        WHEN INSTR(beneficios, ',') > INSTR(beneficios, '.') THEN CAST(REPLACE(REPLACE(beneficios, '.', ''), ',', '.') AS REAL)
                        ELSE CAST(REPLACE(beneficios, ',', '') AS REAL) END, 0)
        - COALESCE(nota_debito_reverso, 0),
        2
    ),
    id_estatus, documentos, fecha_recibido, fecha_devuelto,
    id_receptor, observaciones, notas
FROM hist_recobros_legacy_text;

DROP TABLE recobros_documentos_legacy_text;
DROP TABLE hist_recobros_legacy_text;
DROP TABLE recobros_legacy_text;

CREATE TRIGGER trg_rec_inicial AFTER INSERT ON recobros
FOR EACH ROW BEGIN
    INSERT INTO hist_recobros (id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_recobro, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.fecha_inicio, NEW.fecha_final, NEW.servicios, NEW.beneficios, NEW.nota_debito_reverso, NEW.costo_servicio_usd, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM recobros_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_recobro = NEW.id_recobro),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

CREATE TRIGGER trg_rec_auditoria AFTER UPDATE ON recobros
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.asunto IS NOT NEW.asunto OR OLD.fecha_inicio IS NOT NEW.fecha_inicio OR OLD.fecha_final IS NOT NEW.fecha_final OR OLD.servicios IS NOT NEW.servicios OR OLD.beneficios IS NOT NEW.beneficios OR OLD.nota_debito_reverso IS NOT NEW.nota_debito_reverso OR OLD.costo_servicio_usd IS NOT NEW.costo_servicio_usd OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_recobros (id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_recobro, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.fecha_inicio, NEW.fecha_final, NEW.servicios, NEW.beneficios, NEW.nota_debito_reverso, NEW.costo_servicio_usd, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM recobros_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_recobro = NEW.id_recobro),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE recobros SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_recobro = NEW.id_recobro;
END;

CREATE VIEW vw_reporte_recobros AS
SELECT r.id_recobro, g.nombre AS gerencia, s.nombre AS superintendencia, em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos, r.asunto, r.fecha_inicio, r.fecha_final,
    r.servicios, r.beneficios, r.nota_debito_reverso,
    ROUND(COALESCE(r.servicios, 0) + COALESCE(r.beneficios, 0) - COALESCE(r.nota_debito_reverso, 0), 2) AS costo_servicio_usd,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle, r.fecha_recibido, r.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor, r.observaciones, r.notas,
    r.fecha_creacion, r.fecha_actualizacion
FROM recobros r
LEFT JOIN cat_gerencia g ON r.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON r.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON r.id_emisor = em.id
LEFT JOIN cat_responsables re ON r.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON r.id_estatus = ed.id
LEFT JOIN (
    SELECT id_recobro, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM recobros_documentos rd JOIN cat_documento d ON rd.id_documento = d.id
    GROUP BY id_recobro
) d ON r.id_recobro = d.id_recobro;

CREATE INDEX idx_rec_estatus ON recobros(id_estatus);
CREATE INDEX idx_hist_rec_id ON hist_recobros(id_recobro);
CREATE INDEX idx_rec_doc_recobro ON recobros_documentos(id_recobro);
