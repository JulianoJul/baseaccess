PRAGMA foreign_keys = ON;

-- ==========================================
-- 🔹 1. CATÁLOGOS MAESTROS (Independientes)
-- ==========================================
CREATE TABLE IF NOT EXISTS cat_gerencia (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_plan_contratacion (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_modalidad (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_art (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_tipo_contrato (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_estatus_detalle (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_resultado_proceso (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_empresas (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);
CREATE TABLE IF NOT EXISTS cat_responsables (id INTEGER PRIMARY KEY, nombre TEXT UNIQUE);

CREATE TABLE IF NOT EXISTS cat_documento (
    id INTEGER PRIMARY KEY,
    nombre TEXT,
    modulo TEXT NOT NULL DEFAULT 'global',
    UNIQUE (nombre, modulo)
);

-- ==========================================
-- 🔹 2. CATÁLOGOS CON RELACIONES
-- ==========================================
CREATE TABLE IF NOT EXISTS cat_superintendencia (
    id INTEGER PRIMARY KEY,
    nombre TEXT UNIQUE,
    id_gerencia INTEGER,
    CONSTRAINT fk_sup_ger FOREIGN KEY (id_gerencia) REFERENCES cat_gerencia(id)
);

-- ==========================================
-- 🔹 3. TABLA PRINCIPAL: EXPEDIENTES
-- ==========================================
CREATE TABLE IF NOT EXISTS expedientes (
    id_expediente           INTEGER PRIMARY KEY AUTOINCREMENT,
    solped                  TEXT,
    id_gerencia             INTEGER,
    id_superintendencia     INTEGER,
    id_emisor               INTEGER,
    fecha_presupuesto_base  DATE,
    presupuesto_base_usd    REAL,
    tipo_cambio             REAL,
    presupuesto_base_bs     REAL,
    id_plan                 INTEGER,
    descripcion_proceso     TEXT,
    id_modalidad            INTEGER,
    id_art                  INTEGER,
    id_tipo_contrato        INTEGER,
    nro_acta_apertura       TEXT,
    cantidad_frentes        INTEGER,
    nro_resolucion_jd       TEXT,
    id_estatus              INTEGER DEFAULT 1,
    fecha_recibido          DATE,
    fecha_devuelto          DATE,
    id_receptor             INTEGER,
    nro_proceso             TEXT,
    id_resultado            INTEGER,
    nro_contrato_sicac      TEXT,
    nro_contrato_sap        TEXT,
    id_empresa              INTEGER,
    tiempo_ejecucion        TEXT,
    monto_adjudicado_bs     REAL,
    monto_adjudicado_usd    REAL,
    fecha_firma_contrato    DATE,
    observaciones           TEXT,
    notas                   TEXT,
    fecha_creacion          DATE DEFAULT CURRENT_DATE,
    fecha_actualizacion     DATE DEFAULT CURRENT_DATE,
    CONSTRAINT fk_exp_ger      FOREIGN KEY (id_gerencia)         REFERENCES cat_gerencia(id),
    CONSTRAINT fk_exp_sup      FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    CONSTRAINT fk_exp_emisor   FOREIGN KEY (id_emisor)           REFERENCES cat_responsables(id),
    CONSTRAINT fk_exp_receptor FOREIGN KEY (id_receptor)         REFERENCES cat_responsables(id),
    CONSTRAINT fk_exp_plan     FOREIGN KEY (id_plan)             REFERENCES cat_plan_contratacion(id),
    CONSTRAINT fk_exp_mod      FOREIGN KEY (id_modalidad)        REFERENCES cat_modalidad(id),
    CONSTRAINT fk_exp_art      FOREIGN KEY (id_art)              REFERENCES cat_art(id),
    CONSTRAINT fk_exp_tc       FOREIGN KEY (id_tipo_contrato)    REFERENCES cat_tipo_contrato(id),
    CONSTRAINT fk_exp_est      FOREIGN KEY (id_estatus)          REFERENCES cat_estatus_detalle(id),
    CONSTRAINT fk_exp_res      FOREIGN KEY (id_resultado)        REFERENCES cat_resultado_proceso(id),
    CONSTRAINT fk_exp_emp      FOREIGN KEY (id_empresa)          REFERENCES cat_empresas(id)
);

-- ==========================================
-- 🔹 3b. DOCUMENTOS POR EXPEDIENTE
-- ==========================================
CREATE TABLE IF NOT EXISTS expediente_documentos (
    id_expediente INTEGER NOT NULL REFERENCES expedientes(id_expediente) ON DELETE CASCADE,
    id_documento  INTEGER NOT NULL REFERENCES cat_documento(id),
    PRIMARY KEY (id_expediente, id_documento)
);

-- ==========================================
-- 🔹 4. HISTORIAL DE MOVIMIENTOS
-- ==========================================
CREATE TABLE IF NOT EXISTS historial_movimientos (
    id_movimiento           INTEGER PRIMARY KEY AUTOINCREMENT,
    id_expediente           INTEGER NOT NULL,
    solped                  TEXT,
    id_gerencia             INTEGER,
    id_superintendencia     INTEGER,
    id_emisor               INTEGER,
    id_receptor             INTEGER,
    id_plan                 INTEGER,
    id_modalidad            INTEGER,
    id_art                  INTEGER,
    id_tipo_contrato        INTEGER,
    id_estatus              INTEGER,
    id_resultado            INTEGER,
    id_empresa              INTEGER,
    documentos              TEXT,
    fecha_recibido          DATE,
    fecha_devuelto          DATE,
    fecha_presupuesto_base  DATE,
    fecha_firma_contrato    DATE,
    nro_proceso             TEXT,
    nro_acta_apertura       TEXT,
    nro_resolucion_jd       TEXT,
    nro_contrato_sicac      TEXT,
    nro_contrato_sap        TEXT,
    descripcion_proceso     TEXT,
    presupuesto_base_usd    REAL,
    presupuesto_base_bs     REAL,
    tipo_cambio             REAL,
    monto_adjudicado_usd    REAL,
    monto_adjudicado_bs     REAL,
    tiempo_ejecucion        TEXT,
    cantidad_frentes        INTEGER,
    observaciones           TEXT,
    notas                   TEXT,
    fecha_creacion          DATE DEFAULT CURRENT_DATE,
    FOREIGN KEY (id_expediente)       REFERENCES expedientes(id_expediente),
    FOREIGN KEY (id_gerencia)         REFERENCES cat_gerencia(id),
    FOREIGN KEY (id_superintendencia) REFERENCES cat_superintendencia(id),
    FOREIGN KEY (id_emisor)           REFERENCES cat_responsables(id),
    FOREIGN KEY (id_receptor)         REFERENCES cat_responsables(id),
    FOREIGN KEY (id_plan)             REFERENCES cat_plan_contratacion(id),
    FOREIGN KEY (id_modalidad)        REFERENCES cat_modalidad(id),
    FOREIGN KEY (id_art)              REFERENCES cat_art(id),
    FOREIGN KEY (id_tipo_contrato)    REFERENCES cat_tipo_contrato(id),
    FOREIGN KEY (id_estatus)          REFERENCES cat_estatus_detalle(id),
    FOREIGN KEY (id_resultado)        REFERENCES cat_resultado_proceso(id),
    FOREIGN KEY (id_empresa)          REFERENCES cat_empresas(id)
);

-- ==========================================
-- 🔹 5. ÍNDICES PARA RENDIMIENTO
-- ==========================================
CREATE INDEX IF NOT EXISTS idx_exp_solped              ON expedientes(solped);
CREATE INDEX IF NOT EXISTS idx_exp_gerencia            ON expedientes(id_gerencia);
CREATE INDEX IF NOT EXISTS idx_exp_estatus             ON expedientes(id_estatus);
CREATE INDEX IF NOT EXISTS idx_exp_empresa             ON expedientes(id_empresa);
CREATE INDEX IF NOT EXISTS idx_exp_fecha_presup        ON expedientes(fecha_presupuesto_base);
CREATE INDEX IF NOT EXISTS idx_exp_fecha_creacion      ON expedientes(fecha_creacion);
CREATE INDEX IF NOT EXISTS idx_exp_fecha_actualizacion ON expedientes(fecha_actualizacion);

CREATE INDEX IF NOT EXISTS idx_hist_mov_expediente     ON historial_movimientos(id_expediente);
CREATE INDEX IF NOT EXISTS idx_hist_mov_estatus        ON historial_movimientos(id_estatus);
CREATE INDEX IF NOT EXISTS idx_hist_mov_emisor         ON historial_movimientos(id_emisor);
CREATE INDEX IF NOT EXISTS idx_hist_mov_receptor       ON historial_movimientos(id_receptor);

CREATE INDEX IF NOT EXISTS idx_exp_doc_expediente      ON expediente_documentos(id_expediente);
CREATE INDEX IF NOT EXISTS idx_exp_doc_documento       ON expediente_documentos(id_documento);


-- ==========================================
-- 🔹 6. TRIGGERS DE AUDITORÍA
-- ==========================================

-- Snapshot inicial al crear expediente
DROP TRIGGER IF EXISTS trg_exp_snapshot_inicial;
CREATE TRIGGER trg_exp_snapshot_inicial AFTER INSERT ON expedientes
FOR EACH ROW
BEGIN
    INSERT INTO historial_movimientos (
        id_expediente, solped, id_gerencia, id_superintendencia,
        id_emisor, id_receptor,
        id_plan, id_modalidad, id_art, id_tipo_contrato, id_estatus,
        id_resultado, id_empresa, documentos,
        fecha_recibido, fecha_devuelto, fecha_presupuesto_base,
        fecha_firma_contrato,
        nro_proceso, nro_acta_apertura, nro_resolucion_jd,
        nro_contrato_sicac, nro_contrato_sap,
        descripcion_proceso,
        presupuesto_base_usd, presupuesto_base_bs, tipo_cambio,
        monto_adjudicado_usd, monto_adjudicado_bs,
        tiempo_ejecucion, cantidad_frentes,
        observaciones, notas
    ) VALUES (
        NEW.id_expediente, NEW.solped, NEW.id_gerencia, NEW.id_superintendencia,
        NEW.id_emisor, NEW.id_receptor,
        NEW.id_plan, NEW.id_modalidad, NEW.id_art, NEW.id_tipo_contrato,
        CASE WHEN NEW.fecha_firma_contrato IS NULL THEN 1 ELSE 2 END,
        NEW.id_resultado, NEW.id_empresa,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '')
         FROM expediente_documentos ed
         JOIN cat_documento d ON ed.id_documento = d.id
         WHERE ed.id_expediente = NEW.id_expediente),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.fecha_presupuesto_base,
        NEW.fecha_firma_contrato,
        NEW.nro_proceso, NEW.nro_acta_apertura, NEW.nro_resolucion_jd,
        NEW.nro_contrato_sicac, NEW.nro_contrato_sap,
        NEW.descripcion_proceso,
        NEW.presupuesto_base_usd, NEW.presupuesto_base_bs, NEW.tipo_cambio,
        NEW.monto_adjudicado_usd, NEW.monto_adjudicado_bs,
        NEW.tiempo_ejecucion, NEW.cantidad_frentes,
        NEW.observaciones, NEW.notas
    );

    UPDATE expedientes
    SET id_estatus = CASE WHEN NEW.fecha_firma_contrato IS NULL THEN 1 ELSE 2 END
    WHERE id_expediente = NEW.id_expediente
      AND NEW.id_estatus IS NULL;
END;

DROP TRIGGER IF EXISTS trg_exp_auditoria;
CREATE TRIGGER trg_exp_auditoria AFTER UPDATE ON expedientes
FOR EACH ROW
WHEN (OLD.solped IS NOT NEW.solped OR OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.id_plan IS NOT NEW.id_plan OR OLD.id_modalidad IS NOT NEW.id_modalidad OR OLD.id_art IS NOT NEW.id_art OR OLD.id_tipo_contrato IS NOT NEW.id_tipo_contrato OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.id_resultado IS NOT NEW.id_resultado OR OLD.id_empresa IS NOT NEW.id_empresa OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.fecha_presupuesto_base IS NOT NEW.fecha_presupuesto_base OR OLD.fecha_firma_contrato IS NOT NEW.fecha_firma_contrato OR OLD.nro_proceso IS NOT NEW.nro_proceso OR OLD.nro_acta_apertura IS NOT NEW.nro_acta_apertura OR OLD.nro_resolucion_jd IS NOT NEW.nro_resolucion_jd OR OLD.nro_contrato_sicac IS NOT NEW.nro_contrato_sicac OR OLD.nro_contrato_sap IS NOT NEW.nro_contrato_sap OR OLD.descripcion_proceso IS NOT NEW.descripcion_proceso OR OLD.presupuesto_base_usd IS NOT NEW.presupuesto_base_usd OR OLD.presupuesto_base_bs IS NOT NEW.presupuesto_base_bs OR OLD.tipo_cambio IS NOT NEW.tipo_cambio OR OLD.monto_adjudicado_usd IS NOT NEW.monto_adjudicado_usd OR OLD.monto_adjudicado_bs IS NOT NEW.monto_adjudicado_bs OR OLD.tiempo_ejecucion IS NOT NEW.tiempo_ejecucion OR OLD.cantidad_frentes IS NOT NEW.cantidad_frentes OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas)
BEGIN
    INSERT INTO historial_movimientos (
        id_expediente, solped, id_gerencia, id_superintendencia,
        id_emisor, id_receptor,
        id_plan, id_modalidad, id_art, id_tipo_contrato, id_estatus,
        id_resultado, id_empresa, documentos,
        fecha_recibido, fecha_devuelto, fecha_presupuesto_base,
        fecha_firma_contrato,
        nro_proceso, nro_acta_apertura, nro_resolucion_jd,
        nro_contrato_sicac, nro_contrato_sap,
        descripcion_proceso,
        presupuesto_base_usd, presupuesto_base_bs, tipo_cambio,
        monto_adjudicado_usd, monto_adjudicado_bs,
        tiempo_ejecucion, cantidad_frentes,
        observaciones, notas
    ) VALUES (
        NEW.id_expediente, NEW.solped, NEW.id_gerencia, NEW.id_superintendencia,
        NEW.id_emisor, NEW.id_receptor,
        NEW.id_plan, NEW.id_modalidad, NEW.id_art, NEW.id_tipo_contrato, NEW.id_estatus,
        NEW.id_resultado, NEW.id_empresa,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '')
         FROM expediente_documentos ed
         JOIN cat_documento d ON ed.id_documento = d.id
         WHERE ed.id_expediente = NEW.id_expediente),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.fecha_presupuesto_base,
        NEW.fecha_firma_contrato,
        NEW.nro_proceso, NEW.nro_acta_apertura, NEW.nro_resolucion_jd,
        NEW.nro_contrato_sicac, NEW.nro_contrato_sap,
        NEW.descripcion_proceso,
        NEW.presupuesto_base_usd, NEW.presupuesto_base_bs, NEW.tipo_cambio,
        NEW.monto_adjudicado_usd, NEW.monto_adjudicado_bs,
        NEW.tiempo_ejecucion, NEW.cantidad_frentes,
        NEW.observaciones, NEW.notas
    );

    UPDATE expedientes
    SET id_estatus = 1
    WHERE NEW.fecha_firma_contrato IS NULL
      AND OLD.fecha_firma_contrato IS NOT NULL
      AND id_expediente = NEW.id_expediente;

    UPDATE expedientes
    SET id_estatus = 2
    WHERE NEW.fecha_firma_contrato IS NOT NULL
      AND OLD.fecha_firma_contrato IS NULL
      AND id_expediente = NEW.id_expediente;

    UPDATE expedientes
    SET fecha_actualizacion = CURRENT_TIMESTAMP
    WHERE id_expediente = NEW.id_expediente;
END;

-- Trigger para snapshots de documentos (cuando cambian independientemente)
DROP TRIGGER IF EXISTS trg_exp_doc_auditoria;
CREATE TRIGGER trg_exp_doc_auditoria AFTER INSERT ON expediente_documentos
FOR EACH ROW
BEGIN
    INSERT INTO historial_movimientos (
        id_expediente, documentos,
        fecha_creacion
    ) VALUES (
        NEW.id_expediente,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '')
         FROM expediente_documentos ed
         JOIN cat_documento d ON ed.id_documento = d.id
         WHERE ed.id_expediente = NEW.id_expediente),
        CURRENT_DATE
    );
END;

-- ==========================================
-- 🔹 7. VISTA PARA EXPORTAR A EXCEL
-- ==========================================
CREATE VIEW IF NOT EXISTS vw_reporte_excel_contrataciones AS
SELECT 
    e.id_expediente,
    COALESCE(e.solped, 'NO APLICA')              AS solped,
    g.nombre                                     AS gerencia,
    s.nombre                                     AS superintendencia,
    emisor.nombre                                AS emisor,
    COALESCE(d.documentos, 'NO APLICA')          AS documentos,
    e.fecha_presupuesto_base,
    e.presupuesto_base_usd,
    e.tipo_cambio,
    e.presupuesto_base_bs,
    p.nombre                                     AS plan_contrataciones,
    e.descripcion_proceso,
    m.nombre                                     AS modalidad_contratacion,
    a.nombre                                     AS art,
    tc.nombre                                    AS tipo_contrato,
    COALESCE(e.nro_acta_apertura, 'NO APLICA')   AS nro_acta_apertura,
    e.cantidad_frentes,
    COALESCE(e.nro_resolucion_jd, 'NO APLICA')   AS nro_resolucion_jd,
    COALESCE(ed.nombre, 'NO APLICA')             AS estatus_detalle,
    e.fecha_recibido,
    e.fecha_devuelto,
    COALESCE(receptor.nombre, 'NO APLICA')       AS receptor,
    COALESCE(e.nro_proceso, 'NO APLICA')         AS nro_proceso,
    COALESCE(rp.nombre, 'NO APLICA')             AS resultados_proceso,
    COALESCE(e.nro_contrato_sicac, 'NO APLICA')  AS nro_contrato_sicac,
    COALESCE(e.nro_contrato_sap, 'NO APLICA')    AS nro_contrato_sap,
    COALESCE(emp.nombre, 'NO APLICA')            AS empresa_adjudicada,
    e.tiempo_ejecucion,
    e.monto_adjudicado_bs,
    e.monto_adjudicado_usd,
    COALESCE(e.fecha_firma_contrato, 'NO APLICA') AS fecha_firma_contrato,
    e.observaciones,
    e.notas,
    e.fecha_creacion,
    e.fecha_actualizacion
FROM expedientes e
LEFT JOIN cat_gerencia g          ON e.id_gerencia         = g.id
LEFT JOIN cat_superintendencia s  ON e.id_superintendencia = s.id
LEFT JOIN cat_plan_contratacion p ON e.id_plan             = p.id
LEFT JOIN cat_modalidad m         ON e.id_modalidad        = m.id
LEFT JOIN cat_art a               ON e.id_art              = a.id
LEFT JOIN cat_tipo_contrato tc    ON e.id_tipo_contrato    = tc.id
LEFT JOIN cat_estatus_detalle ed  ON e.id_estatus          = ed.id
LEFT JOIN cat_resultado_proceso rp ON e.id_resultado       = rp.id
LEFT JOIN cat_empresas emp        ON e.id_empresa          = emp.id
LEFT JOIN cat_responsables emisor ON e.id_emisor           = emisor.id
LEFT JOIN cat_responsables receptor ON e.id_receptor       = receptor.id
LEFT JOIN (
    SELECT id_expediente, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM expediente_documentos ed
    JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_expediente
) d ON e.id_expediente = d.id_expediente;

-- Los snapshots de documentos los consolida el backend despues de reemplazar
-- toda la relacion. Los triggers por fila producian snapshots parciales.
DROP TRIGGER IF EXISTS trg_exp_doc_auditoria;

-- ==========================================
-- 🔹 8. DATOS INICIALES (CATÁLOGOS)
-- ==========================================

-- 1. GERENCIAS
INSERT OR IGNORE INTO cat_gerencia (id, nombre) VALUES
(1, 'SIHO-A'), (2, 'TÉCNICA'), (3, 'OPERACIONES'), (4, 'SSGG'), (5, 'JURÍDICO'),
(6, 'FINANZAS'), (7, 'CONTRATACIÓN'), (8, 'RRHH'), (9, 'ASUNTOS GUBERNAMENTALES'), (10, 'COMISIÓN'),
(11, 'PROCURA'), (12, 'CONTROL DE DOCUMENTOS'), (13, 'ASUNTOS PÚBLICOS');

-- 2. SUPERINTENDENCIAS
INSERT OR IGNORE INTO cat_superintendencia (id, nombre, id_gerencia) VALUES
(1, 'SIHO-A', 1),
(2, 'INFRAESTRUCTURA', 2), (3, 'PERFORACIÓN', 2), (4, 'YACIMIENTOS', 2), (5, 'OPTIMIZACIÓN', 2),
(6, 'OPERACIÓN DE PRODUCCIÓN', 3), (7, 'MANTENIMIENTO', 3),
(8, 'SSGG', 4), (9, 'JURÍDICO', 5), (10, 'FINANZAS', 6),
(11, 'CONTRATACIÓN', 7), (12, 'RRHH', 8),
(13, 'ASUNTOS GUBERNAMENTALES', 9), (14, 'COMISIÓN', 10),
(15, 'PROCURA', 11), (16, 'CONTROL DE DOCUMENTOS', 12), (17, 'ASUNTOS PÚBLICOS', 13);

-- 3. DOCUMENTOS (individuales, por módulo)
INSERT OR IGNORE INTO cat_documento (id, nombre, modulo) VALUES
-- Expedientes
(1,  'ACTA DE INICIO SOLICITUD (A)',                                'expedientes'),
(2,  'ACTA DE MODIFICACIÓN DEL CONTRATO (A)',                       'expedientes'),
(3,  'ACTA DE OTRAS CONSIDERACIONES (A)',                           'expedientes'),
(4,  'ACTA DE OTORGAMIENTO',                                        'expedientes'),
(5,  'NOTIFICACIÓN DE ADJUDICACIÓN',                                'expedientes'),
(6,  'ACTA DE RESULTADOS DE CALIFICACIÓN Y EVALUACIÓN (A)',         'expedientes'),
(7,  'ACTO MOTIVADO',                                               'expedientes'),
(8,  'ANÁLISIS ECONÓMICO',                                          'expedientes'),
(9,  'ACTUALIZACIÓN DE PRESUPUESTO BASE',                           'expedientes'),
(10, 'ADDENDUM',                                                    'expedientes'),
(11, 'DECISIÓN DE GERENCIA APROBACIÓN DE LA MODIFICACIÓN',          'expedientes'),
(12, 'CONTRATO',                                                    'expedientes'),
(13, 'CONTRATO DE SERVICIOS',                                       'expedientes'),
(14, 'DECISIÓN DE GERENCIA',                                        'expedientes'),
(15, 'DECISIÓN DE GERENCIA INICIO',                                 'expedientes'),
(16, 'DECISIÓN DE GERENCIA MODIFICACIÓN',                           'expedientes'),
(17, 'DESCRIPCIÓN DE PROCESO',                                      'expedientes'),
(18, 'ESPECIFICACIONES TÉCNICAS',                                   'expedientes'),
(19, 'JUSTIFICACIÓN',                                               'expedientes'),
(20, 'PRESUPUESTO BASE',                                            'expedientes'),
(21, 'INFORME TÉCNICO DE PRECALIFICACIÓN',                          'expedientes');

-- 4. PLANES DE CONTRATACIÓN
INSERT OR IGNORE INTO cat_plan_contratacion (id, nombre) VALUES
(1, 'ARRASTRE 2025'), (2, 'PLAN 2026'), (3, 'ADICIONAL (DIRECTOS) 2026'), (4, 'PLAN-ADICIONAL 2026');

-- 5. MODALIDADES
INSERT OR IGNORE INTO cat_modalidad (id, nombre) VALUES
(1, 'CONCURSO ABIERTO'), (2, 'CONCURSO CERRADO'), (3, 'CONSULTA DE PRECIOS'), (4, 'CONTRATACIÓN DIRECTA');

-- 6. ARTÍCULOS NORMATIVA INTERNA
INSERT OR IGNORE INTO cat_art (id, nombre) VALUES
(1, '5 N - 08'), (2, '77 N - 01'), (3, '77 N - 02'), (4, '77 N - 03'),
(5, '101 N - 01'), (6, '101 N - 02'), (7, '101 N - 03'), (8, '101 N - 04'), (9, '5 N - 06');

-- 7. TIPO DE CONTRATO
INSERT OR IGNORE INTO cat_tipo_contrato (id, nombre) VALUES
(1, 'PU'), (2, 'SG'), (3, 'MIXTO');

-- 8. ESTATUS DETALLE
INSERT OR IGNORE INTO cat_estatus_detalle (id, nombre) VALUES
(1, 'PENDIENTE'),
(2, 'FIRMADO'),
(3, 'DEVUELTO PARA CORRECCIÓN'),
(4, 'DEVUELTO SIN FIRMA'),
(5, 'SE ENTREGA CON LA FIRMA'),
(6, 'SE ENTREGA CON LA MODIFICACIÓN'),
(7, 'SE RECIBE PARA LA FIRMA');

-- 9. RESULTADOS DEL PROCESO
INSERT OR IGNORE INTO cat_resultado_proceso (id, nombre) VALUES
(1, 'ADJUDICADO'),
(2, 'DESIERTO 113 # 1'), (3, 'DESIERTO 113 # 2'), (4, 'DESIERTO 113 # 3'),
(5, 'DESIERTO 113 # 4'), (6, 'DESIERTO 113 # 5'), (7, 'DAR POR TERMINADO');

-- 10. EMPRESAS ADJUDICADAS (catálogo sintético de ejemplo)
INSERT OR IGNORE INTO cat_empresas (id, nombre) VALUES
(1, 'CORPORACIÓN ALFA INDUSTRIAL, C.A.'),
(2, 'TRANSPORTE Y LOGÍSTICA BETA, C.A.'),
(3, 'SERVICIOS TÉCNICOS GAMMA, C.A.'),
(4, 'SUMINISTROS OPERACIONALES DELTA, S.A.'),
(5, 'INGENIERÍA Y PROYECTOS ÉPSILON, C.A.'),
(6, 'MANTENIMIENTO INTEGRAL ZETA, C.A.'),
(7, 'CORPORACIÓN INMOBILIARIA ETA, C.A.'),
(8, 'INVERSIONES INDUSTRIALES THETA, S.A.'),
(9, 'OBRAS CIVILES IOTA, C.A.'),
(10, 'EQUIPOS Y REPUESTOS KAPPA, C.A.'),
(11, 'METALMECÁNICA LAMBDA, C.A.'),
(12, 'LOGÍSTICA TERRESTRE MU, C.A.'),
(13, 'CONSTRUCCIONES Y MONTAJES NU, C.A.');

-- PRAGMA user_version se administra mediante data/sql/migrations/.
