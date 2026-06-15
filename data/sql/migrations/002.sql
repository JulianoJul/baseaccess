-- Indices para las relaciones mas consultadas de Ruta de Procesos.
CREATE INDEX IF NOT EXISTS idx_ruta_junta_hoja_numero
    ON ruta_procesos_junta(id_hoja, numero);
CREATE INDEX IF NOT EXISTS idx_ruta_semana_junta_numero
    ON ruta_procesos_junta_semana(id_junta, numero);
CREATE INDEX IF NOT EXISTS idx_ruta_proceso_junta_numero
    ON ruta_procesos_junta_proceso(id_junta, numero);
CREATE INDEX IF NOT EXISTS idx_ruta_cronograma_proceso_fecha
    ON ruta_procesos_cronograma(id_junta_proceso, fecha);
CREATE INDEX IF NOT EXISTS idx_ruta_junta_leyenda_junta_orden
    ON ruta_procesos_junta_leyenda(id_junta, orden);
