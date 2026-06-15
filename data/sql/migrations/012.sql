-- Catálogo de estatus: solo los 7 valores canónicos (se eliminan los 3 extra)
DELETE FROM cat_estatus_detalle
 WHERE nombre IN ('SE DEVUELVE CON LA FIRMA', 'SE RECIBE CON LA FIRMA', 'SE ENTREGA PARA LA FIRMA');

-- Limpia la pertenencia de hoja de los estatus eliminados
DELETE FROM cat_hojas
 WHERE tabla = 'cat_estatus_detalle'
   AND id_valor NOT IN (SELECT id FROM cat_estatus_detalle);

-- Leyendas: renombra "RESULTADOS" a "RESULTADOS (COMISIÓN)" y añade las nuevas
UPDATE ruta_procesos_leyenda SET nombre = 'RESULTADOS (COMISIÓN)'
 WHERE id = 8 AND nombre = 'RESULTADOS';

INSERT OR IGNORE INTO ruta_procesos_leyenda (id, nombre, color, ambito, id_hoja, bloqueado) VALUES
(11, 'INSPECCIÓN TECNICA SIAHO', '#E84393', 'global', NULL, 0),
(12, 'RESULTADOS (CONTRATACIÓN)', '#0ABDE3', 'global', NULL, 0),
(13, 'EN ESPERA DE DOCUMENTOS PARA FIRMA DEL CONTRATO (CONTRATACIÓN)', '#D980FA', 'global', NULL, 0),
(14, 'EN ELABORACION DE CONTRATO', '#B8E994', 'global', NULL, 0);
