-- 017: colores de las 14 leyendas base.
-- Cambia el color por nombre para no depender de los ids (las BDs
-- existentes conservan los ids de la siembra original).
UPDATE ruta_procesos_leyenda SET color = '#22C55E' WHERE nombre = 'ACTIVIDADES PREVIAS (UNIDAD USUARIA)';
UPDATE ruta_procesos_leyenda SET color = '#2563EB' WHERE nombre = 'INICIO (CONTRATACIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#C08552' WHERE nombre = 'VENTA DE PLIEGO DE CONDICIONES (CONTRATACIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#EAB308' WHERE nombre = 'INICIO (COMISIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#EF4444' WHERE nombre = 'APERTURA DE OFERTAS';
UPDATE ruta_procesos_leyenda SET color = '#F97316' WHERE nombre = 'ANÁLISIS TÉCNICO';
UPDATE ruta_procesos_leyenda SET color = '#7C3AED' WHERE nombre = 'ANÁLISIS ECONÓMICO';
UPDATE ruta_procesos_leyenda SET color = '#A855F7' WHERE nombre = 'RESULTADOS (COMISIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#111827' WHERE nombre = 'APROBACIÓN PRESIDENCIA';
UPDATE ruta_procesos_leyenda SET color = '#38BDF8' WHERE nombre = 'CONTROL DE DOCUMENTOS PRESIDENCIA';
UPDATE ruta_procesos_leyenda SET color = '#4ADE80' WHERE nombre = 'INSPECCIÓN TECNICA SIAHO';
UPDATE ruta_procesos_leyenda SET color = '#D946EF' WHERE nombre = 'RESULTADOS (CONTRATACIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#94A3B8' WHERE nombre = 'EN ESPERA DE DOCUMENTOS PARA FIRMA DEL CONTRATO (CONTRATACIÓN)';
UPDATE ruta_procesos_leyenda SET color = '#EC4899' WHERE nombre = 'EN ELABORACION DE CONTRATO';
