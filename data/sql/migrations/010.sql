-- Limpieza de columnas enteras que pudieron guardarse con el formato
-- monetario anterior (separadores de miles "." y coma decimal ",", ej.
-- "2.026" o "15,00").
--
-- Los valores con coma decimal quedan como TEXTO (SQLite no los convierte) y
-- se procesan con la regla de separadores. Los valores con punto ("2.5",
-- "2.026") se convirtieron a REAL por la afinidad numérica y se truncan a
-- entero. Los enteros nativos no se tocan.

-- 1) Valores de texto con separadores: se descarta la parte decimal (coma) y
--    se quitan los puntos de miles.
UPDATE expedientes SET cantidad_frentes =
    CASE WHEN INSTR(cantidad_frentes, ',') > 0
         THEN CAST(REPLACE(SUBSTR(cantidad_frentes, 1, INSTR(cantidad_frentes, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(cantidad_frentes, '.', '') AS INTEGER) END
 WHERE typeof(cantidad_frentes) = 'text' AND cantidad_frentes GLOB '*[,.]*';

UPDATE aprobacion_jd SET cantidad_frentes =
    CASE WHEN INSTR(cantidad_frentes, ',') > 0
         THEN CAST(REPLACE(SUBSTR(cantidad_frentes, 1, INSTR(cantidad_frentes, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(cantidad_frentes, '.', '') AS INTEGER) END
 WHERE typeof(cantidad_frentes) = 'text' AND cantidad_frentes GLOB '*[,.]*';

UPDATE vacaciones SET anio =
    CASE WHEN INSTR(anio, ',') > 0
         THEN CAST(REPLACE(SUBSTR(anio, 1, INSTR(anio, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(anio, '.', '') AS INTEGER) END,
    cantidad_dias =
    CASE WHEN INSTR(cantidad_dias, ',') > 0
         THEN CAST(REPLACE(SUBSTR(cantidad_dias, 1, INSTR(cantidad_dias, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(cantidad_dias, '.', '') AS INTEGER) END
 WHERE typeof(anio) = 'text' AND anio GLOB '*[,.]*'
    OR typeof(cantidad_dias) = 'text' AND cantidad_dias GLOB '*[,.]*';

UPDATE reposos_medicos SET dias_periodo =
    CASE WHEN INSTR(dias_periodo, ',') > 0
         THEN CAST(REPLACE(SUBSTR(dias_periodo, 1, INSTR(dias_periodo, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(dias_periodo, '.', '') AS INTEGER) END
 WHERE typeof(dias_periodo) = 'text' AND dias_periodo GLOB '*[,.]*';

UPDATE hist_aprobacion_jd SET cantidad_frentes =
    CASE WHEN INSTR(cantidad_frentes, ',') > 0
         THEN CAST(REPLACE(SUBSTR(cantidad_frentes, 1, INSTR(cantidad_frentes, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(cantidad_frentes, '.', '') AS INTEGER) END
 WHERE typeof(cantidad_frentes) = 'text' AND cantidad_frentes GLOB '*[,.]*';

UPDATE hist_vacaciones SET anio =
    CASE WHEN INSTR(anio, ',') > 0
         THEN CAST(REPLACE(SUBSTR(anio, 1, INSTR(anio, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(anio, '.', '') AS INTEGER) END,
    cantidad_dias =
    CASE WHEN INSTR(cantidad_dias, ',') > 0
         THEN CAST(REPLACE(SUBSTR(cantidad_dias, 1, INSTR(cantidad_dias, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(cantidad_dias, '.', '') AS INTEGER) END
 WHERE typeof(anio) = 'text' AND anio GLOB '*[,.]*'
    OR typeof(cantidad_dias) = 'text' AND cantidad_dias GLOB '*[,.]*';

UPDATE hist_reposos_medicos SET dias_periodo =
    CASE WHEN INSTR(dias_periodo, ',') > 0
         THEN CAST(REPLACE(SUBSTR(dias_periodo, 1, INSTR(dias_periodo, ',') - 1), '.', '') AS INTEGER)
         ELSE CAST(REPLACE(dias_periodo, '.', '') AS INTEGER) END
 WHERE typeof(dias_periodo) = 'text' AND dias_periodo GLOB '*[,.]*';

-- 2) Valores REAL en columnas enteras (originados en puntos como "2.5" o
--    "2.026"): se truncan a entero.
UPDATE expedientes SET cantidad_frentes = CAST(cantidad_frentes AS INTEGER) WHERE typeof(cantidad_frentes) = 'real';
UPDATE aprobacion_jd SET cantidad_frentes = CAST(cantidad_frentes AS INTEGER) WHERE typeof(cantidad_frentes) = 'real';
UPDATE vacaciones SET anio = CAST(anio AS INTEGER) WHERE typeof(anio) = 'real';
UPDATE vacaciones SET cantidad_dias = CAST(cantidad_dias AS INTEGER) WHERE typeof(cantidad_dias) = 'real';
UPDATE reposos_medicos SET dias_periodo = CAST(dias_periodo AS INTEGER) WHERE typeof(dias_periodo) = 'real';
UPDATE hist_aprobacion_jd SET cantidad_frentes = CAST(cantidad_frentes AS INTEGER) WHERE typeof(cantidad_frentes) = 'real';
UPDATE hist_vacaciones SET anio = CAST(anio AS INTEGER) WHERE typeof(anio) = 'real';
UPDATE hist_vacaciones SET cantidad_dias = CAST(cantidad_dias AS INTEGER) WHERE typeof(cantidad_dias) = 'real';
UPDATE hist_reposos_medicos SET dias_periodo = CAST(dias_periodo AS INTEGER) WHERE typeof(dias_periodo) = 'real';
