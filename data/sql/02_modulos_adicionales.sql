PRAGMA foreign_keys = ON;

-- ==========================================
-- 📦 MÓDULOS INDEPENDIENTES
-- Cada módulo tiene su tabla pivote de documentos
-- para permitir selección múltiple desde la UI.
-- Los documentos por módulo se definen en cat_documento (modulo = '{key}').
-- ==========================================

-- ==========================================
-- 🔹 MÓDULO 1: REQUISICIÓN DE MATERIALES
-- ==========================================
CREATE TABLE IF NOT EXISTS req_materiales (
    id_requisicion        INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    descripcion_materiales TEXT,
    serial_equipo         TEXT,
    pase_sicesma          TEXT,
    id_estatus            INTEGER DEFAULT 1,
    observaciones_entrega TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_req_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_req_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_req_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_req_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_req_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS req_materiales_documentos (
    id_requisicion INTEGER NOT NULL REFERENCES req_materiales(id_requisicion) ON DELETE CASCADE,
    id_documento   INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_requisicion, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_req_materiales (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_requisicion        INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    descripcion_materiales TEXT,
    serial_equipo         TEXT,
    pase_sicesma          TEXT,
    id_estatus            INTEGER,
    documentos            TEXT,
    observaciones_entrega TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_requisicion) REFERENCES req_materiales(id_requisicion),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_req_mat_inicial;
CREATE TRIGGER trg_req_mat_inicial AFTER INSERT ON req_materiales
FOR EACH ROW BEGIN
    INSERT INTO hist_req_materiales (id_requisicion, id_gerencia, id_superintendencia, id_emisor, descripcion_materiales, serial_equipo, pase_sicesma, id_estatus, documentos, observaciones_entrega, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_requisicion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.descripcion_materiales, NEW.serial_equipo, NEW.pase_sicesma, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM req_materiales_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_requisicion = NEW.id_requisicion),
        NEW.observaciones_entrega, NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_req_mat_auditoria;
CREATE TRIGGER trg_req_mat_auditoria AFTER UPDATE ON req_materiales
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.descripcion_materiales IS NOT NEW.descripcion_materiales OR OLD.serial_equipo IS NOT NEW.serial_equipo OR OLD.pase_sicesma IS NOT NEW.pase_sicesma OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.observaciones_entrega IS NOT NEW.observaciones_entrega OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_req_materiales (id_requisicion, id_gerencia, id_superintendencia, id_emisor, descripcion_materiales, serial_equipo, pase_sicesma, id_estatus, documentos, observaciones_entrega, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_requisicion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.descripcion_materiales, NEW.serial_equipo, NEW.pase_sicesma, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM req_materiales_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_requisicion = NEW.id_requisicion),
        NEW.observaciones_entrega, NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE req_materiales SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_requisicion = NEW.id_requisicion;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_req_materiales AS
SELECT
    r.id_requisicion,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    r.descripcion_materiales,
    r.serial_equipo,
    r.pase_sicesma,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    r.observaciones_entrega,
    r.fecha_recibido,
    r.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    r.observaciones,
    r.notas,
    r.fecha_creacion,
    r.fecha_actualizacion
FROM req_materiales r
LEFT JOIN cat_gerencia g ON r.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON r.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON r.id_emisor = em.id
LEFT JOIN cat_responsables re ON r.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON r.id_estatus = ed.id
LEFT JOIN (
    SELECT id_requisicion, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM req_materiales_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_requisicion
) d ON r.id_requisicion = d.id_requisicion;

CREATE INDEX IF NOT EXISTS idx_req_mat_estatus ON req_materiales(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_req_mat_id ON hist_req_materiales(id_requisicion);
CREATE INDEX IF NOT EXISTS idx_req_doc_requisicion ON req_materiales_documentos(id_requisicion);


-- ==========================================
-- 🔹 MÓDULO 2: MEMORÁNDUM / DECISIÓN DE GERENCIA
-- ==========================================
CREATE TABLE IF NOT EXISTS memorandums (
    id_memorandum         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    asunto                TEXT,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_mem_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_mem_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_mem_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_mem_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_mem_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS memorandums_documentos (
    id_memorandum INTEGER NOT NULL REFERENCES memorandums(id_memorandum) ON DELETE CASCADE,
    id_documento  INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_memorandum, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_memorandums (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_memorandum         INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    asunto                TEXT,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_memorandum) REFERENCES memorandums(id_memorandum),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_mem_inicial;
CREATE TRIGGER trg_mem_inicial AFTER INSERT ON memorandums
FOR EACH ROW BEGIN
    INSERT INTO hist_memorandums (id_memorandum, id_gerencia, id_superintendencia, id_emisor, asunto, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_memorandum, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM memorandums_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_memorandum = NEW.id_memorandum),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_mem_auditoria;
CREATE TRIGGER trg_mem_auditoria AFTER UPDATE ON memorandums
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.asunto IS NOT NEW.asunto OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_memorandums (id_memorandum, id_gerencia, id_superintendencia, id_emisor, asunto, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_memorandum, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM memorandums_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_memorandum = NEW.id_memorandum),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE memorandums SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_memorandum = NEW.id_memorandum;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_memorandums AS
SELECT
    m.id_memorandum,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    m.asunto,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    m.fecha_recibido,
    m.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    m.observaciones,
    m.notas,
    m.fecha_creacion,
    m.fecha_actualizacion
FROM memorandums m
LEFT JOIN cat_gerencia g ON m.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON m.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON m.id_emisor = em.id
LEFT JOIN cat_responsables re ON m.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON m.id_estatus = ed.id
LEFT JOIN (
    SELECT id_memorandum, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM memorandums_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_memorandum
) d ON m.id_memorandum = d.id_memorandum;

CREATE INDEX IF NOT EXISTS idx_mem_estatus ON memorandums(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_mem_id ON hist_memorandums(id_memorandum);
CREATE INDEX IF NOT EXISTS idx_mem_doc_memorandum ON memorandums_documentos(id_memorandum);


-- ==========================================
-- 🔹 MÓDULO 3: RECOBROS
-- ==========================================
CREATE TABLE IF NOT EXISTS recobros (
    id_recobro            INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    asunto                TEXT,
    fecha_inicio          DATE,
    fecha_final           DATE,
    servicios             REAL,
    beneficios            REAL,
    nota_debito_reverso   REAL,
    costo_servicio_usd    REAL,
    fechas_adicionales    TEXT,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_rec_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_rec_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_rec_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_rec_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_rec_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS recobros_documentos (
    id_recobro   INTEGER NOT NULL REFERENCES recobros(id_recobro) ON DELETE CASCADE,
    id_documento INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_recobro, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_recobros (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_recobro            INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    asunto                TEXT,
    fecha_inicio          DATE,
    fecha_final           DATE,
    servicios             REAL,
    beneficios            REAL,
    nota_debito_reverso   REAL,
    costo_servicio_usd    REAL,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fechas_adicionales    TEXT,
    FOREIGN KEY (id_recobro) REFERENCES recobros(id_recobro),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_rec_inicial;
CREATE TRIGGER trg_rec_inicial AFTER INSERT ON recobros
FOR EACH ROW BEGIN
    INSERT INTO hist_recobros (id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final, fechas_adicionales, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_recobro, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.fecha_inicio, NEW.fecha_final, NEW.fechas_adicionales, NEW.servicios, NEW.beneficios, NEW.nota_debito_reverso, NEW.costo_servicio_usd, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM recobros_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_recobro = NEW.id_recobro),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_rec_auditoria;
CREATE TRIGGER trg_rec_auditoria AFTER UPDATE ON recobros
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.asunto IS NOT NEW.asunto OR OLD.fecha_inicio IS NOT NEW.fecha_inicio OR OLD.fecha_final IS NOT NEW.fecha_final OR OLD.fechas_adicionales IS NOT NEW.fechas_adicionales OR OLD.servicios IS NOT NEW.servicios OR OLD.beneficios IS NOT NEW.beneficios OR OLD.nota_debito_reverso IS NOT NEW.nota_debito_reverso OR OLD.costo_servicio_usd IS NOT NEW.costo_servicio_usd OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_recobros (id_recobro, id_gerencia, id_superintendencia, id_emisor, asunto, fecha_inicio, fecha_final, fechas_adicionales, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_recobro, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.asunto, NEW.fecha_inicio, NEW.fecha_final, NEW.fechas_adicionales, NEW.servicios, NEW.beneficios, NEW.nota_debito_reverso, NEW.costo_servicio_usd, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM recobros_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_recobro = NEW.id_recobro),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE recobros SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_recobro = NEW.id_recobro;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_recobros AS
SELECT
    r.id_recobro,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    r.asunto,
    r.fecha_inicio,
    r.fecha_final,
    r.fechas_adicionales,
    r.servicios,
    r.beneficios,
    r.nota_debito_reverso,
    r.costo_servicio_usd,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    r.fecha_recibido,
    r.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    r.observaciones,
    r.notas,
    r.fecha_creacion,
    r.fecha_actualizacion
FROM recobros r
LEFT JOIN cat_gerencia g ON r.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON r.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON r.id_emisor = em.id
LEFT JOIN cat_responsables re ON r.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON r.id_estatus = ed.id
LEFT JOIN (
    SELECT id_recobro, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM recobros_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_recobro
) d ON r.id_recobro = d.id_recobro;

CREATE INDEX IF NOT EXISTS idx_rec_estatus ON recobros(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_rec_id ON hist_recobros(id_recobro);
CREATE INDEX IF NOT EXISTS idx_rec_doc_recobro ON recobros_documentos(id_recobro);


-- ==========================================
-- 🔹 MÓDULO 4: VALUACIONES
-- ==========================================
CREATE TABLE IF NOT EXISTS valuaciones (
    id_valuacion          INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    solped                TEXT,
    presupuesto_base_bs   REAL,
    presupuesto_base_usd  REAL,
    descripcion_proceso   TEXT,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    nro_proceso           TEXT,
    nro_contrato_sicac    TEXT,
    nro_contrato_sap      TEXT,
    id_empresa            INTEGER,
    tiempo_ejecucion      TEXT,
    monto_adjudicado_bs   REAL,
    monto_adjudicado_usd  REAL,
    periodo_valuacion_desde DATE,
    periodo_valuacion_hasta DATE,
    monto_valuacion       REAL,
    nro_proforma          TEXT,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_val_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_val_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_val_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_val_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_val_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id),
    CONSTRAINT fk_val_emp FOREIGN KEY (id_empresa) REFERENCES cat_empresas(id)
);

CREATE TABLE IF NOT EXISTS valuaciones_documentos (
    id_valuacion INTEGER NOT NULL REFERENCES valuaciones(id_valuacion) ON DELETE CASCADE,
    id_documento INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_valuacion, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_valuaciones (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_valuacion          INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    solped                TEXT,
    presupuesto_base_bs   REAL,
    presupuesto_base_usd  REAL,
    descripcion_proceso   TEXT,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    nro_proceso           TEXT,
    nro_contrato_sicac    TEXT,
    nro_contrato_sap      TEXT,
    id_empresa            INTEGER,
    tiempo_ejecucion      TEXT,
    monto_adjudicado_bs   REAL,
    monto_adjudicado_usd  REAL,
    periodo_valuacion_desde DATE,
    periodo_valuacion_hasta DATE,
    monto_valuacion       REAL,
    nro_proforma          TEXT,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_valuacion) REFERENCES valuaciones(id_valuacion),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id),
    FOREIGN KEY (id_empresa) REFERENCES cat_empresas(id)
);

DROP TRIGGER IF EXISTS trg_val_inicial;
CREATE TRIGGER trg_val_inicial AFTER INSERT ON valuaciones
FOR EACH ROW BEGIN
    INSERT INTO hist_valuaciones (id_valuacion, id_gerencia, id_superintendencia, id_emisor, solped, presupuesto_base_bs, presupuesto_base_usd, descripcion_proceso, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, nro_proceso, nro_contrato_sicac, nro_contrato_sap, id_empresa, tiempo_ejecucion, monto_adjudicado_bs, monto_adjudicado_usd, periodo_valuacion_desde, periodo_valuacion_hasta, monto_valuacion, nro_proforma, observaciones, notas)
    VALUES (NEW.id_valuacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.presupuesto_base_bs, NEW.presupuesto_base_usd, NEW.descripcion_proceso, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM valuaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_valuacion = NEW.id_valuacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.nro_proceso, NEW.nro_contrato_sicac, NEW.nro_contrato_sap, NEW.id_empresa, NEW.tiempo_ejecucion, NEW.monto_adjudicado_bs, NEW.monto_adjudicado_usd, NEW.periodo_valuacion_desde, NEW.periodo_valuacion_hasta, NEW.monto_valuacion, NEW.nro_proforma, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_val_auditoria;
CREATE TRIGGER trg_val_auditoria AFTER UPDATE ON valuaciones
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.solped IS NOT NEW.solped OR OLD.presupuesto_base_bs IS NOT NEW.presupuesto_base_bs OR OLD.presupuesto_base_usd IS NOT NEW.presupuesto_base_usd OR OLD.descripcion_proceso IS NOT NEW.descripcion_proceso OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.nro_proceso IS NOT NEW.nro_proceso OR OLD.nro_contrato_sicac IS NOT NEW.nro_contrato_sicac OR OLD.nro_contrato_sap IS NOT NEW.nro_contrato_sap OR OLD.id_empresa IS NOT NEW.id_empresa OR OLD.tiempo_ejecucion IS NOT NEW.tiempo_ejecucion OR OLD.monto_adjudicado_bs IS NOT NEW.monto_adjudicado_bs OR OLD.monto_adjudicado_usd IS NOT NEW.monto_adjudicado_usd OR OLD.periodo_valuacion_desde IS NOT NEW.periodo_valuacion_desde OR OLD.periodo_valuacion_hasta IS NOT NEW.periodo_valuacion_hasta OR OLD.monto_valuacion IS NOT NEW.monto_valuacion OR OLD.nro_proforma IS NOT NEW.nro_proforma OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_valuaciones (id_valuacion, id_gerencia, id_superintendencia, id_emisor, solped, presupuesto_base_bs, presupuesto_base_usd, descripcion_proceso, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, nro_proceso, nro_contrato_sicac, nro_contrato_sap, id_empresa, tiempo_ejecucion, monto_adjudicado_bs, monto_adjudicado_usd, periodo_valuacion_desde, periodo_valuacion_hasta, monto_valuacion, nro_proforma, observaciones, notas)
    VALUES (NEW.id_valuacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.presupuesto_base_bs, NEW.presupuesto_base_usd, NEW.descripcion_proceso, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM valuaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_valuacion = NEW.id_valuacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.nro_proceso, NEW.nro_contrato_sicac, NEW.nro_contrato_sap, NEW.id_empresa, NEW.tiempo_ejecucion, NEW.monto_adjudicado_bs, NEW.monto_adjudicado_usd, NEW.periodo_valuacion_desde, NEW.periodo_valuacion_hasta, NEW.monto_valuacion, NEW.nro_proforma, NEW.observaciones, NEW.notas);
    UPDATE valuaciones SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_valuacion = NEW.id_valuacion;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_valuaciones AS
SELECT
    v.id_valuacion,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    v.solped,
    v.presupuesto_base_bs,
    v.presupuesto_base_usd,
    v.descripcion_proceso,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    v.fecha_recibido,
    v.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    v.nro_proceso,
    v.nro_contrato_sicac,
    v.nro_contrato_sap,
    COALESCE(emp.nombre, 'NO APLICA') AS empresa_adjudicada,
    v.tiempo_ejecucion,
    v.monto_adjudicado_bs,
    v.monto_adjudicado_usd,
    v.periodo_valuacion_desde,
    v.periodo_valuacion_hasta,
    v.monto_valuacion,
    v.nro_proforma,
    v.observaciones,
    v.notas,
    v.fecha_creacion,
    v.fecha_actualizacion
FROM valuaciones v
LEFT JOIN cat_gerencia g ON v.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON v.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON v.id_emisor = em.id
LEFT JOIN cat_responsables re ON v.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON v.id_estatus = ed.id
LEFT JOIN cat_empresas emp ON v.id_empresa = emp.id
LEFT JOIN (
    SELECT id_valuacion, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM valuaciones_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_valuacion
) d ON v.id_valuacion = d.id_valuacion;

CREATE INDEX IF NOT EXISTS idx_val_estatus ON valuaciones(id_estatus);
CREATE INDEX IF NOT EXISTS idx_val_empresa ON valuaciones(id_empresa);
CREATE INDEX IF NOT EXISTS idx_hist_val_id ON hist_valuaciones(id_valuacion);
CREATE INDEX IF NOT EXISTS idx_val_doc_valuacion ON valuaciones_documentos(id_valuacion);


-- ==========================================
-- 🔹 MÓDULO 5: PARA APROBACIÓN JD
-- ==========================================
CREATE TABLE IF NOT EXISTS aprobacion_jd (
    id_aprobacion_jd      INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    solped                TEXT,
    fecha_presupuesto_base DATE,
    presupuesto_base_bs   REAL,
    tipo_cambio           REAL,
    presupuesto_base_usd  REAL,
    id_plan               INTEGER,
    descripcion_proceso   TEXT,
    cantidad_frentes      INTEGER,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    tiempo_ejecucion      TEXT,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_jd_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_jd_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_jd_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_jd_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_jd_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id),
    CONSTRAINT fk_jd_plan FOREIGN KEY (id_plan) REFERENCES cat_plan_contratacion(id)
);

CREATE TABLE IF NOT EXISTS aprobacion_jd_documentos (
    id_aprobacion_jd INTEGER NOT NULL REFERENCES aprobacion_jd(id_aprobacion_jd) ON DELETE CASCADE,
    id_documento     INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_aprobacion_jd, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_aprobacion_jd (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_aprobacion_jd      INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    solped                TEXT,
    fecha_presupuesto_base DATE,
    presupuesto_base_bs   REAL,
    tipo_cambio           REAL,
    presupuesto_base_usd  REAL,
    id_plan               INTEGER,
    descripcion_proceso   TEXT,
    cantidad_frentes      INTEGER,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    tiempo_ejecucion      TEXT,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_aprobacion_jd) REFERENCES aprobacion_jd(id_aprobacion_jd),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id),
    FOREIGN KEY (id_plan) REFERENCES cat_plan_contratacion(id)
);

DROP TRIGGER IF EXISTS trg_jd_inicial;
CREATE TRIGGER trg_jd_inicial AFTER INSERT ON aprobacion_jd
FOR EACH ROW BEGIN
    INSERT INTO hist_aprobacion_jd (id_aprobacion_jd, id_gerencia, id_superintendencia, id_emisor, solped, fecha_presupuesto_base, presupuesto_base_bs, tipo_cambio, presupuesto_base_usd, id_plan, descripcion_proceso, cantidad_frentes, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, tiempo_ejecucion, observaciones, notas)
    VALUES (NEW.id_aprobacion_jd, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.fecha_presupuesto_base, NEW.presupuesto_base_bs, NEW.tipo_cambio, NEW.presupuesto_base_usd, NEW.id_plan, NEW.descripcion_proceso, NEW.cantidad_frentes, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM aprobacion_jd_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_aprobacion_jd = NEW.id_aprobacion_jd),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.tiempo_ejecucion, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_jd_auditoria;
CREATE TRIGGER trg_jd_auditoria AFTER UPDATE ON aprobacion_jd
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.solped IS NOT NEW.solped OR OLD.fecha_presupuesto_base IS NOT NEW.fecha_presupuesto_base OR OLD.presupuesto_base_bs IS NOT NEW.presupuesto_base_bs OR OLD.tipo_cambio IS NOT NEW.tipo_cambio OR OLD.presupuesto_base_usd IS NOT NEW.presupuesto_base_usd OR OLD.id_plan IS NOT NEW.id_plan OR OLD.descripcion_proceso IS NOT NEW.descripcion_proceso OR OLD.cantidad_frentes IS NOT NEW.cantidad_frentes OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.tiempo_ejecucion IS NOT NEW.tiempo_ejecucion OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_aprobacion_jd (id_aprobacion_jd, id_gerencia, id_superintendencia, id_emisor, solped, fecha_presupuesto_base, presupuesto_base_bs, tipo_cambio, presupuesto_base_usd, id_plan, descripcion_proceso, cantidad_frentes, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, tiempo_ejecucion, observaciones, notas)
    VALUES (NEW.id_aprobacion_jd, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.fecha_presupuesto_base, NEW.presupuesto_base_bs, NEW.tipo_cambio, NEW.presupuesto_base_usd, NEW.id_plan, NEW.descripcion_proceso, NEW.cantidad_frentes, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM aprobacion_jd_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_aprobacion_jd = NEW.id_aprobacion_jd),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.tiempo_ejecucion, NEW.observaciones, NEW.notas);
    UPDATE aprobacion_jd SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_aprobacion_jd = NEW.id_aprobacion_jd;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_aprobacion_jd AS
SELECT
    j.id_aprobacion_jd,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    j.solped,
    j.fecha_presupuesto_base,
    j.presupuesto_base_bs,
    j.tipo_cambio,
    j.presupuesto_base_usd,
    p.nombre AS plan_contrataciones,
    j.descripcion_proceso,
    j.cantidad_frentes,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    j.fecha_recibido,
    j.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    j.tiempo_ejecucion,
    j.observaciones,
    j.notas,
    j.fecha_creacion,
    j.fecha_actualizacion
FROM aprobacion_jd j
LEFT JOIN cat_gerencia g ON j.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON j.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON j.id_emisor = em.id
LEFT JOIN cat_responsables re ON j.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON j.id_estatus = ed.id
LEFT JOIN cat_plan_contratacion p ON j.id_plan = p.id
LEFT JOIN (
    SELECT id_aprobacion_jd, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM aprobacion_jd_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_aprobacion_jd
) d ON j.id_aprobacion_jd = d.id_aprobacion_jd;

CREATE INDEX IF NOT EXISTS idx_jd_estatus ON aprobacion_jd(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_jd_id ON hist_aprobacion_jd(id_aprobacion_jd);
CREATE INDEX IF NOT EXISTS idx_jd_doc_aprobacion ON aprobacion_jd_documentos(id_aprobacion_jd);


-- ==========================================
-- 🔹 MÓDULO 6: CERTIFICACIÓN BDU
-- ==========================================
CREATE TABLE IF NOT EXISTS certificacion_bdu (
    id_certificacion_bdu  INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    presupuesto_base_total_usd REAL,
    monto_adjudicado_total_usd REAL,
    monto_contrato        REAL,
    monto_ejecutado       REAL,
    monto_pagado          REAL,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_bdu_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_bdu_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_bdu_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_bdu_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_bdu_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS certificacion_bdu_documentos (
    id_certificacion_bdu INTEGER NOT NULL REFERENCES certificacion_bdu(id_certificacion_bdu) ON DELETE CASCADE,
    id_documento         INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_certificacion_bdu, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_certificacion_bdu (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_certificacion_bdu  INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    presupuesto_base_total_usd REAL,
    monto_adjudicado_total_usd REAL,
    monto_contrato        REAL,
    monto_ejecutado       REAL,
    monto_pagado          REAL,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_certificacion_bdu) REFERENCES certificacion_bdu(id_certificacion_bdu),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_bdu_inicial;
CREATE TRIGGER trg_bdu_inicial AFTER INSERT ON certificacion_bdu
FOR EACH ROW BEGIN
    INSERT INTO hist_certificacion_bdu (id_certificacion_bdu, id_gerencia, id_superintendencia, id_emisor, presupuesto_base_total_usd, monto_adjudicado_total_usd, monto_contrato, monto_ejecutado, monto_pagado, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_certificacion_bdu, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.presupuesto_base_total_usd, NEW.monto_adjudicado_total_usd, NEW.monto_contrato, NEW.monto_ejecutado, NEW.monto_pagado, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM certificacion_bdu_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_certificacion_bdu = NEW.id_certificacion_bdu),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_bdu_auditoria;
CREATE TRIGGER trg_bdu_auditoria AFTER UPDATE ON certificacion_bdu
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.presupuesto_base_total_usd IS NOT NEW.presupuesto_base_total_usd OR OLD.monto_adjudicado_total_usd IS NOT NEW.monto_adjudicado_total_usd OR OLD.monto_contrato IS NOT NEW.monto_contrato OR OLD.monto_ejecutado IS NOT NEW.monto_ejecutado OR OLD.monto_pagado IS NOT NEW.monto_pagado OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_certificacion_bdu (id_certificacion_bdu, id_gerencia, id_superintendencia, id_emisor, presupuesto_base_total_usd, monto_adjudicado_total_usd, monto_contrato, monto_ejecutado, monto_pagado, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_certificacion_bdu, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.presupuesto_base_total_usd, NEW.monto_adjudicado_total_usd, NEW.monto_contrato, NEW.monto_ejecutado, NEW.monto_pagado, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM certificacion_bdu_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_certificacion_bdu = NEW.id_certificacion_bdu),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE certificacion_bdu SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_certificacion_bdu = NEW.id_certificacion_bdu;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_certificacion_bdu AS
SELECT
    b.id_certificacion_bdu,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    b.presupuesto_base_total_usd,
    b.monto_adjudicado_total_usd,
    b.monto_contrato,
    b.monto_ejecutado,
    b.monto_pagado,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    b.fecha_recibido,
    b.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    b.observaciones,
    b.notas,
    b.fecha_creacion,
    b.fecha_actualizacion
FROM certificacion_bdu b
LEFT JOIN cat_gerencia g ON b.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON b.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON b.id_emisor = em.id
LEFT JOIN cat_responsables re ON b.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON b.id_estatus = ed.id
LEFT JOIN (
    SELECT id_certificacion_bdu, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM certificacion_bdu_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_certificacion_bdu
) d ON b.id_certificacion_bdu = d.id_certificacion_bdu;

CREATE INDEX IF NOT EXISTS idx_bdu_estatus ON certificacion_bdu(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_bdu_id ON hist_certificacion_bdu(id_certificacion_bdu);
CREATE INDEX IF NOT EXISTS idx_bdu_doc_certif ON certificacion_bdu_documentos(id_certificacion_bdu);


-- ==========================================
-- 🔹 MÓDULO 7: VACACIONES
-- ==========================================
CREATE TABLE IF NOT EXISTS vacaciones (
    id_vacacion           INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    anio                  INTEGER,
    cantidad_dias         INTEGER,
    fecha_desde           DATE,
    fecha_hasta           DATE,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_vac_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_vac_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_vac_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_vac_re  FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_vac_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS vacaciones_documentos (
    id_vacacion  INTEGER NOT NULL REFERENCES vacaciones(id_vacacion) ON DELETE CASCADE,
    id_documento INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_vacacion, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_vacaciones (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_vacacion           INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    anio                  INTEGER,
    cantidad_dias         INTEGER,
    fecha_desde           DATE,
    fecha_hasta           DATE,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    fecha_devuelto        DATE,
    id_receptor           INTEGER,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_vacacion) REFERENCES vacaciones(id_vacacion),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_vac_inicial;
CREATE TRIGGER trg_vac_inicial AFTER INSERT ON vacaciones
FOR EACH ROW BEGIN
    INSERT INTO hist_vacaciones (id_vacacion, id_gerencia, id_superintendencia, id_emisor, anio, cantidad_dias, fecha_desde, fecha_hasta, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_vacacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.anio, NEW.cantidad_dias, NEW.fecha_desde, NEW.fecha_hasta, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM vacaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_vacacion = NEW.id_vacacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_vac_auditoria;
CREATE TRIGGER trg_vac_auditoria AFTER UPDATE ON vacaciones
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.anio IS NOT NEW.anio OR OLD.cantidad_dias IS NOT NEW.cantidad_dias OR OLD.fecha_desde IS NOT NEW.fecha_desde OR OLD.fecha_hasta IS NOT NEW.fecha_hasta OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_vacaciones (id_vacacion, id_gerencia, id_superintendencia, id_emisor, anio, cantidad_dias, fecha_desde, fecha_hasta, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, observaciones, notas)
    VALUES (NEW.id_vacacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.anio, NEW.cantidad_dias, NEW.fecha_desde, NEW.fecha_hasta, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM vacaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_vacacion = NEW.id_vacacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.observaciones, NEW.notas);
    UPDATE vacaciones SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_vacacion = NEW.id_vacacion;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_vacaciones AS
SELECT
    v.id_vacacion,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    v.anio,
    v.cantidad_dias,
    v.fecha_desde,
    v.fecha_hasta,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    v.fecha_recibido,
    v.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor,
    v.observaciones,
    v.notas,
    v.fecha_creacion,
    v.fecha_actualizacion
FROM vacaciones v
LEFT JOIN cat_gerencia g ON v.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON v.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON v.id_emisor = em.id
LEFT JOIN cat_responsables re ON v.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON v.id_estatus = ed.id
LEFT JOIN (
    SELECT id_vacacion, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM vacaciones_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_vacacion
) d ON v.id_vacacion = d.id_vacacion;

CREATE INDEX IF NOT EXISTS idx_vac_estatus ON vacaciones(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_vac_id ON hist_vacaciones(id_vacacion);
CREATE INDEX IF NOT EXISTS idx_vac_doc_vacacion ON vacaciones_documentos(id_vacacion);


-- ==========================================
-- 🔹 MÓDULO 8: REPOSO MÉDICO
-- ==========================================
CREATE TABLE IF NOT EXISTS reposos_medicos (
    id_reposo_medico      INTEGER PRIMARY KEY AUTOINCREMENT,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    dias_periodo          INTEGER,
    fecha_desde           DATE,
    fecha_hasta           DATE,
    id_estatus            INTEGER DEFAULT 1,
    fecha_recibido        DATE,
    observaciones         TEXT,
    notas                 TEXT,
    fecha_creacion        DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion   DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_rep_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    CONSTRAINT fk_rep_sup FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_rep_em  FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    CONSTRAINT fk_rep_est FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

CREATE TABLE IF NOT EXISTS reposos_medicos_documentos (
    id_reposo_medico INTEGER NOT NULL REFERENCES reposos_medicos(id_reposo_medico) ON DELETE CASCADE,
    id_documento     INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_reposo_medico, id_documento)
);

CREATE TABLE IF NOT EXISTS hist_reposos_medicos (
    id_movimiento         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_reposo_medico      INTEGER NOT NULL,
    id_gerencia           INTEGER,
    id_superintendencia   INTEGER,
    id_emisor             INTEGER,
    dias_periodo          INTEGER,
    fecha_desde           DATE,
    fecha_hasta           DATE,
    id_estatus            INTEGER,
    documentos            TEXT,
    fecha_recibido        DATE,
    observaciones         TEXT,
    notas                 TEXT,
    FOREIGN KEY (id_reposo_medico) REFERENCES reposos_medicos(id_reposo_medico),
    FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor) REFERENCES cat_responsables(id),
    FOREIGN KEY (id_estatus) REFERENCES cat_estatus_detalle(id)
);

DROP TRIGGER IF EXISTS trg_rep_inicial;
CREATE TRIGGER trg_rep_inicial AFTER INSERT ON reposos_medicos
FOR EACH ROW BEGIN
    INSERT INTO hist_reposos_medicos (id_reposo_medico, id_gerencia, id_superintendencia, id_emisor, dias_periodo, fecha_desde, fecha_hasta, id_estatus, documentos, fecha_recibido, observaciones, notas)
    VALUES (NEW.id_reposo_medico, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.dias_periodo, NEW.fecha_desde, NEW.fecha_hasta, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM reposos_medicos_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_reposo_medico = NEW.id_reposo_medico),
        NEW.fecha_recibido, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_rep_auditoria;
CREATE TRIGGER trg_rep_auditoria AFTER UPDATE ON reposos_medicos
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.dias_periodo IS NOT NEW.dias_periodo OR OLD.fecha_desde IS NOT NEW.fecha_desde OR OLD.fecha_hasta IS NOT NEW.fecha_hasta OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_reposos_medicos (id_reposo_medico, id_gerencia, id_superintendencia, id_emisor, dias_periodo, fecha_desde, fecha_hasta, id_estatus, documentos, fecha_recibido, observaciones, notas)
    VALUES (NEW.id_reposo_medico, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.dias_periodo, NEW.fecha_desde, NEW.fecha_hasta, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM reposos_medicos_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_reposo_medico = NEW.id_reposo_medico),
        NEW.fecha_recibido, NEW.observaciones, NEW.notas);
    UPDATE reposos_medicos SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_reposo_medico = NEW.id_reposo_medico;
END;

CREATE VIEW IF NOT EXISTS vw_reporte_reposos_medicos AS
SELECT
    r.id_reposo_medico,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos,
    r.dias_periodo,
    r.fecha_desde,
    r.fecha_hasta,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle,
    r.fecha_recibido,
    r.observaciones,
    r.notas,
    r.fecha_creacion,
    r.fecha_actualizacion
FROM reposos_medicos r
LEFT JOIN cat_gerencia g ON r.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON r.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON r.id_emisor = em.id
LEFT JOIN cat_estatus_detalle ed ON r.id_estatus = ed.id
LEFT JOIN (
    SELECT id_reposo_medico, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM reposos_medicos_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_reposo_medico
) d ON r.id_reposo_medico = d.id_reposo_medico;

CREATE INDEX IF NOT EXISTS idx_rep_estatus ON reposos_medicos(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_rep_id ON hist_reposos_medicos(id_reposo_medico);
CREATE INDEX IF NOT EXISTS idx_rep_doc_reposo ON reposos_medicos_documentos(id_reposo_medico);

-- Los documentos se guardan en bloque y el backend crea un snapshot completo.
DROP TRIGGER IF EXISTS trg_req_mat_docs_auditoria;
DROP TRIGGER IF EXISTS trg_mem_docs_auditoria;
DROP TRIGGER IF EXISTS trg_rec_docs_auditoria;
DROP TRIGGER IF EXISTS trg_val_docs_auditoria;
DROP TRIGGER IF EXISTS trg_apr_docs_auditoria;
DROP TRIGGER IF EXISTS trg_cert_docs_auditoria;
DROP TRIGGER IF EXISTS trg_vac_docs_auditoria;
DROP TRIGGER IF EXISTS trg_rep_docs_auditoria;
