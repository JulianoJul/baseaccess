ALTER TABLE valuaciones ADD COLUMN tipo_cambio REAL;
ALTER TABLE hist_valuaciones ADD COLUMN tipo_cambio REAL;

DROP TRIGGER IF EXISTS trg_val_inicial;
CREATE TRIGGER trg_val_inicial AFTER INSERT ON valuaciones
FOR EACH ROW BEGIN
    INSERT INTO hist_valuaciones (id_valuacion, id_gerencia, id_superintendencia, id_emisor, solped, presupuesto_base_bs, presupuesto_base_usd, tipo_cambio, descripcion_proceso, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, nro_proceso, nro_contrato_sicac, nro_contrato_sap, id_empresa, tiempo_ejecucion, monto_adjudicado_bs, monto_adjudicado_usd, periodo_valuacion_desde, periodo_valuacion_hasta, monto_valuacion, nro_proforma, observaciones, notas)
    VALUES (NEW.id_valuacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.presupuesto_base_bs, NEW.presupuesto_base_usd, NEW.tipo_cambio, NEW.descripcion_proceso, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM valuaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_valuacion = NEW.id_valuacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.nro_proceso, NEW.nro_contrato_sicac, NEW.nro_contrato_sap, NEW.id_empresa, NEW.tiempo_ejecucion, NEW.monto_adjudicado_bs, NEW.monto_adjudicado_usd, NEW.periodo_valuacion_desde, NEW.periodo_valuacion_hasta, NEW.monto_valuacion, NEW.nro_proforma, NEW.observaciones, NEW.notas);
END;

DROP TRIGGER IF EXISTS trg_val_auditoria;
CREATE TRIGGER trg_val_auditoria AFTER UPDATE ON valuaciones
FOR EACH ROW
WHEN OLD.id_gerencia IS NOT NEW.id_gerencia OR OLD.id_superintendencia IS NOT NEW.id_superintendencia OR OLD.id_emisor IS NOT NEW.id_emisor OR OLD.solped IS NOT NEW.solped OR OLD.presupuesto_base_bs IS NOT NEW.presupuesto_base_bs OR OLD.presupuesto_base_usd IS NOT NEW.presupuesto_base_usd OR OLD.tipo_cambio IS NOT NEW.tipo_cambio OR OLD.descripcion_proceso IS NOT NEW.descripcion_proceso OR OLD.id_estatus IS NOT NEW.id_estatus OR OLD.fecha_recibido IS NOT NEW.fecha_recibido OR OLD.fecha_devuelto IS NOT NEW.fecha_devuelto OR OLD.id_receptor IS NOT NEW.id_receptor OR OLD.nro_proceso IS NOT NEW.nro_proceso OR OLD.nro_contrato_sicac IS NOT NEW.nro_contrato_sicac OR OLD.nro_contrato_sap IS NOT NEW.nro_contrato_sap OR OLD.id_empresa IS NOT NEW.id_empresa OR OLD.tiempo_ejecucion IS NOT NEW.tiempo_ejecucion OR OLD.monto_adjudicado_bs IS NOT NEW.monto_adjudicado_bs OR OLD.monto_adjudicado_usd IS NOT NEW.monto_adjudicado_usd OR OLD.periodo_valuacion_desde IS NOT NEW.periodo_valuacion_desde OR OLD.periodo_valuacion_hasta IS NOT NEW.periodo_valuacion_hasta OR OLD.monto_valuacion IS NOT NEW.monto_valuacion OR OLD.nro_proforma IS NOT NEW.nro_proforma OR OLD.observaciones IS NOT NEW.observaciones OR OLD.notas IS NOT NEW.notas
BEGIN
    INSERT INTO hist_valuaciones (id_valuacion, id_gerencia, id_superintendencia, id_emisor, solped, presupuesto_base_bs, presupuesto_base_usd, tipo_cambio, descripcion_proceso, id_estatus, documentos, fecha_recibido, fecha_devuelto, id_receptor, nro_proceso, nro_contrato_sicac, nro_contrato_sap, id_empresa, tiempo_ejecucion, monto_adjudicado_bs, monto_adjudicado_usd, periodo_valuacion_desde, periodo_valuacion_hasta, monto_valuacion, nro_proforma, observaciones, notas)
    VALUES (NEW.id_valuacion, NEW.id_gerencia, NEW.id_superintendencia, NEW.id_emisor, NEW.solped, NEW.presupuesto_base_bs, NEW.presupuesto_base_usd, NEW.tipo_cambio, NEW.descripcion_proceso, NEW.id_estatus,
        (SELECT COALESCE(GROUP_CONCAT(d.nombre, ' / '), '') FROM valuaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id WHERE ed.id_valuacion = NEW.id_valuacion),
        NEW.fecha_recibido, NEW.fecha_devuelto, NEW.id_receptor, NEW.nro_proceso, NEW.nro_contrato_sicac, NEW.nro_contrato_sap, NEW.id_empresa, NEW.tiempo_ejecucion, NEW.monto_adjudicado_bs, NEW.monto_adjudicado_usd, NEW.periodo_valuacion_desde, NEW.periodo_valuacion_hasta, NEW.monto_valuacion, NEW.nro_proforma, NEW.observaciones, NEW.notas);
    UPDATE valuaciones SET fecha_actualizacion = CURRENT_TIMESTAMP WHERE id_valuacion = NEW.id_valuacion;
END;

DROP VIEW IF EXISTS vw_reporte_valuaciones;
CREATE VIEW vw_reporte_valuaciones AS
SELECT v.id_valuacion, g.nombre AS gerencia, s.nombre AS superintendencia, em.nombre AS emisor,
    COALESCE(d.documentos, 'NO APLICA') AS documentos, v.solped, v.presupuesto_base_bs,
    v.presupuesto_base_usd, v.tipo_cambio, v.descripcion_proceso,
    COALESCE(ed.nombre, 'NO APLICA') AS estatus_detalle, v.fecha_recibido, v.fecha_devuelto,
    COALESCE(re.nombre, 'NO APLICA') AS receptor, v.nro_proceso, v.nro_contrato_sicac,
    v.nro_contrato_sap, COALESCE(emp.nombre, 'NO APLICA') AS empresa_adjudicada,
    v.tiempo_ejecucion, v.monto_adjudicado_bs, v.monto_adjudicado_usd,
    v.periodo_valuacion_desde, v.periodo_valuacion_hasta, v.monto_valuacion,
    v.nro_proforma, v.observaciones, v.notas, v.fecha_creacion, v.fecha_actualizacion
FROM valuaciones v
LEFT JOIN cat_gerencia g ON v.id_gerencia = g.id
LEFT JOIN cat_superintendencia s ON v.id_superintendencia = s.id
LEFT JOIN cat_responsables em ON v.id_emisor = em.id
LEFT JOIN cat_responsables re ON v.id_receptor = re.id
LEFT JOIN cat_estatus_detalle ed ON v.id_estatus = ed.id
LEFT JOIN cat_empresas emp ON v.id_empresa = emp.id
LEFT JOIN (
    SELECT id_valuacion, GROUP_CONCAT(d.nombre, ' / ') AS documentos
    FROM valuaciones_documentos ed JOIN cat_documento d ON ed.id_documento = d.id
    GROUP BY id_valuacion
) d ON v.id_valuacion = d.id_valuacion;
