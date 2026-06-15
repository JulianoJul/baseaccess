-- Depuración del catálogo cat_documento: de 162 a 49 documentos canónicos.
--
-- Las tablas pivote *_documentos referencian cat_documento(id) con FK
-- NO ACTION, por lo que el orden es obligatorio:
--   1) Renombrar los 49 canónicos en su lugar (los demás ids se borrarán).
--   2) Guardar el nombre completo de los no canónicos en documentos_texto y
--      borrar sus filas pivote, para que el DELETE no quiebre por la FK.
--   3) DELETE de cat_documento de los 113 ids restantes.
--   4) Backfill de cat_hojas para los canónicos.
-- En BD recién creadas (cat_documento vacío, sin pivotes) todo es no-op.

-- 1) Renombra los canónicos en su lugar. El WHERE con nombre actual hace la
--    operación no-op si ya se aplicó la migración.

-- aprobacion_jd
UPDATE cat_documento SET nombre = 'PRESUPUESTO BASE'
 WHERE id = 156 AND nombre = 'PRESUPUESTO BASE';

-- certificacion_bdu
UPDATE cat_documento SET nombre = 'CERTIFICACIÓN BDU'
 WHERE id = 158 AND nombre = 'CERTIFICACIÓN BDU ENERO 2026';

-- expedientes
UPDATE cat_documento SET nombre = 'ACTA DE INICIO SOLICITUD'
 WHERE id = 1 AND nombre = 'ACTA DE INICIO SOLICITUD (A)';
UPDATE cat_documento SET nombre = 'ACTA DE MODIFICACIÓN DEL CONTRATO'
 WHERE id = 2 AND nombre = 'ACTA DE MODIFICACIÓN DEL CONTRATO (A)';
-- NOTA: el rename de id 3 (ACTA DE OTRAS CONSIDERACIONES) se hace después del
-- DELETE (sección 3) porque el no canónico id 36 (mismo módulo, a eliminar)
-- ya tiene ese nombre exacto y rompería UNIQUE(nombre, modulo).
UPDATE cat_documento SET nombre = 'ACTA DE OTORGAMIENTO'
 WHERE id = 4 AND nombre = 'ACTA DE OTORGAMIENTO';
UPDATE cat_documento SET nombre = 'NOTIFICACIÓN DE ADJUDICACIÓN'
 WHERE id = 5 AND nombre = 'NOTIFICACIÓN DE ADJUDICACIÓN';
UPDATE cat_documento SET nombre = 'ACTA DE RESULTADOS DE CALIFICACIÓN Y EVALUACIÓN'
 WHERE id = 6 AND nombre = 'ACTA DE RESULTADOS DE CALIFICACIÓN Y EVALUACIÓN (A)';
UPDATE cat_documento SET nombre = 'ACTO MOTIVADO'
 WHERE id = 7 AND nombre = 'ACTO MOTIVADO';
UPDATE cat_documento SET nombre = 'ANÁLISIS ECONÓMICO'
 WHERE id = 8 AND nombre = 'ANÁLISIS ECONÓMICO';
UPDATE cat_documento SET nombre = 'ACTUALIZACIÓN DE PRESUPUESTO BASE'
 WHERE id = 9 AND nombre = 'ACTUALIZACIÓN DE PRESUPUESTO BASE';
UPDATE cat_documento SET nombre = 'ADDENDUM'
 WHERE id = 10 AND nombre = 'ADDENDUM';
UPDATE cat_documento SET nombre = 'CONTRATO'
 WHERE id = 12 AND nombre = 'CONTRATO';
UPDATE cat_documento SET nombre = 'CONTRATO DE SERVICIOS'
 WHERE id = 13 AND nombre = 'CONTRATO DE SERVICIOS';
UPDATE cat_documento SET nombre = 'DECISIÓN DE GERENCIA'
 WHERE id = 14 AND nombre = 'DECISIÓN DE GERENCIA';
UPDATE cat_documento SET nombre = 'DECISIÓN DE GERENCIA INICIO'
 WHERE id = 15 AND nombre = 'DECISIÓN DE GERENCIA INICIO';
UPDATE cat_documento SET nombre = 'DECISIÓN DE GERENCIA MODIFICACIÓN'
 WHERE id = 16 AND nombre = 'DECISIÓN DE GERENCIA MODIFICACIÓN';
UPDATE cat_documento SET nombre = 'ESPECIFICACIONES TÉCNICAS'
 WHERE id = 18 AND nombre = 'ESPECIFICACIONES TÉCNICAS';
UPDATE cat_documento SET nombre = 'JUSTIFICACIÓN'
 WHERE id = 19 AND nombre = 'JUSTIFICACIÓN';
UPDATE cat_documento SET nombre = 'PRESUPUESTO BASE'
 WHERE id = 20 AND nombre = 'PRESUPUESTO BASE';
UPDATE cat_documento SET nombre = 'INFORME TÉCNICO DE PRECALIFICACIÓN'
 WHERE id = 21 AND nombre = 'INFORME TÉCNICO DE PRECALIFICACIÓN';
UPDATE cat_documento SET nombre = 'NOTIFICACIÓN'
 WHERE id = 38 AND nombre = 'NOTIFICACIÓN';
UPDATE cat_documento SET nombre = 'SOLPED'
 WHERE id = 39 AND nombre = 'SOLPED';
UPDATE cat_documento SET nombre = 'DESCRIPCIÓN DEL PROCESO'
 WHERE id = 40 AND nombre = 'DESCRIPCIÓN DEL PROCESO';
UPDATE cat_documento SET nombre = 'NOTIFICACIÓN DE OTORGAMIENTO DE ADJUDICACIÓN'
 WHERE id = 43 AND nombre = 'NOTIFICACIÓN DE OTORGAMIENTO DE ADJUDICACIÓN';
UPDATE cat_documento SET nombre = 'REGULARIZACIÓN DE ANÁLISIS ECONÓMICO'
 WHERE id = 44 AND nombre = 'REGULARIZACIÓN DE ANÁLISIS ECONÓMICO DE FECHA: 17/04/2026';

-- requisiciones
UPDATE cat_documento SET nombre = 'MATERIALES REQUERIDOS'
 WHERE id = 50 AND nombre = 'MATERIALES REQUERIDOS POZO DEMO-01';
UPDATE cat_documento SET nombre = 'SOLICITUD DE MATERIALES'
 WHERE id = 51 AND nombre = 'SOLICITUD DE MATERIALES DEMO-02';

-- memorandums
UPDATE cat_documento SET nombre = 'DECISIÓN DE GERENCIA'
 WHERE id = 69 AND nombre = 'DECISIÓN DE GERENCIA APROBACIÓN DE CAMBIO EN CANTIDAD Y MODIFICACIÓN DEL PLAZO DE EJECUCIÓN';
UPDATE cat_documento SET nombre = 'CERTIFICACIÓN'
 WHERE id = 70 AND nombre = 'CERTIFICACIÓN PERIODO 01/10/25 AL 31/12/25';
UPDATE cat_documento SET nombre = 'DOCUMENTO'
 WHERE id = 71 AND nombre = 'DOCUMENTO N° DOC-DEMO-2026-06';
UPDATE cat_documento SET nombre = 'ADDENDUM'
 WHERE id = 72 AND nombre = 'ADDENDUM N° 01';
UPDATE cat_documento SET nombre = 'MEMORÁNDUM'
 WHERE id = 73 AND nombre = 'MEMORÁNDUM REF.: MEM-DEMO-2026-092 DE FECHA: 05/02/2026';
UPDATE cat_documento SET nombre = 'CARACTERIZACIÓN DE USUARIO SICESMA'
 WHERE id = 74 AND nombre = 'CARACTERIZACIÓN DE USUARIO SICESMA USUARIO DEMO';
UPDATE cat_documento SET nombre = 'ACTA DE OTRAS CONSIDERACIONES'
 WHERE id = 94 AND nombre = 'ACTA DE OTRAS CONSIDERACIONES (A) PARALIZACIÓN DEL CONTRATO';
UPDATE cat_documento SET nombre = 'NOTAS TÉCNICAS DE POZOS'
 WHERE id = 95 AND nombre = 'NOTAS TÉCNICA DE POZOS DEMO-03';
UPDATE cat_documento SET nombre = 'BONO OPERACIONAL'
 WHERE id = 99 AND nombre = 'BONO OPERACIONAL DE FECHA 01/04/2026';
UPDATE cat_documento SET nombre = 'NOTA RESUMEN APROBATORIA POR PRESUPUESTO CONTÍNUO'
 WHERE id = 104 AND nombre = 'NOTA RESUMEN APROBATORIA POR PRESUPUESTO CONTÍNUO';
UPDATE cat_documento SET nombre = 'CONTRATO ALQUILER DE OFICINAS'
 WHERE id = 112 AND nombre = 'CONTRATO ALQUILER DE OFICINAS ( CORPORACIÓN ETA';
UPDATE cat_documento SET nombre = 'MODIFICACIÓN DE CONTRATO'
 WHERE id = 117 AND nombre = 'MODIFICACIÓN DE CONTRATO';
UPDATE cat_documento SET nombre = 'PRESUPUESTO BASE'
 WHERE id = 119 AND nombre = 'PRESUPUESTO BASE INICIO';

-- recobros
UPDATE cat_documento SET nombre = 'RECOBRO'
 WHERE id = 121 AND nombre = 'RECOBRO DE SERVICIOS Y APOYOS PRESTADOS A FILIALES';
UPDATE cat_documento SET nombre = 'REPORTE DE ACTIVIDADES'
 WHERE id = 134 AND nombre = 'REPORTE DE ACTIVIDADES N°: DEMO-01 y DEMO-02';
UPDATE cat_documento SET nombre = 'VALUACIÓN'
 WHERE id = 140 AND nombre = 'VALUACIÓN 4A PERIODO: 17/03/2026 AL 31/03/2026 SERVICIO DEMO';
UPDATE cat_documento SET nombre = 'PROFORMA DE SERVICIO DE TALADRO'
 WHERE id = 141 AND nombre = 'PROFORMA DE SERVICIO DE TALADRO EQUIPO: EQ-DEMO-01';
UPDATE cat_documento SET nombre = 'CUADRO RESUMEN'
 WHERE id = 144 AND nombre = 'CUADRO RESUMEN (BALANCE GENERAL)';
UPDATE cat_documento SET nombre = 'TESTIGOS DE OBRA'
 WHERE id = 145 AND nombre = 'TESTIGOS DE OBRA';
UPDATE cat_documento SET nombre = 'RESUMEN DE PARTIDAS'
 WHERE id = 146 AND nombre = 'RESUMEN DE PARTIDAS';

-- valuaciones
UPDATE cat_documento SET nombre = 'VALUACIÓN'
 WHERE id = 153 AND nombre = 'VALUACIÓN N° 8';

-- 2) Antes de borrar: mueve el nombre completo de cada documento no canónico a
--    documentos_texto del registro y borra sus filas pivote (evita que el
--    DELETE de cat_documento quiebre por la FK NO ACTION).

-- expedientes
UPDATE expedientes
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = ed.id_documento))
FROM expediente_documentos ed
WHERE ed.id_expediente = expedientes.id_expediente
  AND ed.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM expediente_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- req_materiales
UPDATE req_materiales
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = rd.id_documento))
FROM req_materiales_documentos rd
WHERE rd.id_requisicion = req_materiales.id_requisicion
  AND rd.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM req_materiales_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- memorandums
UPDATE memorandums
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = md.id_documento))
FROM memorandums_documentos md
WHERE md.id_memorandum = memorandums.id_memorandum
  AND md.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM memorandums_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- recobros
UPDATE recobros
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = rc.id_documento))
FROM recobros_documentos rc
WHERE rc.id_recobro = recobros.id_recobro
  AND rc.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM recobros_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- valuaciones
UPDATE valuaciones
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = vd.id_documento))
FROM valuaciones_documentos vd
WHERE vd.id_valuacion = valuaciones.id_valuacion
  AND vd.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM valuaciones_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- aprobacion_jd
UPDATE aprobacion_jd
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = ajd.id_documento))
FROM aprobacion_jd_documentos ajd
WHERE ajd.id_aprobacion_jd = aprobacion_jd.id_aprobacion_jd
  AND ajd.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM aprobacion_jd_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- certificacion_bdu
UPDATE certificacion_bdu
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = cbd.id_documento))
FROM certificacion_bdu_documentos cbd
WHERE cbd.id_certificacion_bdu = certificacion_bdu.id_certificacion_bdu
  AND cbd.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM certificacion_bdu_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- vacaciones
UPDATE vacaciones
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = vc.id_documento))
FROM vacaciones_documentos vc
WHERE vc.id_vacacion = vacaciones.id_vacacion
  AND vc.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM vacaciones_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- reposos_medicos
UPDATE reposos_medicos
SET documentos_texto = TRIM(COALESCE(documentos_texto, '') ||
    CASE WHEN TRIM(COALESCE(documentos_texto, '')) = '' THEN '' ELSE ' / ' END ||
    (SELECT d.nombre FROM cat_documento d WHERE d.id = rmd.id_documento))
FROM reposos_medicos_documentos rmd
WHERE rmd.id_reposo_medico = reposos_medicos.id_reposo_medico
  AND rmd.id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
DELETE FROM reposos_medicos_documentos WHERE id_documento NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- 3) Borra los 113 ids no canónicos restantes del catálogo
DELETE FROM cat_documento WHERE id NOT IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);

-- Rename diferido del id 3: tras el DELETE ya no colisiona con el id 36
UPDATE cat_documento SET nombre = 'ACTA DE OTRAS CONSIDERACIONES'
 WHERE id = 3 AND nombre = 'ACTA DE OTRAS CONSIDERACIONES (A)';

-- Limpia membresias de cat_hojas que apuntan a ids ya borrados
DELETE FROM cat_hojas WHERE tabla = 'cat_documento' AND id_valor NOT IN (SELECT id FROM cat_documento);

-- 4) Backfill de hojas para los canónicos (no-op si ya tienen pertenencia)
INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
SELECT 'cat_documento', d.id, h.id FROM cat_documento d CROSS JOIN bd_hojas h
 WHERE d.id IN (1,2,3,4,5,6,7,8,9,10,12,13,14,15,16,18,19,20,21,38,39,40,43,44,50,51,69,70,71,72,73,74,94,95,99,104,112,117,119,121,134,140,141,144,145,146,153,156,158);
