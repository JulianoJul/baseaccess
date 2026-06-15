-- 014: El estatus importado del Excel se respeta.
--
-- El trigger trg_exp_snapshot_inicial derivaba el estatus de
-- fecha_firma_contrato (sin fecha -> PENDIENTE) sobrescribiendo el valor
-- importado. Ahora la derivación solo aplica cuando el registro entra SIN
-- estatus (id_estatus NULL); los valores reales del Excel (FIRMADO,
-- DEVUELTO PARA CORRECCIÓN, etc.) se conservan.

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
