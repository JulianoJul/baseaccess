DROP VIEW IF EXISTS vw_reporte_recobros;
DROP TRIGGER IF EXISTS trg_rec_auditoria;

UPDATE recobros
SET costo_servicio_usd = ROUND(COALESCE(servicios, 0) + COALESCE(beneficios, 0) - COALESCE(nota_debito_reverso, 0), 2);

UPDATE hist_recobros
SET costo_servicio_usd = ROUND(COALESCE(servicios, 0) + COALESCE(beneficios, 0) - COALESCE(nota_debito_reverso, 0), 2);

CREATE TRIGGER trg_rec_validar_costo_insert
BEFORE INSERT ON recobros
FOR EACH ROW
WHEN NEW.costo_servicio_usd IS NOT ROUND(COALESCE(NEW.servicios, 0) + COALESCE(NEW.beneficios, 0) - COALESCE(NEW.nota_debito_reverso, 0), 2)
BEGIN
    SELECT RAISE(ABORT, 'costo_servicio_usd no cumple la formula canonica de recobros');
END;

CREATE TRIGGER trg_rec_validar_costo_update
BEFORE UPDATE ON recobros
FOR EACH ROW
WHEN NEW.costo_servicio_usd IS NOT ROUND(COALESCE(NEW.servicios, 0) + COALESCE(NEW.beneficios, 0) - COALESCE(NEW.nota_debito_reverso, 0), 2)
BEGIN
    SELECT RAISE(ABORT, 'costo_servicio_usd no cumple la formula canonica de recobros');
END;

CREATE TRIGGER trg_hist_rec_validar_costo_insert
BEFORE INSERT ON hist_recobros
FOR EACH ROW
WHEN NEW.costo_servicio_usd IS NOT ROUND(COALESCE(NEW.servicios, 0) + COALESCE(NEW.beneficios, 0) - COALESCE(NEW.nota_debito_reverso, 0), 2)
BEGIN
    SELECT RAISE(ABORT, 'costo_servicio_usd no cumple la formula canonica de recobros');
END;

CREATE TRIGGER trg_hist_rec_validar_costo_update
BEFORE UPDATE ON hist_recobros
FOR EACH ROW
WHEN NEW.costo_servicio_usd IS NOT ROUND(COALESCE(NEW.servicios, 0) + COALESCE(NEW.beneficios, 0) - COALESCE(NEW.nota_debito_reverso, 0), 2)
BEGIN
    SELECT RAISE(ABORT, 'costo_servicio_usd no cumple la formula canonica de recobros');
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
