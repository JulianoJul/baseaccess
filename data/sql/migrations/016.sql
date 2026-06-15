-- 016: cat_estatus_detalle.visualizacion (agrupación para la UI: pendiente /
-- firmado) y eliminación del valor "SE ENTREGA CON LA MODIFICACIÓN".

-- 1. La columna visualizacion agrupa los estatus en dos estados visuales:
--    'pendiente' y 'firmado'. Queda vacía ('') para valores sin agrupar.
ALTER TABLE cat_estatus_detalle ADD COLUMN visualizacion TEXT NOT NULL DEFAULT '';

-- 2. Asignación de la visualización por nombre canónico.
UPDATE cat_estatus_detalle SET visualizacion = 'pendiente' WHERE nombre = 'PENDIENTE';
UPDATE cat_estatus_detalle SET visualizacion = 'firmado'   WHERE nombre = 'FIRMADO';
UPDATE cat_estatus_detalle SET visualizacion = 'pendiente' WHERE nombre = 'DEVUELTO PARA CORRECCIÓN';
UPDATE cat_estatus_detalle SET visualizacion = 'pendiente' WHERE nombre = 'DEVUELTO SIN FIRMA';
UPDATE cat_estatus_detalle SET visualizacion = 'pendiente' WHERE nombre = 'SE RECIBE PARA LA FIRMA';
UPDATE cat_estatus_detalle SET visualizacion = 'firmado'   WHERE nombre = 'SE ENTREGA CON LA FIRMA';

-- 3. Eliminación de "SE ENTREGA CON LA MODIFICACIÓN": primero se remapean los
--    registros de TODAS las tablas de módulo que lo referencian al valor
--    PENDIENTE, luego se quita la pertenencia a las hojas (cat_hojas) y por
--    último se borra el valor del catálogo.
UPDATE expedientes
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE req_materiales
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE memorandums
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE recobros
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE valuaciones
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE aprobacion_jd
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE certificacion_bdu
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE vacaciones
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

UPDATE reposos_medicos
   SET id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'PENDIENTE')
 WHERE id_estatus = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

DELETE FROM cat_hojas
 WHERE tabla = 'cat_estatus_detalle'
   AND id_valor = (SELECT id FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN');

DELETE FROM cat_estatus_detalle WHERE nombre = 'SE ENTREGA CON LA MODIFICACIÓN';
