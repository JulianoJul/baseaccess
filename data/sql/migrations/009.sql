-- ==========================================
-- Mecanismo de hojas / años
-- Separa los registros de cada modulo por año
-- mediante una hoja activa (bd_hojas).
-- ==========================================

-- 1. Hojas
CREATE TABLE IF NOT EXISTS bd_hojas (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    anio           INTEGER NOT NULL UNIQUE,
    activo         INTEGER NOT NULL DEFAULT 0,
    fecha_creacion TEXT NOT NULL DEFAULT (datetime('now', 'localtime'))
);
CREATE INDEX IF NOT EXISTS idx_bd_hojas_activo ON bd_hojas(activo);

-- 2. Seed: hoja del anio actual (solo si la tabla esta vacia)
INSERT INTO bd_hojas (anio, activo)
SELECT CAST(strftime('%Y', 'now') AS INTEGER), 1
WHERE NOT EXISTS (SELECT 1 FROM bd_hojas);

-- 3. Pertenencia de catalogos por hoja
CREATE TABLE IF NOT EXISTS cat_hojas (
    tabla    TEXT NOT NULL,
    id_valor INTEGER NOT NULL,
    id_hoja  INTEGER NOT NULL REFERENCES bd_hojas(id) ON DELETE CASCADE,
    PRIMARY KEY (tabla, id_valor, id_hoja)
) WITHOUT ROWID;

-- 4. Backfill: los valores existentes pertenecen a la hoja activa
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_gerencia', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_gerencia;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_superintendencia', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_superintendencia;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_documento', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_documento;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_plan_contratacion', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_plan_contratacion;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_modalidad', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_modalidad;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_art', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_art;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_tipo_contrato', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_tipo_contrato;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_estatus_detalle', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_estatus_detalle;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_resultado_proceso', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_resultado_proceso;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_empresas', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_empresas;
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_responsables', id, (SELECT id FROM bd_hojas WHERE activo = 1) FROM cat_responsables;

-- 5. id_hoja en las tablas de modulo (pertenencia del registro a una hoja)
ALTER TABLE expedientes ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_expedientes_id_hoja ON expedientes(id_hoja);

ALTER TABLE req_materiales ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_req_materiales_id_hoja ON req_materiales(id_hoja);

ALTER TABLE memorandums ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_memorandums_id_hoja ON memorandums(id_hoja);

ALTER TABLE recobros ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_recobros_id_hoja ON recobros(id_hoja);

ALTER TABLE valuaciones ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_valuaciones_id_hoja ON valuaciones(id_hoja);

ALTER TABLE aprobacion_jd ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_aprobacion_jd_id_hoja ON aprobacion_jd(id_hoja);

ALTER TABLE certificacion_bdu ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_certificacion_bdu_id_hoja ON certificacion_bdu(id_hoja);

ALTER TABLE vacaciones ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_vacaciones_id_hoja ON vacaciones(id_hoja);

ALTER TABLE reposos_medicos ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;
CREATE INDEX IF NOT EXISTS idx_reposos_medicos_id_hoja ON reposos_medicos(id_hoja);

-- 5b. Entrada libre de DOCUMENTO por registro
ALTER TABLE expedientes ADD COLUMN documentos_texto TEXT;
ALTER TABLE req_materiales ADD COLUMN documentos_texto TEXT;
ALTER TABLE memorandums ADD COLUMN documentos_texto TEXT;
ALTER TABLE recobros ADD COLUMN documentos_texto TEXT;
ALTER TABLE valuaciones ADD COLUMN documentos_texto TEXT;
ALTER TABLE aprobacion_jd ADD COLUMN documentos_texto TEXT;
ALTER TABLE certificacion_bdu ADD COLUMN documentos_texto TEXT;
ALTER TABLE vacaciones ADD COLUMN documentos_texto TEXT;
ALTER TABLE reposos_medicos ADD COLUMN documentos_texto TEXT;

-- 6. Papelera: hoja de la que proviene el registro eliminado
ALTER TABLE papelera ADD COLUMN id_hoja INTEGER NOT NULL DEFAULT 1;

-- 7. Recreacion de las vistas con id_hoja y la entrada libre de documentos.
--    Se conservan TODAS las columnas originales; solo se agrega id_hoja y se
--    ajusta el calculo de documentos.

DROP VIEW IF EXISTS vw_reporte_excel_contrataciones;
CREATE VIEW vw_reporte_excel_contrataciones AS
SELECT
    e.id_expediente,
    e.id_hoja AS id_hoja,
    COALESCE(e.solped, 'NO APLICA')              AS solped,
    g.nombre                                     AS gerencia,
    s.nombre                                     AS superintendencia,
    emisor.nombre                                AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(e.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN e.documentos_texto
        WHEN TRIM(COALESCE(e.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || e.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_req_materiales;
CREATE VIEW vw_reporte_req_materiales AS
SELECT
    r.id_requisicion,
    r.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(r.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN r.documentos_texto
        WHEN TRIM(COALESCE(r.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || r.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_memorandums;
CREATE VIEW vw_reporte_memorandums AS
SELECT
    m.id_memorandum,
    m.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(m.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN m.documentos_texto
        WHEN TRIM(COALESCE(m.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || m.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_recobros;
CREATE VIEW vw_reporte_recobros AS
SELECT
    r.id_recobro,
    r.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(r.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN r.documentos_texto
        WHEN TRIM(COALESCE(r.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || r.documentos_texto
    END AS documentos,
    r.asunto,
    r.fecha_inicio,
    r.fecha_final,
    r.servicios,
    r.beneficios,
    r.nota_debito_reverso,
    ROUND(COALESCE(r.servicios, 0) + COALESCE(r.beneficios, 0) - COALESCE(r.nota_debito_reverso, 0), 2) AS costo_servicio_usd,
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

DROP VIEW IF EXISTS vw_reporte_valuaciones;
CREATE VIEW vw_reporte_valuaciones AS
SELECT
    v.id_valuacion,
    v.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(v.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN v.documentos_texto
        WHEN TRIM(COALESCE(v.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || v.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_aprobacion_jd;
CREATE VIEW vw_reporte_aprobacion_jd AS
SELECT
    j.id_aprobacion_jd,
    j.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(j.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN j.documentos_texto
        WHEN TRIM(COALESCE(j.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || j.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_certificacion_bdu;
CREATE VIEW vw_reporte_certificacion_bdu AS
SELECT
    b.id_certificacion_bdu,
    b.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(b.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN b.documentos_texto
        WHEN TRIM(COALESCE(b.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || b.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_vacaciones;
CREATE VIEW vw_reporte_vacaciones AS
SELECT
    v.id_vacacion,
    v.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(v.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN v.documentos_texto
        WHEN TRIM(COALESCE(v.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || v.documentos_texto
    END AS documentos,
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

DROP VIEW IF EXISTS vw_reporte_reposos_medicos;
CREATE VIEW vw_reporte_reposos_medicos AS
SELECT
    r.id_reposo_medico,
    r.id_hoja AS id_hoja,
    g.nombre AS gerencia,
    s.nombre AS superintendencia,
    em.nombre AS emisor,
    CASE
        WHEN TRIM(COALESCE(d.documentos, '')) = '' AND TRIM(COALESCE(r.documentos_texto, '')) = '' THEN 'NO APLICA'
        WHEN TRIM(COALESCE(d.documentos, '')) = '' THEN r.documentos_texto
        WHEN TRIM(COALESCE(r.documentos_texto, '')) = '' THEN TRIM(d.documentos)
        ELSE TRIM(d.documentos) || ' / ' || r.documentos_texto
    END AS documentos,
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
