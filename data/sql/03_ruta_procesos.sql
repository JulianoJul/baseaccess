-- ============================================================
-- Ruta de Procesos v2 — Schema desligado de la BD principal
-- ============================================================

-- 1. Hoja (mes)
CREATE TABLE IF NOT EXISTS ruta_procesos_hoja (
    id     INTEGER PRIMARY KEY AUTOINCREMENT,
    nombre TEXT    NOT NULL
);

-- 2. Junta Directiva (pertenece a una hoja)
CREATE TABLE IF NOT EXISTS ruta_procesos_junta (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    id_hoja     INTEGER NOT NULL REFERENCES ruta_procesos_hoja(id) ON DELETE CASCADE,
    numero      TEXT    NOT NULL,
    consecutiva INTEGER NOT NULL,
    fecha       TEXT    NOT NULL,
    nombre      TEXT    NOT NULL DEFAULT 'JUNTA DIRECTIVA',
    UNIQUE(id_hoja, numero)
);

-- 3. Semanas del Gantt (dinámicas, por junta)
CREATE TABLE IF NOT EXISTS ruta_procesos_junta_semana (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    id_junta     INTEGER NOT NULL REFERENCES ruta_procesos_junta(id) ON DELETE CASCADE,
    numero       INTEGER NOT NULL,
    fecha_inicio TEXT    NOT NULL,
    fecha_fin    TEXT    NOT NULL,
    UNIQUE(id_junta, numero)
);

-- 4. Procesos de una junta (filas del Gantt)
CREATE TABLE IF NOT EXISTS ruta_procesos_junta_proceso (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    id_junta  INTEGER NOT NULL REFERENCES ruta_procesos_junta(id) ON DELETE CASCADE,
    numero    INTEGER NOT NULL,
    proceso   TEXT    NOT NULL,
    UNIQUE(id_junta, numero)
);

-- 5. Cronograma diario de cada proceso
CREATE TABLE IF NOT EXISTS ruta_procesos_cronograma (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    id_junta_proceso INTEGER NOT NULL REFERENCES ruta_procesos_junta_proceso(id) ON DELETE CASCADE,
    fecha            TEXT    NOT NULL,
    id_leyenda       INTEGER NOT NULL REFERENCES ruta_procesos_leyenda(id) ON DELETE RESTRICT,
    nota             TEXT    DEFAULT ''
);

-- 6. Leyendas (ámbito: junta | hoja | global)
CREATE TABLE IF NOT EXISTS ruta_procesos_leyenda (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    nombre    TEXT    NOT NULL,
    color     TEXT    NOT NULL DEFAULT '#FFFFFF',
    ambito    TEXT    NOT NULL DEFAULT 'junta',
    id_hoja   INTEGER REFERENCES ruta_procesos_hoja(id) ON DELETE CASCADE,
    bloqueado INTEGER DEFAULT 0
);

-- 7. Relación junta ↔ leyenda (con orden personalizable)
CREATE TABLE IF NOT EXISTS ruta_procesos_junta_leyenda (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    id_junta   INTEGER NOT NULL REFERENCES ruta_procesos_junta(id) ON DELETE CASCADE,
    id_leyenda INTEGER NOT NULL REFERENCES ruta_procesos_leyenda(id) ON DELETE CASCADE,
    orden      INTEGER NOT NULL DEFAULT 0,
    UNIQUE(id_junta, id_leyenda)
);

-- ============================================================
-- Historial undo/redo backend
-- ============================================================
CREATE TABLE IF NOT EXISTS ruta_procesos_historico (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    action TEXT NOT NULL,
    before_state TEXT NOT NULL,
    after_state TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ruta_procesos_historico_cursor (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    pos INTEGER NOT NULL DEFAULT 0
);

INSERT OR IGNORE INTO ruta_procesos_historico_cursor (id, pos) VALUES (1, 0);

-- ============================================================
-- Leyendas base globales (heredadas del schema anterior)
-- ============================================================
INSERT OR IGNORE INTO ruta_procesos_leyenda (id, nombre, color, ambito, id_hoja, bloqueado) VALUES
(1, 'ACTIVIDADES PREVIAS (UNIDAD USUARIA)', '#22C55E', 'global', NULL, 0),
(2, 'INICIO (CONTRATACIÓN)', '#2563EB', 'global', NULL, 0),
(3, 'VENTA DE PLIEGO DE CONDICIONES (CONTRATACIÓN)', '#C08552', 'global', NULL, 0),
(4, 'INICIO (COMISIÓN)', '#EAB308', 'global', NULL, 0),
(5, 'APERTURA DE OFERTAS', '#EF4444', 'global', NULL, 0),
(6, 'ANÁLISIS TÉCNICO', '#F97316', 'global', NULL, 0),
(7, 'ANÁLISIS ECONÓMICO', '#7C3AED', 'global', NULL, 0),
(8, 'RESULTADOS (COMISIÓN)', '#A855F7', 'global', NULL, 0),
(9, 'APROBACIÓN PRESIDENCIA', '#111827', 'global', NULL, 0),
(10, 'CONTROL DE DOCUMENTOS PRESIDENCIA', '#38BDF8', 'global', NULL, 0),
(11, 'INSPECCIÓN TECNICA SIAHO', '#4ADE80', 'global', NULL, 0),
(12, 'RESULTADOS (CONTRATACIÓN)', '#D946EF', 'global', NULL, 0),
(13, 'EN ESPERA DE DOCUMENTOS PARA FIRMA DEL CONTRATO (CONTRATACIÓN)', '#94A3B8', 'global', NULL, 0),
(14, 'EN ELABORACION DE CONTRATO', '#EC4899', 'global', NULL, 0);
