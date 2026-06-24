package main

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed data/sql/*.sql
var sqlFS embed.FS

//go:embed data/sql/migrations/*.sql
var migrationFS embed.FS

const DefaultBackupMaxCopies = 2

var backupMaxCopies atomic.Int64

const maxRutaProcesosHistory = 100
const currentSchemaVersion = 20
const lastDBStateFileName = ".baseaccess-lastdb"
const recientesDBStateFileName = "bd-recientes.json"
const maxBDRecientes = 5

func init() { backupMaxCopies.Store(DefaultBackupMaxCopies) }

type ModuloConfig struct {
	Nombre         string
	Tabla          string
	Vista          string
	IDColumna      string
	HistorialTabla string
	Columnas       []string
	FechaColumna   string
	OrdenExcel     []string
}

var Modulos = map[string]ModuloConfig{
	"expedientes": {
		Nombre:         "Control Docs. Presidencia",
		Tabla:          "expedientes",
		Vista:          "vw_reporte_excel_contrataciones",
		IDColumna:      "id_expediente",
		HistorialTabla: "historial_movimientos",
		Columnas: []string{
			"solped", "id_gerencia", "id_superintendencia", "id_emisor",
			"fecha_presupuesto_base", "presupuesto_base_usd",
			"tipo_cambio", "presupuesto_base_bs", "id_plan", "descripcion_proceso",
			"id_modalidad", "id_art", "id_tipo_contrato", "nro_acta_apertura",
			"cantidad_frentes", "nro_resolucion_jd", "id_estatus",
			"fecha_recibido", "fecha_devuelto", "id_receptor", "nro_proceso",
			"id_resultado", "nro_contrato_sicac", "nro_contrato_sap", "id_empresa",
			"tiempo_ejecucion", "monto_adjudicado_bs", "monto_adjudicado_usd",
			"fecha_firma_contrato", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_expediente", "gerencia", "superintendencia", "emisor",
			"documentos", "solped", "fecha_presupuesto_base", "presupuesto_base_usd",
			"tipo_cambio", "presupuesto_base_bs", "plan_contrataciones", "descripcion_proceso",
			"modalidad_contratacion", "art", "tipo_contrato", "nro_acta_apertura",
			"cantidad_frentes", "nro_resolucion_jd", "estatus_detalle",
			"observaciones", "fecha_recibido", "fecha_devuelto", "receptor",
			"nro_proceso", "resultados_proceso", "nro_contrato_sicac", "nro_contrato_sap",
			"empresa_adjudicada", "tiempo_ejecucion", "monto_adjudicado_bs", "monto_adjudicado_usd",
			"fecha_firma_contrato", "notas",
		},
	},
	"requisiciones": {
		Nombre:         "Requisición de Materiales",
		Tabla:          "req_materiales",
		Vista:          "vw_reporte_req_materiales",
		IDColumna:      "id_requisicion",
		HistorialTabla: "hist_req_materiales",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"descripcion_materiales", "serial_equipo", "pase_sicesma", "id_estatus",
			"observaciones_entrega", "fecha_recibido", "fecha_devuelto", "id_receptor",
			"observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_requisicion", "gerencia", "superintendencia", "emisor",
			"documentos", "descripcion_materiales", "serial_equipo", "pase_sicesma",
			"estatus_detalle", "observaciones_entrega", "observaciones",
			"fecha_recibido", "fecha_devuelto", "receptor", "notas",
		},
	},
	"memorandums": {
		Nombre:         "Memorándums",
		Tabla:          "memorandums",
		Vista:          "vw_reporte_memorandums",
		IDColumna:      "id_memorandum",
		HistorialTabla: "hist_memorandums",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"asunto", "id_estatus", "fecha_recibido", "fecha_devuelto",
			"id_receptor", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_memorandum", "gerencia", "superintendencia", "emisor",
			"documentos", "asunto", "estatus_detalle", "observaciones",
			"fecha_recibido", "fecha_devuelto", "receptor", "notas",
		},
	},
	"recobros": {
		Nombre:         "Recobros",
		Tabla:          "recobros",
		Vista:          "vw_reporte_recobros",
		IDColumna:      "id_recobro",
		HistorialTabla: "hist_recobros",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"asunto", "fecha_inicio", "fecha_final", "fechas_adicionales", "servicios", "beneficios",
			"nota_debito_reverso", "costo_servicio_usd", "id_estatus",
			"fecha_recibido", "fecha_devuelto", "id_receptor", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_recobro", "gerencia", "superintendencia", "emisor",
			"documentos", "asunto", "fecha_inicio", "fecha_final",
			"servicios", "beneficios", "nota_debito_reverso", "costo_servicio_usd",
			"estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto",
			"receptor", "notas",
		},
	},
	"valuaciones": {
		Nombre:         "Valuaciones",
		Tabla:          "valuaciones",
		Vista:          "vw_reporte_valuaciones",
		IDColumna:      "id_valuacion",
		HistorialTabla: "hist_valuaciones",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"solped", "presupuesto_base_bs", "presupuesto_base_usd", "tipo_cambio", "descripcion_proceso",
			"id_estatus", "fecha_recibido", "fecha_devuelto", "id_receptor", "nro_proceso",
			"nro_contrato_sicac", "nro_contrato_sap", "id_empresa", "tiempo_ejecucion",
			"monto_adjudicado_bs", "monto_adjudicado_usd", "periodo_valuacion_desde",
			"periodo_valuacion_hasta", "monto_valuacion", "nro_proforma", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_valuacion", "gerencia", "superintendencia", "emisor",
			"documentos", "solped", "presupuesto_base_bs", "presupuesto_base_usd", "tipo_cambio",
			"descripcion_proceso", "estatus_detalle", "observaciones",
			"fecha_recibido", "fecha_devuelto", "receptor", "nro_proceso",
			"nro_contrato_sicac", "nro_contrato_sap", "empresa_adjudicada",
			"tiempo_ejecucion", "monto_adjudicado_bs", "monto_adjudicado_usd",
			"periodo_valuacion_desde", "periodo_valuacion_hasta",
			"monto_valuacion", "nro_proforma", "notas",
		},
	},
	"aprobacion_jd": {
		Nombre:         "Aprobación JD",
		Tabla:          "aprobacion_jd",
		Vista:          "vw_reporte_aprobacion_jd",
		IDColumna:      "id_aprobacion_jd",
		HistorialTabla: "hist_aprobacion_jd",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"solped", "fecha_presupuesto_base", "presupuesto_base_bs", "tipo_cambio",
			"presupuesto_base_usd", "id_plan", "descripcion_proceso", "cantidad_frentes",
			"id_estatus", "fecha_recibido", "fecha_devuelto", "id_receptor", "tiempo_ejecucion",
			"observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_aprobacion_jd", "gerencia", "superintendencia", "emisor",
			"documentos", "solped", "fecha_presupuesto_base", "presupuesto_base_bs",
			"tipo_cambio", "presupuesto_base_usd", "plan_contrataciones", "descripcion_proceso",
			"cantidad_frentes", "estatus_detalle", "observaciones",
			"fecha_recibido", "fecha_devuelto", "receptor",
			"tiempo_ejecucion", "notas",
		},
	},
	"certificacion_bdu": {
		Nombre:         "Certificación BDU",
		Tabla:          "certificacion_bdu",
		Vista:          "vw_reporte_certificacion_bdu",
		IDColumna:      "id_certificacion_bdu",
		HistorialTabla: "hist_certificacion_bdu",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"presupuesto_base_total_usd", "monto_adjudicado_total_usd", "monto_contrato",
			"monto_ejecutado", "monto_pagado", "id_estatus", "fecha_recibido",
			"fecha_devuelto", "id_receptor", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_certificacion_bdu", "gerencia", "superintendencia", "emisor",
			"documentos", "presupuesto_base_total_usd", "monto_adjudicado_total_usd",
			"monto_contrato", "monto_ejecutado", "monto_pagado",
			"estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto",
			"receptor", "notas",
		},
	},
	"vacaciones": {
		Nombre:         "Vacaciones",
		Tabla:          "vacaciones",
		Vista:          "vw_reporte_vacaciones",
		IDColumna:      "id_vacacion",
		HistorialTabla: "hist_vacaciones",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"anio", "cantidad_dias", "fecha_desde", "fecha_hasta", "id_estatus",
			"fecha_recibido", "fecha_devuelto", "id_receptor", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_vacacion", "gerencia", "superintendencia", "emisor",
			"documentos", "anio", "cantidad_dias", "fecha_desde", "fecha_hasta",
			"estatus_detalle", "observaciones", "fecha_recibido", "fecha_devuelto",
			"receptor", "notas",
		},
	},
	"reposos_medicos": {
		Nombre:         "Reposos Médicos",
		Tabla:          "reposos_medicos",
		Vista:          "vw_reporte_reposos_medicos",
		IDColumna:      "id_reposo_medico",
		HistorialTabla: "hist_reposos_medicos",
		Columnas: []string{
			"id_gerencia", "id_superintendencia", "id_emisor",
			"dias_periodo", "fecha_desde", "fecha_hasta", "id_estatus",
			"fecha_recibido", "observaciones", "notas", "documentos_texto",
		},
		FechaColumna: "fecha_creacion",
		OrdenExcel: []string{
			"id_reposo_medico", "gerencia", "superintendencia", "emisor",
			"documentos", "dias_periodo", "fecha_desde", "fecha_hasta",
			"estatus_detalle", "observaciones", "fecha_recibido", "notas",
		},
	},
}

var documentosPorModulo = map[string]struct {
	tabla string
	fk    string
}{
	"expedientes":       {"expediente_documentos", "id_expediente"},
	"requisiciones":     {"req_materiales_documentos", "id_requisicion"},
	"memorandums":       {"memorandums_documentos", "id_memorandum"},
	"recobros":          {"recobros_documentos", "id_recobro"},
	"valuaciones":       {"valuaciones_documentos", "id_valuacion"},
	"aprobacion_jd":     {"aprobacion_jd_documentos", "id_aprobacion_jd"},
	"certificacion_bdu": {"certificacion_bdu_documentos", "id_certificacion_bdu"},
	"vacaciones":        {"vacaciones_documentos", "id_vacacion"},
	"reposos_medicos":   {"reposos_medicos_documentos", "id_reposo_medico"},
}

var modulosRegistro = []string{
	"expedientes", "requisiciones", "memorandums", "recobros", "valuaciones",
	"aprobacion_jd", "certificacion_bdu", "vacaciones", "reposos_medicos",
}

func (cfg ModuloConfig) buildQueryHistorial() string {
	var selectCols []string
	selectCols = append(selectCols, "h.id_movimiento")
	selectCols = append(selectCols, "COALESCE(h.documentos, '-') AS documentos")
	var joins []string
	joinMap := make(map[string]bool)

	addJoin := func(join string) {
		if !joinMap[join] {
			joinMap[join] = true
			joins = append(joins, join)
		}
	}

	for _, col := range cfg.Columnas {
		switch col {
		case "id_gerencia":
			selectCols = append(selectCols, "COALESCE(g.nombre, '-') AS gerencia")
			addJoin("LEFT JOIN cat_gerencia g ON h.id_gerencia = g.id")
		case "id_superintendencia":
			selectCols = append(selectCols, "COALESCE(s.nombre, '-') AS superintendencia")
			addJoin("LEFT JOIN cat_superintendencia s ON h.id_superintendencia = s.id")
		case "id_emisor":
			selectCols = append(selectCols, "COALESCE(em.nombre, '-') AS emisor")
			addJoin("LEFT JOIN cat_responsables em ON h.id_emisor = em.id")
		case "id_receptor":
			selectCols = append(selectCols, "COALESCE(rec.nombre, '-') AS receptor")
			addJoin("LEFT JOIN cat_responsables rec ON h.id_receptor = rec.id")
		case "id_estatus":
			selectCols = append(selectCols, "COALESCE(ed.nombre, '-') AS estatus")
			addJoin("LEFT JOIN cat_estatus_detalle ed ON h.id_estatus = ed.id")
		case "id_plan":
			selectCols = append(selectCols, "COALESCE(p.nombre, '-') AS plan_contrataciones")
			addJoin("LEFT JOIN cat_plan_contratacion p ON h.id_plan = p.id")
		case "id_resultado":
			selectCols = append(selectCols, "COALESCE(rp.nombre, '-') AS resultado")
			addJoin("LEFT JOIN cat_resultado_proceso rp ON h.id_resultado = rp.id")
		case "id_empresa":
			selectCols = append(selectCols, "COALESCE(emp.nombre, '-') AS empresa")
			addJoin("LEFT JOIN cat_empresas emp ON h.id_empresa = emp.id")
		case "id_tipo_contrato":
			selectCols = append(selectCols, "COALESCE(tc.nombre, '-') AS tipo_contrato")
			addJoin("LEFT JOIN cat_tipo_contrato tc ON h.id_tipo_contrato = tc.id")
		case "id_modalidad":
			selectCols = append(selectCols, "COALESCE(mo.nombre, '-') AS modalidad")
			addJoin("LEFT JOIN cat_modalidad mo ON h.id_modalidad = mo.id")
		case "id_art":
			selectCols = append(selectCols, "COALESCE(a.nombre, '-') AS art")
			addJoin("LEFT JOIN cat_art a ON h.id_art = a.id")
		case "documentos_texto":
			// La entrada libre de documentos no se replica en las tablas de historial.
			continue
		default:
			selectCols = append(selectCols, fmt.Sprintf("h.%s", col))
		}
	}

	query := fmt.Sprintf("SELECT %s FROM %s h %s WHERE h.%s = ? ORDER BY h.id_movimiento ASC",
		strings.Join(selectCols, ", "),
		cfg.HistorialTabla,
		strings.Join(joins, " "),
		cfg.IDColumna,
	)
	return query
}

const (
	queryObtenerRutaProcesos = `SELECT e.id_expediente, e.solped, e.descripcion_proceso, e.emisor, e.receptor, e.documentos, e.estatus_detalle, e.fecha_recibido, e.fecha_devuelto, e.nro_proceso FROM vw_reporte_excel_contrataciones e ORDER BY e.estatus_detalle, e.id_expediente DESC`
	queryVacuum              = `VACUUM`
	fechaLayout              = "2006-01-02" // usado en queryRows y buildGanttColumns
	// estatusFirmado es la visualizacion de cat_estatus_detalle que agrupa los
	// estatus considerados "firmados" (FIRMADO y SE ENTREGA CON LA FIRMA).
	estatusFirmado       = "firmado"
	dsnParams            = "?_journal_mode=WAL&_foreign_keys=on&_busy_timeout=5000"
	ordenEstatusEspecial = "estatus"
)

var columnaEstatusPorVista = map[string]string{
	"vw_reporte_excel_contrataciones": "estatus_detalle",
	"vw_reporte_req_materiales":       "estatus_detalle",
	"vw_reporte_memorandums":          "estatus_detalle",
	"vw_reporte_recobros":             "estatus_detalle",
	"vw_reporte_valuaciones":          "estatus_detalle",
	"vw_reporte_aprobacion_jd":        "estatus_detalle",
	"vw_reporte_certificacion_bdu":    "estatus_detalle",
	"vw_reporte_vacaciones":           "estatus_detalle",
	"vw_reporte_reposos_medicos":      "estatus_detalle",
}

var pendientesColumnasPorModulo = map[string]struct {
	Solped  string
	Proceso string
}{
	"expedientes":       {"solped", "nro_proceso"},
	"requisiciones":     {"descripcion_materiales", ""},
	"memorandums":       {"asunto", ""},
	"recobros":          {"asunto", ""},
	"valuaciones":       {"solped", "nro_proceso"},
	"aprobacion_jd":     {"solped", ""},
	"certificacion_bdu": {"", ""},
	"vacaciones":        {"", ""},
	"reposos_medicos":   {"", ""},
}

var catalogosValidos = map[string]string{
	"gerencia":          "cat_gerencia",
	"superintendencia":  "cat_superintendencia",
	"documento":         "cat_documento",
	"plan_contratacion": "cat_plan_contratacion",
	"modalidad":         "cat_modalidad",
	"art":               "cat_art",
	"tipo_contrato":     "cat_tipo_contrato",
	"estatus_detalle":   "cat_estatus_detalle",
	"resultado_proceso": "cat_resultado_proceso",
	"empresas":          "cat_empresas",
	"responsables":      "cat_responsables",
}

// etiquetasCatalogos ofrece el nombre legible de cada catálogo para los
// mensajes de error dirigidos al usuario.
var etiquetasCatalogos = map[string]string{
	"cat_gerencia":          "gerencias",
	"cat_superintendencia":  "superintendencias",
	"cat_documento":         "documentos",
	"cat_plan_contratacion": "planes de contratación",
	"cat_modalidad":         "modalidades",
	"cat_art":               "artículos",
	"cat_tipo_contrato":     "tipos de contrato",
	"cat_estatus_detalle":   "estatus",
	"cat_resultado_proceso": "resultados de proceso",
	"cat_empresas":          "empresas",
	"cat_responsables":      "responsables",
}

var columnasExtraValidas = map[string]bool{
	"id_gerencia": true,
	"modulo":      true,
}

var columnasOrdenValidas = map[string]bool{
	"fecha_creacion":      true,
	"fecha_actualizacion": true,
	"estatus":             true,
}

type App struct {
	ctx        context.Context
	db         *sql.DB
	dbPath     string
	lastBackup time.Time
	catalogs   map[string][]CatalogoItem
	mu         sync.RWMutex
}

type Row map[string]interface{}

type appUndoState struct {
	Modulo             string  `json:"modulo"`
	ID                 int64   `json:"id"`
	Registro           Row     `json:"registro,omitempty"`
	Documentos         []int64 `json:"documentos,omitempty"`
	FrentesAdicionales []Row   `json:"frentes_adicionales"`
	Historial          []Row   `json:"historial"`
}

const expedienteFrentesJSONField = "frentes_adicionales_json"

type expedienteFrenteAdicionalInput struct {
	Orden              int      `json:"orden"`
	IDEmpresa          *int64   `json:"id_empresa"`
	MontoAdjudicadoBs  *float64 `json:"monto_adjudicado_bs"`
	MontoAdjudicadoUSD *float64 `json:"monto_adjudicado_usd"`
}

func expedienteFrentesJSONValue(value interface{}) (string, error) {
	switch raw := value.(type) {
	case string:
		return raw, nil
	case []byte:
		return string(raw), nil
	case json.RawMessage:
		return string(raw), nil
	default:
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", err
		}
		return string(encoded), nil
	}
}

func parseExpedienteFrentesJSON(raw string) ([]expedienteFrenteAdicionalInput, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || !strings.HasPrefix(raw, "[") {
		return nil, fmt.Errorf("frentes_adicionales_json debe ser un array JSON")
	}
	var frentes []expedienteFrenteAdicionalInput
	if err := json.Unmarshal([]byte(raw), &frentes); err != nil {
		return nil, fmt.Errorf("frentes_adicionales_json inválido: %w", err)
	}
	if frentes == nil {
		return nil, fmt.Errorf("frentes_adicionales_json debe ser un array JSON")
	}
	seen := make(map[int]bool, len(frentes))
	for i, frente := range frentes {
		if frente.Orden < 2 {
			return nil, fmt.Errorf("el frente %d debe tener orden mayor o igual a 2", i+1)
		}
		if seen[frente.Orden] {
			return nil, fmt.Errorf("orden de frente duplicado: %d", frente.Orden)
		}
		seen[frente.Orden] = true
		if frente.IDEmpresa != nil && *frente.IDEmpresa <= 0 {
			return nil, fmt.Errorf("id_empresa inválido en el frente %d", frente.Orden)
		}
		for nombre, monto := range map[string]*float64{
			"monto_adjudicado_bs":  frente.MontoAdjudicadoBs,
			"monto_adjudicado_usd": frente.MontoAdjudicadoUSD,
		} {
			if monto != nil && (*monto < 0 || math.IsNaN(*monto) || math.IsInf(*monto, 0)) {
				return nil, fmt.Errorf("%s no puede ser negativo ni no numérico en el frente %d", nombre, frente.Orden)
			}
		}
	}
	return frentes, nil
}

type recobroFechaAdicional struct {
	FechaInicio string `json:"fecha_inicio"`
	FechaFinal  string `json:"fecha_final"`
}

// Máximo de períodos adicionales: el período base cuenta como período 1, por
// lo que se permiten 9 adicionales (10 períodos totales).
const maxRecobroFechasAdicionales = 9

// validacionError distingue errores de validación de datos del formulario
// (respuesta HTTP 400) de errores internos (HTTP 500). Se usa tanto para los
// recobros como para los catálogos.
type validacionError struct {
	msg string
}

func (e *validacionError) Error() string { return e.msg }

// recobroValidacionError es el nombre histórico del tipo de validación
// compartido; se conserva como alias para no romper los usos existentes.
type recobroValidacionError = validacionError

// validarParejaFechas valida una pareja opcional de fechas ISO YYYY-MM-DD:
// ambas vacías se aceptan; cada fecha presente exige formato y año >= 1900;
// con ambas presentes, inicio no puede ser posterior a final.
func validarParejaFechas(nombreCampo, inicio, final string) error {
	inicio = strings.TrimSpace(inicio)
	final = strings.TrimSpace(final)
	validarFecha := func(nombre, valor string) error {
		if valor == "" {
			return nil
		}
		fecha, err := time.Parse("2006-01-02", valor)
		if err != nil {
			return &recobroValidacionError{msg: fmt.Sprintf("fecha %s del %s debe tener formato YYYY-MM-DD", nombre, nombreCampo)}
		}
		if fecha.Year() < 1900 {
			return &recobroValidacionError{msg: fmt.Sprintf("fecha %s del %s tiene año inválido", nombre, nombreCampo)}
		}
		return nil
	}
	if err := validarFecha("inicio", inicio); err != nil {
		return err
	}
	if err := validarFecha("final", final); err != nil {
		return err
	}
	if inicio == "" || final == "" {
		return nil
	}
	fInicio, _ := time.Parse("2006-01-02", inicio)
	fFinal, _ := time.Parse("2006-01-02", final)
	if fInicio.After(fFinal) {
		return &recobroValidacionError{msg: fmt.Sprintf("fecha inicio del %s no puede ser mayor que fecha final", nombreCampo)}
	}
	return nil
}

// parseRecobroFechasJSON valida el JSON de periodos adicionales de recobros:
// un array de pares {fecha_inicio, fecha_final} con fechas YYYY-MM-DD (o
// vacías). La primera fecha es una bandera interna de "fecha_inicio": se
// tolera un string; solo se rechazan estructuras malformadas.
func parseRecobroFechasJSON(raw string) ([]recobroFechaAdicional, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if !strings.HasPrefix(raw, "[") {
		return nil, &recobroValidacionError{msg: "fechas_adicionales debe ser un array JSON"}
	}
	var fechas []recobroFechaAdicional
	if err := json.Unmarshal([]byte(raw), &fechas); err != nil {
		return nil, &recobroValidacionError{msg: "fechas_adicionales inválido: " + err.Error()}
	}
	if fechas == nil {
		return nil, &recobroValidacionError{msg: "fechas_adicionales debe ser un array JSON"}
	}
	if len(fechas) > maxRecobroFechasAdicionales {
		return nil, &recobroValidacionError{msg: fmt.Sprintf("fechas_adicionales supera el máximo de %d periodos", maxRecobroFechasAdicionales)}
	}
	for i, periodo := range fechas {
		for nombre, valor := range map[string]string{
			"fecha_inicio": periodo.FechaInicio,
			"fecha_final":  periodo.FechaFinal,
		} {
			if valor == "" {
				continue
			}
			fecha, err := time.Parse("2006-01-02", valor)
			if err != nil {
				return nil, &recobroValidacionError{msg: fmt.Sprintf("fecha %s del periodo adicional %d debe tener formato YYYY-MM-DD", nombre, i+1)}
			}
			if fecha.Year() < 1900 {
				return nil, &recobroValidacionError{msg: fmt.Sprintf("fecha %s del periodo adicional %d tiene año inválido", nombre, i+1)}
			}
		}
		if err := validarParejaFechas(fmt.Sprintf("período adicional %d", i+1), periodo.FechaInicio, periodo.FechaFinal); err != nil {
			return nil, err
		}
	}
	return fechas, nil
}

type catalogUndoState struct {
	Table string `json:"table"`
	ID    int64  `json:"id"`
	Row   Row    `json:"row,omitempty"`
}

func undoInt(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case []byte:
		n, _ := strconv.Atoi(string(v))
		return n
	case string:
		n, _ := strconv.Atoi(v)
		return n
	default:
		return 0
	}
}

func undoText(value interface{}) string {
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case nil:
		return ""
	default:
		return fmt.Sprint(v)
	}
}

func localizedNumber(value interface{}) (float64, error) {
	raw := strings.TrimSpace(fmt.Sprint(value))
	raw = strings.ReplaceAll(raw, " ", "")
	comma, dot := strings.LastIndex(raw, ","), strings.LastIndex(raw, ".")
	if comma > dot {
		raw = strings.ReplaceAll(raw, ".", "")
		raw = strings.Replace(raw, ",", ".", 1)
	} else if dot > comma && comma >= 0 {
		raw = strings.ReplaceAll(raw, ",", "")
	} else if comma >= 0 {
		raw = strings.Replace(raw, ",", ".", 1)
	}
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, fmt.Errorf("%q no es un número", raw)
	}
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return 0, fmt.Errorf("%q no es un número", raw)
	}
	return n, nil
}

// canonicalizeRecobro normaliza los montos recibidos (NOTA, N/D REVERSO,
// COSTO SERVICIO) a números localizados. El costo de servicio es un dato
// manual: se guarda tal cual viene del formulario (NULL permite "no aplica").
func canonicalizeRecobro(row Row) error {
	if raw, ok := row["servicios"]; ok && raw != nil && fmt.Sprint(raw) != "" {
		n, err := localizedNumber(raw)
		if err != nil {
			return &recobroValidacionError{msg: fmt.Sprintf("el monto de servicios es inválido: %v", err)}
		}
		row["servicios"] = n
	}
	if raw, ok := row["beneficios"]; ok && raw != nil && fmt.Sprint(raw) != "" {
		n, err := localizedNumber(raw)
		if err != nil {
			return &recobroValidacionError{msg: fmt.Sprintf("el monto de beneficios es inválido: %v", err)}
		}
		row["beneficios"] = n
	}
	if raw, ok := row["nota_debito_reverso"]; ok && raw != nil && fmt.Sprint(raw) != "" {
		n, err := localizedNumber(raw)
		if err != nil {
			return &recobroValidacionError{msg: fmt.Sprintf("el monto de nota_debito_reverso es inválido: %v", err)}
		}
		row["nota_debito_reverso"] = n
	}
	if raw, ok := row["costo_servicio_usd"]; ok && raw != nil && fmt.Sprint(raw) != "" {
		n, err := localizedNumber(raw)
		if err != nil {
			return &recobroValidacionError{msg: fmt.Sprintf("el monto de costo_servicio_usd es inválido: %v", err)}
		}
		row["costo_servicio_usd"] = n
	}
	return nil
}

func historyDescription(action string) string {
	labels := map[string]string{
		"record-create": "Crear registro", "record-update": "Editar registro", "record-delete": "Eliminar registro",
		"catalog-create": "Crear valor de catálogo", "catalog-update": "Editar valor de catálogo", "catalog-delete": "Eliminar valor de catálogo",
		"hoja-crear": "Crear hoja", "hoja-eliminar": "Eliminar hoja",
		"junta-crear": "Crear junta", "junta-update": "Editar junta", "junta-fecha": "Actualizar fecha de junta", "junta-eliminar": "Eliminar junta",
		"semana-crear": "Crear semana", "semana-eliminar": "Eliminar semana",
		"proceso-crear": "Crear proceso", "proceso-eliminar": "Eliminar proceso", "proceso-reordenar": "Reordenar proceso",
		"leyenda-crear": "Crear leyenda", "leyenda-update": "Editar leyenda", "leyenda-eliminar": "Eliminar leyenda",
		"leyenda-reordenar": "Reordenar leyenda", "leyenda-bloquear": "Cambiar bloqueo de leyenda",
		"crono-crear": "Crear entrada de cronograma", "crono-crear-multi": "Crear entradas de cronograma", "crono-eliminar": "Eliminar entrada de cronograma",
	}
	if label := labels[action]; label != "" {
		return label
	}
	return action
}

type rowQueryer interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

func queryRowsWith(queryer rowQueryer, query string, args ...interface{}) ([]Row, error) {
	rows, err := queryer.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	results := make([]Row, 0)
	for rows.Next() {
		values := make([]interface{}, len(cols))
		pointers := make([]interface{}, len(cols))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			return nil, err
		}
		row := make(Row, len(cols))
		for i, col := range cols {
			if value, ok := values[i].([]byte); ok {
				row[col] = string(value)
			} else {
				row[col] = values[i]
			}
		}
		results = append(results, row)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func captureExpedienteFrentesTx(tx *sql.Tx, id int64) ([]Row, error) {
	existe, err := tablaExiste(tx, "expediente_frentes_adicionales")
	if err != nil {
		return nil, err
	}
	if !existe {
		return nil, nil
	}
	return queryRowsWith(tx, `SELECT orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd
		FROM expediente_frentes_adicionales WHERE id_expediente = ? ORDER BY orden`, id)
}

func expedienteFrentesFromRows(rows []Row) ([]expedienteFrenteAdicionalInput, error) {
	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, fmt.Errorf("serializando frentes adicionales: %w", err)
	}
	return parseExpedienteFrentesJSON(string(encoded))
}

func replaceExpedienteFrentesTx(tx *sql.Tx, id int64, frentes []expedienteFrenteAdicionalInput) error {
	existe, err := tablaExiste(tx, "expediente_frentes_adicionales")
	if err != nil {
		return err
	}
	if !existe {
		return fmt.Errorf("la base de datos no tiene la migración 018 de frentes adicionales")
	}
	for _, frente := range frentes {
		if frente.IDEmpresa != nil {
			var count int
			if err := tx.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, *frente.IDEmpresa).Scan(&count); err != nil {
				return fmt.Errorf("validando empresa del frente %d: %w", frente.Orden, err)
			}
			if count != 1 {
				return fmt.Errorf("la empresa %d del frente %d no existe", *frente.IDEmpresa, frente.Orden)
			}
		}
	}
	if _, err := tx.Exec(`DELETE FROM expediente_frentes_adicionales WHERE id_expediente = ?`, id); err != nil {
		return err
	}
	for _, frente := range frentes {
		if _, err := tx.Exec(`INSERT INTO expediente_frentes_adicionales
			(id_expediente, orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd)
			VALUES (?, ?, ?, ?, ?)`, id, frente.Orden, frente.IDEmpresa,
			frente.MontoAdjudicadoBs, frente.MontoAdjudicadoUSD); err != nil {
			return fmt.Errorf("guardando frente %d: %w", frente.Orden, err)
		}
	}
	return nil
}

func deleteExpedienteFrentesTx(tx *sql.Tx, id int64) error {
	existe, err := tablaExiste(tx, "expediente_frentes_adicionales")
	if err != nil || !existe {
		return err
	}
	_, err = tx.Exec(`DELETE FROM expediente_frentes_adicionales WHERE id_expediente = ?`, id)
	return err
}

func updateLatestSnapshotFrentes(tx *sql.Tx, cfg ModuloConfig, id int64) error {
	if cfg.Tabla != "expedientes" {
		return nil
	}
	hasHistoryColumn, err := columnaExiste(tx, cfg.HistorialTabla, "frentes_adicionales")
	if err != nil || !hasHistoryColumn {
		return err
	}
	frentes, err := captureExpedienteFrentesTx(tx, id)
	if err != nil || frentes == nil {
		return err
	}
	payload, err := json.Marshal(frentes)
	if err != nil {
		return fmt.Errorf("serializando snapshot de frentes: %w", err)
	}
	_, err = tx.Exec(`UPDATE `+cfg.HistorialTabla+` SET frentes_adicionales = ?
		WHERE id_movimiento = (SELECT MAX(id_movimiento) FROM `+cfg.HistorialTabla+`
			WHERE `+cfg.IDColumna+` = ?)`, string(payload), id)
	return err
}

func captureAppUndoStateTx(tx *sql.Tx, modulo string, id int64) (*appUndoState, error) {
	cfg, ok := Modulos[modulo]
	if !ok {
		return nil, fmt.Errorf("modulo no soportado: %s", modulo)
	}
	rows, err := queryRowsWith(tx, `SELECT * FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	state := &appUndoState{Modulo: modulo, ID: id, Registro: rows[0], Historial: make([]Row, 0)}
	if rel, ok := documentosPorModulo[modulo]; ok {
		docRows, err := queryRowsWith(tx, `SELECT id_documento FROM `+rel.tabla+` WHERE `+rel.fk+` = ? ORDER BY id_documento`, id)
		if err != nil {
			return nil, err
		}
		for _, row := range docRows {
			if value, ok := row["id_documento"]; ok {
				state.Documentos = append(state.Documentos, int64(undoInt(value)))
			}
		}
	}
	if cfg.HistorialTabla != "" {
		state.Historial, err = queryRowsWith(tx, `SELECT * FROM `+cfg.HistorialTabla+` WHERE `+cfg.IDColumna+` = ? ORDER BY id_movimiento`, id)
		if err != nil {
			return nil, err
		}
	}
	if modulo == "expedientes" {
		state.FrentesAdicionales, err = captureExpedienteFrentesTx(tx, id)
		if err != nil {
			return nil, err
		}
	}
	return state, nil
}

func recordAppUndoTx(tx *sql.Tx, scope, action, entityType string, entityID int64, before, after *appUndoState) error {
	if before == nil {
		before = &appUndoState{Modulo: after.Modulo, ID: entityID, Historial: make([]Row, 0)}
	}
	if after == nil {
		after = &appUndoState{Modulo: before.Modulo, ID: entityID, Historial: make([]Row, 0)}
	}
	b, err := json.Marshal(before)
	if err != nil {
		return fmt.Errorf("serializando estado anterior de Undo: %w", err)
	}
	af, err := json.Marshal(after)
	if err != nil {
		return fmt.Errorf("serializando estado posterior de Undo: %w", err)
	}
	return recordUndoEntryTx(tx, scope, action, entityType, entityID, string(b), string(af))
}

func recordUndoEntryTx(tx *sql.Tx, scope, action, entityType string, entityID int64, beforeJSON, afterJSON string) error {
	if _, err := tx.Exec(`INSERT OR IGNORE INTO app_undo_cursors(scope, entry_id) VALUES (?, 0)`, scope); err != nil {
		return err
	}
	var cursor int64
	if err := tx.QueryRow(`SELECT entry_id FROM app_undo_cursors WHERE scope = ?`, scope).Scan(&cursor); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM app_undo_entries WHERE scope = ? AND id > ?`, scope, cursor); err != nil {
		return err
	}
	result, err := tx.Exec(`INSERT INTO app_undo_entries(scope, action, entity_type, entity_id, description, before_state, after_state) VALUES (?, ?, ?, ?, ?, ?, ?)`, scope, action, entityType, strconv.FormatInt(entityID, 10), historyDescription(action), beforeJSON, afterJSON)
	if err != nil {
		return err
	}
	entryID, err := result.LastInsertId()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE app_undo_cursors SET entry_id = ? WHERE scope = ?`, entryID, scope); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM app_undo_entries
		WHERE id NOT IN (SELECT id FROM app_undo_entries ORDER BY id DESC LIMIT ?)`, maxRutaProcesosHistory); err != nil {
		return err
	}
	_, err = tx.Exec(`UPDATE app_undo_cursors AS cursor
		SET entry_id = COALESCE((SELECT MAX(entry.id) FROM app_undo_entries AS entry
			WHERE entry.scope = cursor.scope AND entry.id <= cursor.entry_id), 0)`)
	return err
}

func restoreCatalogUndoState(tx *sql.Tx, state catalogUndoState) error {
	valid := false
	for _, table := range catalogosValidos {
		if state.Table == table {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("tabla de catálogo no válida: %s", state.Table)
	}
	if state.Row == nil {
		// Deshacer una creación: la pertenencia a hojas también se elimina.
		if existe, err := tablaExiste(tx, "cat_hojas"); err == nil && existe {
			if _, err := tx.Exec(`DELETE FROM cat_hojas WHERE tabla = ? AND id_valor = ?`, state.Table, state.ID); err != nil {
				return fmt.Errorf("quitando la pertenencia del catálogo: %w", err)
			}
		}
		if _, err := tx.Exec(`DELETE FROM `+state.Table+` WHERE id = ?`, state.ID); err != nil {
			return fmt.Errorf("el catálogo está siendo utilizado y no puede deshacerse: %w", err)
		}
		return nil
	}
	cols, args, placeholders := make([]string, 0, len(state.Row)), make([]interface{}, 0, len(state.Row)), make([]string, 0, len(state.Row))
	sets, updateArgs := make([]string, 0, len(state.Row)), make([]interface{}, 0, len(state.Row))
	for col, value := range state.Row {
		cols, args, placeholders = append(cols, col), append(args, value), append(placeholders, "?")
		if col != "id" {
			sets, updateArgs = append(sets, col+" = ?"), append(updateArgs, value)
		}
	}
	updateArgs = append(updateArgs, state.ID)
	result, err := tx.Exec(`UPDATE `+state.Table+` SET `+strings.Join(sets, ",")+` WHERE id = ?`, updateArgs...)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil || affected > 0 {
		return err
	}
	_, err = tx.Exec(`INSERT INTO `+state.Table+` (`+strings.Join(cols, ",")+`) VALUES (`+strings.Join(placeholders, ",")+`)`, args...)
	if err != nil {
		return err
	}
	// Reañadir la pertenencia a la hoja activa tras restaurar el valor.
	existe, err := tablaExiste(tx, "cat_hojas")
	if err != nil {
		return err
	}
	if existe {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
			VALUES (?, ?, (SELECT id FROM bd_hojas WHERE activo = 1))`, state.Table, state.ID); err != nil {
			return err
		}
	}
	return nil
}

func (a *App) restoreAppUndoState(tx *sql.Tx, state *appUndoState) error {
	if state == nil {
		return fmt.Errorf("estado de Undo inválido")
	}
	cfg, ok := Modulos[state.Modulo]
	if !ok {
		return fmt.Errorf("modulo no soportado: %s", state.Modulo)
	}
	if state.Registro == nil {
		if cfg.HistorialTabla != "" {
			if _, err := tx.Exec(`DELETE FROM `+cfg.HistorialTabla+` WHERE `+cfg.IDColumna+` = ?`, state.ID); err != nil {
				return err
			}
		}
		if state.Modulo == "expedientes" {
			if err := deleteExpedienteFrentesTx(tx, state.ID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`DELETE FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, state.ID); err != nil {
			return err
		}
		return nil
	}
	// Si el registro se está restaurando, lo quitamos de la papelera
	existePapelera, err := papeleraExiste(tx)
	if err == nil && existePapelera {
		if _, err := tx.Exec(`DELETE FROM papelera WHERE modulo = ? AND id_registro = ?`, state.Modulo, state.ID); err != nil {
			return fmt.Errorf("limpiando papelera en restauración: %w", err)
		}
	}
	row := state.Registro
	if state.Modulo == "recobros" {
		if err := canonicalizeRecobro(row); err != nil {
			return err
		}
		for _, historyRow := range state.Historial {
			if err := canonicalizeRecobro(historyRow); err != nil {
				return err
			}
		}
	}
	var restoredFrentes []expedienteFrenteAdicionalInput
	if state.Modulo == "expedientes" && state.FrentesAdicionales != nil {
		restoredFrentes, err = expedienteFrentesFromRows(state.FrentesAdicionales)
		if err != nil {
			return err
		}
	}
	columns := make([]string, 0, len(row))
	values := make([]interface{}, 0, len(row))
	pl := make([]string, 0, len(row))
	for column, value := range row {
		if column == "documentos" {
			continue
		}
		if strings.HasPrefix(column, "id_") && value == "" {
			value = nil
		}
		columns = append(columns, column)
		values = append(values, value)
		pl = append(pl, "?")
	}
	// A legacy snapshot has no knowledge of the child table. Update an existing
	// expediente in place so restoring it does not cascade-delete newer extras.
	updatedExisting := false
	if state.Modulo == "expedientes" && state.FrentesAdicionales == nil {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, state.ID).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			sets := make([]string, 0, len(columns))
			updateValues := make([]interface{}, 0, len(values)+1)
			for i, column := range columns {
				if column == cfg.IDColumna {
					continue
				}
				sets = append(sets, column+" = ?")
				updateValues = append(updateValues, values[i])
			}
			if len(sets) > 0 {
				updateValues = append(updateValues, state.ID)
				if _, err := tx.Exec(`UPDATE `+cfg.Tabla+` SET `+strings.Join(sets, ",")+
					` WHERE `+cfg.IDColumna+` = ?`, updateValues...); err != nil {
					return fmt.Errorf("restaurando fila %s: %w", cfg.Tabla, err)
				}
			}
			updatedExisting = true
		}
	}
	if !updatedExisting {
		if _, err := tx.Exec(`INSERT OR REPLACE INTO `+cfg.Tabla+` (`+strings.Join(columns, ",")+
			`) VALUES (`+strings.Join(pl, ",")+")", values...); err != nil {
			return fmt.Errorf("restaurando fila %s: %w", cfg.Tabla, err)
		}
	}
	if rel, ok := documentosPorModulo[state.Modulo]; ok {
		if _, err := tx.Exec(`DELETE FROM `+rel.tabla+` WHERE `+rel.fk+` = ?`, state.ID); err != nil {
			return fmt.Errorf("limpiando documentos: %w", err)
		}
		for _, docID := range state.Documentos {
			if _, err := tx.Exec(`INSERT INTO `+rel.tabla+` (`+rel.fk+`, id_documento) VALUES (?, ?)`, state.ID, docID); err != nil {
				return fmt.Errorf("restaurando documento %d: %w", docID, err)
			}
		}
	}
	if state.Modulo == "expedientes" && state.FrentesAdicionales != nil {
		if err := replaceExpedienteFrentesTx(tx, state.ID, restoredFrentes); err != nil {
			return fmt.Errorf("restaurando frentes adicionales: %w", err)
		}
	}
	// Current states carry a non-nil audit slice, including an empty one. Older
	// persisted Undo entries omitted it, so leave their audit rows untouched.
	if cfg.HistorialTabla != "" && state.Historial != nil {
		if _, err := tx.Exec(`DELETE FROM `+cfg.HistorialTabla+` WHERE `+cfg.IDColumna+` = ?`, state.ID); err != nil {
			return fmt.Errorf("limpiando historial: %w", err)
		}
		for _, historyRow := range state.Historial {
			if err := insertRow(tx, cfg.HistorialTabla, historyRow); err != nil {
				return fmt.Errorf("restaurando historial: %w", err)
			}
		}
	}
	return nil
}

func insertRow(tx *sql.Tx, table string, row Row) error {
	columns := make([]string, 0, len(row))
	values := make([]interface{}, 0, len(row))
	placeholders := make([]string, 0, len(row))
	for column, value := range row {
		columns = append(columns, column)
		values = append(values, value)
		placeholders = append(placeholders, "?")
	}
	if len(columns) == 0 {
		return fmt.Errorf("fila vacía para %s", table)
	}
	_, err := tx.Exec(`INSERT INTO `+table+` (`+strings.Join(columns, ",")+`) VALUES (`+strings.Join(placeholders, ",")+`)`, values...)
	return err
}

func (a *App) undoRedoModulo(modulo string, redo bool) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return "", fmt.Errorf("no hay base de datos abierta")
	}
	if _, ok := Modulos[modulo]; !ok {
		return "", fmt.Errorf("modulo no soportado: %s", modulo)
	}
	scope := "module:" + modulo
	var cursor int64
	if err := a.db.QueryRow(`SELECT entry_id FROM app_undo_cursors WHERE scope = ?`, scope).Scan(&cursor); err != nil {
		return "", fmt.Errorf("no hay acciones para %s: %w", map[bool]string{false: "deshacer", true: "rehacer"}[redo], err)
	}
	operator, order, stateColumn := "=", "DESC", "before_state"
	if redo {
		operator, order, stateColumn = ">", "ASC", "after_state"
	}
	var entryID int64
	var action, description, entityType, stateJSON string
	query := `SELECT id, action, description, entity_type, ` + stateColumn + ` FROM app_undo_entries WHERE scope = ? AND id ` + operator + ` ? ORDER BY id ` + order + ` LIMIT 1`
	if err := a.db.QueryRow(query, scope, cursor).Scan(&entryID, &action, &description, &entityType, &stateJSON); err != nil {
		return "", fmt.Errorf("no hay acciones para %s", map[bool]string{false: "deshacer", true: "rehacer"}[redo])
	}
	tx, err := a.db.Begin()
	if err != nil {
		return "", err
	}
	if entityType == "catalog" {
		var state catalogUndoState
		err = json.Unmarshal([]byte(stateJSON), &state)
		if err == nil {
			err = restoreCatalogUndoState(tx, state)
		}
	} else {
		var state appUndoState
		err = json.Unmarshal([]byte(stateJSON), &state)
		if err == nil {
			err = a.restoreAppUndoState(tx, &state)
		}
	}
	if err != nil {
		_ = tx.Rollback()
		return "", err
	}
	newCursor := int64(0)
	if !redo {
		if err := tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM app_undo_entries WHERE scope = ? AND id < ?`, scope, entryID).Scan(&newCursor); err != nil {
			_ = tx.Rollback()
			return "", err
		}
	} else {
		newCursor = entryID
	}
	if _, err := tx.Exec(`UPDATE app_undo_cursors SET entry_id = ? WHERE scope = ?`, newCursor, scope); err != nil {
		_ = tx.Rollback()
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	if entityType == "catalog" {
		a.catalogs = nil
	}
	return description, nil
}

func (a *App) UndoModulo(modulo string) (string, error) { return a.undoRedoModulo(modulo, false) }
func (a *App) RedoModulo(modulo string) (string, error) { return a.undoRedoModulo(modulo, true) }

func (a *App) EstadoUndoModulo(modulo string) (bool, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return false, false
	}
	scope := "module:" + modulo
	var cursor int64
	if a.db.QueryRow(`SELECT entry_id FROM app_undo_cursors WHERE scope = ?`, scope).Scan(&cursor) != nil {
		return false, false
	}
	var undoCount, redoCount int
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries WHERE scope = ? AND id = ?`, scope, cursor).Scan(&undoCount)
	_ = a.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries WHERE scope = ? AND id > ?`, scope, cursor).Scan(&redoCount)
	return undoCount > 0, redoCount > 0
}

func NewApp() *App { return &App{ctx: context.Background()} }

func lastDatabaseStatePath() string {
	dir, err := uploadDataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, lastDBStateFileName)
}

func (a *App) guardarUltimaBaseDatos(path string) {
	statePath := lastDatabaseStatePath()
	if statePath == "" {
		return
	}
	if err := os.WriteFile(statePath, []byte(strings.TrimSpace(path)+"\n"), 0o600); err != nil {
		log.Printf("No se pudo guardar la última BD: %v", err)
	}
}

func bdRecientesStatePath() string {
	dir, err := uploadDataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, recientesDBStateFileName)
}

func (a *App) persistirBDRecientes(recientes []string) error {
	statePath := bdRecientesStatePath()
	if statePath == "" {
		return fmt.Errorf("no se pudo localizar el directorio de configuración")
	}
	data, err := json.MarshalIndent(recientes, "", "  ")
	if err != nil {
		return fmt.Errorf("serializando BDs recientes: %w", err)
	}
	if err := os.WriteFile(statePath, data, 0o600); err != nil {
		return fmt.Errorf("guardando BDs recientes: %w", err)
	}
	return nil
}

// registrarBDReciente añade el path al inicio de la lista de recientes,
// deduplica y trunca a un máximo de maxBDRecientes entradas.
func (a *App) registrarBDReciente(path string) error {
	recientes, err := a.listarBDRecientes()
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("leyendo BDs recientes: %w", err)
	}
	nuevos := make([]string, 0, maxBDRecientes)
	vistos := make(map[string]bool, maxBDRecientes+1)
	for _, p := range append([]string{path}, recientes...) {
		if p == "" || vistos[p] {
			continue
		}
		vistos[p] = true
		nuevos = append(nuevos, p)
		if len(nuevos) >= maxBDRecientes {
			break
		}
	}
	return a.persistirBDRecientes(nuevos)
}

// listarBDRecientes lee el archivo de recientes y devuelve solo los paths
// que siguen existiendo en disco, en orden de más reciente a más antiguo.
func (a *App) listarBDRecientes() ([]string, error) {
	statePath := bdRecientesStatePath()
	if statePath == "" {
		return nil, fmt.Errorf("no se pudo localizar el directorio de configuración")
	}
	data, err := os.ReadFile(statePath)
	if err != nil {
		return nil, err
	}
	var recientes []string
	if err := json.Unmarshal(data, &recientes); err != nil {
		return nil, fmt.Errorf("parseando BDs recientes: %w", err)
	}
	existentes := make([]string, 0, len(recientes))
	for _, path := range recientes {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		existentes = append(existentes, path)
	}
	return existentes, nil
}

// QuitarBDReciente elimina un path de la lista de recientes. Si el path no
// está en la lista (o el archivo de recientes no existe) no es un error.
func (a *App) QuitarBDReciente(path string) error {
	recientes, err := a.listarBDRecientes()
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("leyendo BDs recientes: %w", err)
	}
	objetivo := filepath.Clean(path)
	filtrados := make([]string, 0, len(recientes))
	cambio := false
	for _, p := range recientes {
		if filepath.Clean(p) == objetivo {
			cambio = true
			continue
		}
		filtrados = append(filtrados, p)
	}
	if !cambio {
		return nil
	}
	return a.persistirBDRecientes(filtrados)
}

func (a *App) autoAbrirUltimaBD() {
	statePath := lastDatabaseStatePath()
	if statePath == "" {
		return
	}
	raw, err := os.ReadFile(statePath)
	if err != nil {
		return
	}
	path := strings.TrimSpace(string(raw))
	if path == "" || !validDatabaseExtension(path) {
		return
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		log.Printf("Autoabrir BD: la última BD ya no está disponible: %s", path)
		return
	}
	if err := a.AbrirBaseDatos(path); err != nil {
		log.Printf("Autoabrir BD: no se pudo abrir %s: %v", path, err)
	}
}

func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	recientes, err := a.listarBDRecientes()
	if err == nil && len(recientes) >= 2 {
		// Hay 2 o más BDs recientes distintas: el frontend muestra el
		// selector de recientes y no se autoabre ninguna.
		return
	}
	a.autoAbrirUltimaBD()
}

func (a *App) SetBackupMaxCopies(n int) {
	if n < 1 {
		n = 1
	}
	if n > 20 {
		n = 20
	}
	backupMaxCopies.Store(int64(n))
}

func (a *App) GetBackupMaxCopies() int { return int(backupMaxCopies.Load()) }

func (a *App) AbrirBaseDatos(filePath string) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	previousDB, previousPath, previousBackup := a.db, a.dbPath, a.lastBackup
	if previousDB != nil {
		if err := a.crearBackupForzado(); err != nil {
			return fmt.Errorf("no se puede cambiar la base de datos sin backup: %w", err)
		}
	}

	if strings.Contains(filePath, "?") {
		return fmt.Errorf("el nombre del archivo no puede contener el carácter '?'")
	}
	db, err := sql.Open("sqlite3", filePath+dsnParams)
	if err != nil {
		return fmt.Errorf("no se pudo abrir BD: %w", err)
	}

	if err = db.Ping(); err != nil {
		db.Close()
		return fmt.Errorf("no se pudo conectar a BD: %w", err)
	}
	var openedVersion int
	if err := db.QueryRow("PRAGMA user_version").Scan(&openedVersion); err != nil {
		db.Close()
		return fmt.Errorf("no se pudo leer la versión del esquema: %w", err)
	}
	if openedVersion > currentSchemaVersion {
		db.Close()
		return fmt.Errorf("versión de esquema %d no soportada; esta aplicación admite hasta %d", openedVersion, currentSchemaVersion)
	}

	a.db = db
	a.dbPath = filePath
	a.lastBackup = time.Time{}
	a.catalogs = nil
	restore := func(err error) error {
		db.Close()
		a.db = previousDB
		a.dbPath = previousPath
		a.lastBackup = previousBackup
		a.catalogs = nil
		return err
	}

	if err := a.initializeDatabaseSchema(db); err != nil {
		return restore(err)
	}
	if err := a.migrateRutaProcesosSchema(); err != nil {
		return restore(fmt.Errorf("no se pudo migrar schema ruta procesos: %w", err))
	}
	if err := applySchemaMigrations(db); err != nil {
		return restore(err)
	}

	// Plegar el WAL al archivo principal para que la BD quede autocontenida.
	// En Windows el -wal/-shm en %TEMP% puede no ser legible por conexiones
	// nuevas tras recargar, dejando la vista sin registros.
	if _, err := db.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		log.Printf("AbrirBaseDatos: checkpoint: %v", err)
	}

	if previousDB != nil {
		previousDB.Close()
	}

	a.guardarUltimaBaseDatos(filePath)
	if err := a.registrarBDReciente(filePath); err != nil {
		log.Printf("No se pudo registrar la BD en recientes: %v", err)
	}

	return nil
}

func (a *App) initializeDatabaseSchema(db *sql.DB) error {
	var baseTables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'expedientes'`).Scan(&baseTables); err != nil {
		return fmt.Errorf("no se pudo inspeccionar el esquema: %w", err)
	}
	if baseTables == 0 {
		for _, f := range []string{
			"data/sql/01_master_control_docs_presidencia.sql",
			"data/sql/02_modulos_adicionales.sql",
			"data/sql/03_ruta_procesos.sql",
		} {
			if err := executeEmbeddedSQL(db, f); err != nil {
				return err
			}
		}
		_, err := db.Exec("PRAGMA user_version = 0")
		return err
	}

	var routeTables int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'ruta_procesos_hoja'`).Scan(&routeTables); err != nil {
		return fmt.Errorf("no se pudo inspeccionar Ruta de Procesos: %w", err)
	}
	if routeTables == 0 {
		if err := executeEmbeddedSQL(db, "data/sql/03_ruta_procesos.sql"); err != nil {
			return err
		}
	}
	return nil
}

func executeEmbeddedSQL(db *sql.DB, path string) error {
	content, err := sqlFS.ReadFile(path)
	if err != nil {
		return fmt.Errorf("error leyendo %s: %w", path, err)
	}
	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("error ejecutando %s: %w", path, err)
	}
	return nil
}

func applySchemaMigrations(db *sql.DB) error {
	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("no se pudo leer la versión del esquema: %w", err)
	}
	if version > currentSchemaVersion {
		return fmt.Errorf("versión de esquema %d no soportada; esta aplicación admite hasta %d", version, currentSchemaVersion)
	}
	for next := version + 1; next <= currentSchemaVersion; next++ {
		path := fmt.Sprintf("data/sql/migrations/%03d.sql", next)
		content, err := migrationFS.ReadFile(path)
		if err != nil {
			return fmt.Errorf("error leyendo migración %s: %w", path, err)
		}
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("iniciando migración %d: %w", next, err)
		}
		if next == 20 {
			// La 019 histórica pudo (o no) añadir fechas_adicionales a recobros;
			// hist_recobros nunca la tuvo. Se garantizan ambas en un solo paso.
			if err := ensureRecobrosFechasColumnas(tx); err != nil {
				_ = tx.Rollback()
				return fmt.Errorf("preparando migración 20 (fechas_adicionales): %w", err)
			}
		}
		if _, err := tx.Exec(string(content)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("ejecutando migración %d: %w", next, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", next)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("versionando migración %d: %w", next, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("confirmando migración %d: %w", next, err)
		}
	}
	return nil
}

func ensureRecobrosFechasColumnas(tx *sql.Tx) error {
	for _, tabla := range []string{"recobros", "hist_recobros"} {
		var count int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM pragma_table_info(?) WHERE name = 'fechas_adicionales'`, tabla).Scan(&count); err != nil {
			return err
		}
		if count == 0 {
			if _, err := tx.Exec(`ALTER TABLE ` + tabla + ` ADD COLUMN fechas_adicionales TEXT`); err != nil {
				return err
			}
		}
	}
	return nil
}

func (a *App) migrateRutaProcesosSchema() error {
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	var count int
	if err := a.db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info('ruta_procesos_junta') WHERE name = 'nombre'`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	_, err := a.db.Exec(`ALTER TABLE ruta_procesos_junta ADD COLUMN nombre TEXT NOT NULL DEFAULT 'JUNTA DIRECTIVA'`)
	return err
}

func (a *App) CerrarBaseDatos() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db != nil {
		// This API cannot report errors and shutdown must still release the file;
		// unlike destructive/switch operations, a failed close backup is logged.
		if err := a.crearBackupForzado(); err != nil {
			log.Printf("Backup de cierre falló: %v", err)
		}
		a.db.Close()
		a.db = nil
		a.lastBackup = time.Time{}
		a.catalogs = nil
	}
	a.dbPath = ""
}

func (a *App) Shutdown(context.Context) {
	a.CerrarBaseDatos()
}

func (a *App) crearBackup() error {
	if a.db == nil || a.dbPath == "" {
		return nil
	}
	if !a.lastBackup.IsZero() && time.Since(a.lastBackup) < 2*time.Minute {
		return nil
	}
	if err := a.crearBackupAhora(); err != nil {
		return err
	}
	a.lastBackup = time.Now()
	return nil
}

func (a *App) crearBackupForzado() error {
	if err := a.crearBackupAhora(); err != nil {
		return err
	}
	a.lastBackup = time.Now()
	return nil
}

func (a *App) crearBackupAhora() error {
	if a.dbPath == "" || a.db == nil {
		return nil
	}

	dir := filepath.Dir(a.dbPath)
	base := filepath.Base(a.dbPath)
	sep := string(filepath.Separator)
	maxCopies := int(backupMaxCopies.Load())
	tmpPath := dir + sep + base + ".bak.tmp"

	if err := a.copyDBOnline(tmpPath); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("error creando backup temporal: %w", err)
	}

	oldest := dir + sep + base + ".bak." + strconv.Itoa(maxCopies)
	if err := os.Remove(oldest); err != nil && !os.IsNotExist(err) {
		log.Printf("error removiendo backup antiguo %s: %v", oldest, err)
	}
	for i := maxCopies - 1; i >= 1; i-- {
		src := dir + sep + base + ".bak." + strconv.Itoa(i)
		dst := dir + sep + base + ".bak." + strconv.Itoa(i+1)
		if _, err := os.Stat(src); err == nil {
			if err := os.Rename(src, dst); err != nil {
				log.Printf("error renombrando backup %s → %s: %v", src, dst, err)
			}
		}
	}
	if err := os.Rename(tmpPath, dir+sep+base+".bak.1"); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("error moviendo backup temporal: %w", err)
	}
	return nil
}

func (a *App) DescargarBD(destPath string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.dbPath == "" {
		return fmt.Errorf("no hay base de datos abierta")
	}

	return a.copyDBOnline(destPath)
}

func (a *App) queryRows(query string, args ...interface{}) ([]Row, error) {
	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}
	rows, err := a.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var results []Row
	for rows.Next() {
		values := make([]interface{}, len(cols))
		valuePtrs := make([]interface{}, len(cols))
		for i := range values {
			valuePtrs[i] = &values[i]
		}

		if err := rows.Scan(valuePtrs...); err != nil {
			return nil, err
		}

		row := make(Row)
		for i, col := range cols {
			val := values[i]
			switch v := val.(type) {
			case []byte:
				row[col] = string(v)
			case time.Time:
				if v.IsZero() {
					row[col] = ""
				} else {
					row[col] = v.Format(fechaLayout)
				}
			default:
				if val == nil {
					row[col] = ""
				} else {
					row[col] = val
				}
			}
		}
		results = append(results, row)
	}
	if err := rows.Err(); err != nil {
		return results, err
	}
	return results, nil
}

func (a *App) exec(query string, args ...interface{}) (sql.Result, error) {
	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}
	return a.db.Exec(query, args...)
}

func construirOrdenEstatus(cfg ModuloConfig, orden string) (string, bool) {
	partes := strings.Fields(orden)
	if len(partes) == 0 || partes[0] != ordenEstatusEspecial {
		return "", false
	}
	colEstatus, ok := columnaEstatusPorVista[cfg.Vista]
	if !ok {
		return "", false
	}
	// El agrupamiento "firmado" se resuelve contra cat_estatus_detalle por
	// nombre, usando la visualizacion (incluye FIRMADO y SE ENTREGA CON LA
	// FIRMA); los valores sin visualizacion quedan del lado de pendientes.
	firmadoExpr := "(SELECT COALESCE(visualizacion, '') FROM cat_estatus_detalle WHERE nombre = " + colEstatus + ") = '" + estatusFirmado + "'"
	// DESC (predeterminado): pendientes primero, firmados al final.
	// ASC: firmados primero, pendientes al final.
	if len(partes) > 1 && strings.EqualFold(partes[1], "ASC") {
		return fmt.Sprintf("CASE WHEN %s THEN 0 ELSE 1 END, %s, %s ASC",
			firmadoExpr, colEstatus, cfg.IDColumna), true
	}
	return fmt.Sprintf("CASE WHEN %s THEN 1 ELSE 0 END, %s, %s DESC",
		firmadoExpr, colEstatus, cfg.IDColumna), true
}

func sanitizarOrden(orden string, def string, columnasVista []string) string {
	validMap := make(map[string]bool, len(columnasVista)+len(columnasOrdenValidas)+1)
	for _, c := range columnasVista {
		validMap[c] = true
	}
	for c := range columnasOrdenValidas {
		validMap[c] = true
	}
	validMap[def] = true

	partes := strings.Fields(orden)
	if len(partes) == 0 {
		return def + " DESC"
	}
	col := partes[0]
	if !validMap[col] {
		return def + " DESC"
	}
	dir := "DESC"
	if len(partes) > 1 {
		d := strings.ToUpper(partes[1])
		if d == "ASC" || d == "DESC" {
			dir = d
		}
	}
	return col + " " + dir
}

func (a *App) ObtenerFilas(moduloKey string, orden string) ([]Row, error) {
	// Need to get columns before locking the main mutex if we use ObtenerColumnasVista
	// But actually ObtenerColumnasVista only takes an RLock, which is safe.
	// However, to avoid any lock issues, we just do the query first.
	cfg, ok := Modulos[moduloKey]
	if !ok {
		return nil, fmt.Errorf("modulo no soportado: %s", moduloKey)
	}

	cols, err := a.ObtenerColumnasVista(cfg.Vista)
	if err != nil {
		cols = cfg.Columnas // Fallback
	}

	a.mu.RLock()
	defer a.mu.RUnlock()

	orden = sanitizarOrden(orden, cfg.IDColumna, cols)
	where := ""
	args := []interface{}{}
	if idHoja, err := a.hojaActiva(); err == nil && idHoja > 0 {
		where = ` WHERE "id_hoja" = ?`
		args = append(args, idHoja)
	}
	q := `SELECT * FROM ` + cfg.Vista + where + ` ORDER BY ` + orden
	return a.queryRows(q, args...)
}

func (a *App) ObtenerFilasPaginado(moduloKey, orden string, pagina, pageSize int) ([]Row, int, error) {
	return a.obtenerFilasPaginadoConFiltro(moduloKey, orden, "", pagina, pageSize)
}

func (a *App) ObtenerFilasPaginadoConFiltro(moduloKey, orden, filtro string, pagina, pageSize int) ([]Row, int, error) {
	return a.obtenerFilasPaginadoConFiltro(moduloKey, orden, filtro, pagina, pageSize)
}

func (a *App) obtenerFilasPaginadoConFiltro(moduloKey, orden, filtro string, pagina, pageSize int) ([]Row, int, error) {
	cfg, ok := Modulos[moduloKey]
	if !ok {
		return nil, 0, fmt.Errorf("modulo no soportado: %s", moduloKey)
	}

	cols, err := a.ObtenerColumnasVista(cfg.Vista)
	if err != nil {
		cols = cfg.Columnas
	}

	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, 0, fmt.Errorf("no hay base de datos abierta")
	}

	if pagina < 1 {
		pagina = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	if esp, ok := construirOrdenEstatus(cfg, orden); ok {
		orden = esp
	} else {
		orden = sanitizarOrden(orden, cfg.IDColumna, cols)
	}

	whereParts := make([]string, 0, 3)
	args := make([]interface{}, 0)
	if filtro = strings.TrimSpace(strings.ToLower(filtro)); filtro != "" {
		parts := make([]string, 0, len(cols))
		for _, col := range cols {
			parts = append(parts, `LOWER(CAST("`+strings.ReplaceAll(col, `"`, `""`)+`" AS TEXT)) LIKE ?`)
			args = append(args, "%"+filtro+"%")
		}
		whereParts = append(whereParts, "("+strings.Join(parts, " OR ")+")")
	}
	if idHoja, err := a.hojaActiva(); err == nil && idHoja > 0 {
		whereParts = append(whereParts, `"id_hoja" = ?`)
		args = append(args, idHoja)
	}
	where := ""
	if len(whereParts) > 0 {
		where = " WHERE " + strings.Join(whereParts, " AND ")
	}
	var total int
	countQ := `SELECT COUNT(*) FROM ` + cfg.Vista + where
	if err := a.db.QueryRow(countQ, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar filas: %w", err)
	}

	totalPages := (total + pageSize - 1) / pageSize
	if totalPages < 1 {
		totalPages = 1
	}
	if pagina > totalPages {
		pagina = totalPages
	}

	offset := (pagina - 1) * pageSize
	q := `SELECT * FROM ` + cfg.Vista + where + ` ORDER BY ` + orden + ` LIMIT ? OFFSET ?`
	queryArgs := append(args, pageSize, offset)
	filas, err := a.queryRows(q, queryArgs...)
	if err != nil {
		return nil, 0, err
	}

	return filas, totalPages, nil
}

func (a *App) ObtenerFilaPorId(moduloKey string, id int) (Row, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	cfg, ok := Modulos[moduloKey]
	if !ok {
		return nil, fmt.Errorf("modulo no soportado: %s", moduloKey)
	}

	q := `SELECT * FROM ` + cfg.Tabla + ` WHERE ` + cfg.IDColumna + ` = ?`
	args := []interface{}{id}
	if idHoja, err := a.hojaActiva(); err == nil && idHoja > 0 {
		q += ` AND id_hoja = ?`
		args = append(args, idHoja)
	}
	rows, err := a.queryRows(q, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("registro %d no encontrado en %s", id, moduloKey)
	}
	row := rows[0]
	if rel, ok := documentosPorModulo[moduloKey]; ok {
		qDocs := `SELECT d.id, d.nombre FROM ` + rel.tabla + ` md JOIN cat_documento d ON d.id = md.id_documento WHERE md.` + rel.fk + ` = ? ORDER BY d.nombre`
		docRows, err := a.queryRows(qDocs, id)
		if err != nil {
			return nil, fmt.Errorf("error leyendo documentos: %w", err)
		}
		row["documentos"] = docRows
	}
	if moduloKey == "expedientes" {
		existe, err := tablaExiste(a.db, "expediente_frentes_adicionales")
		if err != nil {
			return nil, fmt.Errorf("error inspeccionando frentes adicionales: %w", err)
		}
		if existe {
			frentes, err := queryRowsWith(a.db, `SELECT orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd
				FROM expediente_frentes_adicionales WHERE id_expediente = ? ORDER BY orden`, id)
			if err != nil {
				return nil, fmt.Errorf("error leyendo frentes adicionales: %w", err)
			}
			row["frentes_adicionales"] = frentes
		}
	}
	return row, nil
}

// camposClaveExpediente son los campos de identificación de un expediente,
// con su etiqueta legible y el orden en que se comprueban los duplicados.
var camposClaveExpediente = []struct {
	columna  string
	etiqueta string
}{
	{"solped", "SOLPED"},
	{"nro_proceso", "N° de Proceso"},
	{"nro_contrato_sicac", "N° SICAC"},
	{"nro_contrato_sap", "N° SAP"},
}

// buscarRegistroDuplicado busca otro registro (distinto de idActual) que ya
// tenga el valor dado en la columna indicada del módulo y devuelve su id, o 0
// si no existe. El filtro por hoja activa evita falsos duplicados entre años.
// El llamador debe mantener a.mu (RLock o Lock) y pasar un queryer válido.
func (a *App) buscarRegistroDuplicado(q rowQueryer, modulo, columna, valor string, idActual int64) (int64, error) {
	cfg, ok := Modulos[modulo]
	if !ok {
		return 0, fmt.Errorf("modulo no soportado: %s", modulo)
	}
	query := `SELECT ` + cfg.IDColumna + ` FROM ` + cfg.Tabla + ` WHERE ` + columna + ` = ? AND ` + cfg.IDColumna + ` != ?`
	args := []interface{}{valor, idActual}
	existeHojas, err := tablaExiste(q, "bd_hojas")
	if err != nil {
		return 0, err
	}
	if existeHojas {
		var idHoja int64
		err := q.QueryRow(`SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1`).Scan(&idHoja)
		if err != nil && err != sql.ErrNoRows {
			return 0, err
		}
		if idHoja > 0 {
			query += ` AND id_hoja = ?`
			args = append(args, idHoja)
		}
	}
	query += ` LIMIT 1`
	var id int64
	err = q.QueryRow(query, args...).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return id, nil
}

// expedienteDuplicado busca otro expediente que ya use alguno de los campos
// clave. Devuelve la columna, su etiqueta, el valor y el id del primer
// duplicado encontrado (todo vacío si no hay).
func (a *App) expedienteDuplicado(data map[string]interface{}, idActual int64) (columna, etiqueta, valor string, idExistente int64, err error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return "", "", "", 0, fmt.Errorf("no hay base de datos abierta")
	}
	for _, campo := range camposClaveExpediente {
		v := strings.TrimSpace(undoText(data[campo.columna]))
		if v == "" {
			continue
		}
		id, err := a.buscarRegistroDuplicado(a.db, "expedientes", campo.columna, v, idActual)
		if err != nil {
			return "", "", "", 0, err
		}
		if id > 0 {
			return campo.columna, campo.etiqueta, v, id, nil
		}
	}
	return "", "", "", 0, nil
}

// buscarDuplicadoExpedienteCampo busca un duplicado de un único campo clave.
// Se usa para avisar mientras se escribe, antes del guardado.
func (a *App) buscarDuplicadoExpedienteCampo(columna, valor string, idActual int64) (int64, error) {
	permitida := false
	for _, campo := range camposClaveExpediente {
		if campo.columna == columna {
			permitida = true
			break
		}
	}
	if !permitida {
		return 0, fmt.Errorf("campo de duplicado no permitido: %s", columna)
	}
	valor = strings.TrimSpace(valor)
	if valor == "" {
		return 0, nil
	}

	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	return a.buscarRegistroDuplicado(a.db, "expedientes", columna, valor, idActual)
}

func (a *App) GuardarFila(moduloKey string, data map[string]interface{}, documentos ...[]int64) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db == nil {
		return 0, fmt.Errorf("no hay base de datos abierta")
	}

	cfg, ok := Modulos[moduloKey]
	if !ok {
		return 0, fmt.Errorf("modulo no soportado: %s", moduloKey)
	}
	var expedienteFrentes []expedienteFrenteAdicionalInput
	expedienteFrentesProvided := false
	if moduloKey == "expedientes" {
		if raw, exists := data[expedienteFrentesJSONField]; exists {
			expedienteFrentesProvided = true
			encoded, err := expedienteFrentesJSONValue(raw)
			if err != nil {
				return 0, fmt.Errorf("leyendo frentes adicionales: %w", err)
			}
			expedienteFrentes, err = parseExpedienteFrentesJSON(encoded)
			if err != nil {
				return 0, err
			}
		}
	}
	if moduloKey == "recobros" {
		if err := validarParejaFechas("período base", undoText(data["fecha_inicio"]), undoText(data["fecha_final"])); err != nil {
			return 0, err
		}
		if raw, exists := data["fechas_adicionales"]; exists {
			encoded, err := expedienteFrentesJSONValue(raw)
			if err != nil {
				return 0, fmt.Errorf("leyendo fechas adicionales: %w", err)
			}
			fechas, err := parseRecobroFechasJSON(encoded)
			if err != nil {
				return 0, err
			}
			if strings.TrimSpace(encoded) == "" {
				data["fechas_adicionales"] = nil
			} else {
				normalized, err := json.Marshal(fechas)
				if err != nil {
					return 0, fmt.Errorf("normalizando fechas adicionales: %w", err)
				}
				data["fechas_adicionales"] = string(normalized)
			}
		}
		if err := canonicalizeRecobro(Row(data)); err != nil {
			return 0, err
		}
	}

	// La hoja del registro la decide siempre el servidor.
	delete(data, "id_hoja")

	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	docIDs := []int64{}
	if len(documentos) > 0 {
		docIDs = documentos[0]
	} else if raw, ok := data["id_documento"]; ok {
		switch v := raw.(type) {
		case int:
			docIDs = []int64{int64(v)}
		case int64:
			docIDs = []int64{v}
		case float64:
			docIDs = []int64{int64(v)}
		case string:
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				docIDs = []int64{n}
			}
		}
	}
	seenDocs := make(map[int64]bool, len(docIDs))
	cleanDocs := make([]int64, 0, len(docIDs))
	for _, docID := range docIDs {
		if docID > 0 && !seenDocs[docID] {
			seenDocs[docID] = true
			cleanDocs = append(cleanDocs, docID)
		}
	}
	docIDs = cleanDocs
	rel, hasDocs := documentosPorModulo[moduloKey]

	validateDocs := func(tx *sql.Tx) error {
		if !hasDocs || len(docIDs) == 0 {
			return nil
		}
		for _, docID := range docIDs {
			var modulo sql.NullString
			if err := tx.QueryRow(`SELECT modulo FROM cat_documento WHERE id = ?`, docID).Scan(&modulo); err != nil {
				return fmt.Errorf("documento %d inválido: %w", docID, err)
			}
			if modulo.Valid && modulo.String != "" && modulo.String != "global" && modulo.String != moduloKey {
				return fmt.Errorf("el documento %d no pertenece al módulo %s", docID, moduloKey)
			}
		}
		return nil
	}
	validateSuperintendencia := func(tx *sql.Tx) error {
		if !containsString(cfg.Columnas, "id_gerencia") || !containsString(cfg.Columnas, "id_superintendencia") {
			return nil
		}
		superintendenciaID := int64(undoInt(data["id_superintendencia"]))
		if superintendenciaID == 0 {
			return nil
		}
		gerenciaID := int64(undoInt(data["id_gerencia"]))
		if gerenciaID == 0 {
			return fmt.Errorf("debe indicar una gerencia al seleccionar una superintendencia")
		}
		var gerenciaCatalogo sql.NullInt64
		if err := tx.QueryRow(`SELECT id_gerencia FROM cat_superintendencia WHERE id = ?`, superintendenciaID).Scan(&gerenciaCatalogo); err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("la superintendencia %d no existe", superintendenciaID)
			}
			return fmt.Errorf("validando superintendencia: %w", err)
		}
		if !gerenciaCatalogo.Valid || gerenciaCatalogo.Int64 != gerenciaID {
			return fmt.Errorf("la superintendencia %d no pertenece a la gerencia %d", superintendenciaID, gerenciaID)
		}
		return nil
	}

	idVal, ok := data[cfg.IDColumna]
	delete(data, cfg.IDColumna)

	// Solo se persisten las columnas que realmente existen en la tabla:
	// BDs sin la migración 009 no tienen documentos_texto ni id_hoja.
	columnasExistentes, err := columnasDeTabla(a.db, cfg.Tabla)
	if err != nil {
		return 0, fmt.Errorf("inspeccionando columnas de %s: %w", cfg.Tabla, err)
	}
	columnas := make([]string, 0, len(cfg.Columnas))
	for _, col := range cfg.Columnas {
		if columnasExistentes[col] {
			columnas = append(columnas, col)
		}
	}

	var id int64
	if ok && idVal != nil {
		switch v := idVal.(type) {
		case float64:
			id = int64(v)
		case int:
			id = int64(v)
		case int64:
			id = v
		case string:
			if v != "" {
				parsed, err := strconv.ParseInt(v, 10, 64)
				if err != nil {
					return 0, fmt.Errorf("id inválido: %v", idVal)
				}
				id = parsed
			}
		default:
			return 0, fmt.Errorf("id tipo no soportado: %T", idVal)
		}
	}
	vals := make([]interface{}, len(columnas))
	for i, col := range columnas {
		if col == "id_documento" {
			continue
		}
		v, ok := data[col]
		if !ok || v == nil {
			vals[i] = nil
		} else {
			vals[i] = v
		}
	}

	if id > 0 {
		if err := a.withTx(func(tx *sql.Tx) error {
			undoBefore, err := captureAppUndoStateTx(tx, moduloKey, id)
			if err != nil {
				return err
			}
			if undoBefore == nil {
				return fmt.Errorf("registro %d no encontrado en %s", id, moduloKey)
			}
			if err := validateDocs(tx); err != nil {
				return err
			}
			if err := validateSuperintendencia(tx); err != nil {
				return err
			}
			beforeSnapshots, err := snapshotCount(tx, cfg, id)
			if err != nil {
				return err
			}
			if expedienteFrentesProvided {
				if err := replaceExpedienteFrentesTx(tx, id, expedienteFrentes); err != nil {
					return err
				}
			}
			var sets []string
			var setVals []interface{}
			for i, col := range columnas {
				if col == cfg.IDColumna || col == "id_documento" {
					continue
				}
				if vals[i] != nil {
					sets = append(sets, col+" = ?")
					setVals = append(setVals, vals[i])
				} else {
					sets = append(sets, col+" = NULL")
				}
			}
			if len(sets) > 0 {
				setVals = append(setVals, id)
				q := `UPDATE ` + cfg.Tabla + ` SET ` + strings.Join(sets, ", ") +
					`, fecha_actualizacion = CURRENT_DATE WHERE ` + cfg.IDColumna + ` = ?`
				result, err := tx.Exec(q, setVals...)
				if err != nil {
					return fmt.Errorf("error al actualizar: %w", err)
				}
				affected, err := result.RowsAffected()
				if err != nil {
					return fmt.Errorf("comprobando actualización: %w", err)
				}
				if affected != 1 {
					return fmt.Errorf("registro %d no encontrado en %s", id, moduloKey)
				}
			}
			if hasDocs {
				if _, err := tx.Exec(`DELETE FROM `+rel.tabla+` WHERE `+rel.fk+` = ?`, id); err != nil {
					return err
				}
				for _, docID := range docIDs {
					if _, err := tx.Exec(`INSERT INTO `+rel.tabla+` (`+rel.fk+`, id_documento) VALUES (?, ?)`, id, docID); err != nil {
						return err
					}
				}
				afterSnapshots, err := snapshotCount(tx, cfg, id)
				if err != nil {
					return err
				}
				if afterSnapshots == beforeSnapshots {
					if err := insertSnapshot(tx, cfg, id); err != nil {
						return err
					}
				} else if err := updateLatestSnapshotDocuments(tx, cfg, id); err != nil {
					return err
				}
			}
			if err := updateLatestSnapshotFrentes(tx, cfg, id); err != nil {
				return err
			}
			undoAfter, err := captureAppUndoStateTx(tx, moduloKey, id)
			if err != nil {
				return err
			}
			return recordAppUndoTx(tx, "module:"+moduloKey, "record-update", "record", id, undoBefore, undoAfter)
		}); err != nil {
			return 0, err
		}
		return id, nil
	}

	var insCols []string
	var insVals []interface{}
	for i, col := range columnas {
		if col == cfg.IDColumna || col == "id_documento" {
			continue
		}
		if vals[i] != nil {
			insCols = append(insCols, col)
			insVals = append(insVals, vals[i])
		}
	}
	if columnasExistentes["id_hoja"] {
		if idHoja, err := a.hojaActiva(); err == nil && idHoja > 0 {
			insCols = append(insCols, "id_hoja")
			insVals = append(insVals, idHoja)
		}
	}
	placeholders := make([]string, len(insCols))
	for i := range placeholders {
		placeholders[i] = "?"
	}
	q := `INSERT INTO ` + cfg.Tabla + ` (` + strings.Join(insCols, ", ") +
		`) VALUES (` + strings.Join(placeholders, ", ") + `)`
	var insertedID int64
	err = a.withTx(func(tx *sql.Tx) error {
		if err := validateDocs(tx); err != nil {
			return err
		}
		if err := validateSuperintendencia(tx); err != nil {
			return err
		}
		res, err := tx.Exec(q, insVals...)
		if err != nil {
			return fmt.Errorf("error al insertar: %w", err)
		}
		insertedID, err = res.LastInsertId()
		if err != nil {
			return fmt.Errorf("error obteniendo id insertado: %w", err)
		}
		if expedienteFrentesProvided {
			if err := replaceExpedienteFrentesTx(tx, insertedID, expedienteFrentes); err != nil {
				return err
			}
		}
		if hasDocs {
			for _, docID := range docIDs {
				if _, err := tx.Exec(`INSERT INTO `+rel.tabla+` (`+rel.fk+`, id_documento) VALUES (?, ?)`, insertedID, docID); err != nil {
					return err
				}
			}
			if err := updateLatestSnapshotDocuments(tx, cfg, insertedID); err != nil {
				return err
			}
		}
		if err := updateLatestSnapshotFrentes(tx, cfg, insertedID); err != nil {
			return err
		}
		undoAfter, err := captureAppUndoStateTx(tx, moduloKey, insertedID)
		if err != nil {
			return err
		}
		return recordAppUndoTx(tx, "module:"+moduloKey, "record-create", "record", insertedID, nil, undoAfter)
	})
	if err != nil {
		return 0, err
	}
	return insertedID, nil
}

// documentosDeRegistro devuelve los id_documento asociados a un registro.
func (a *App) documentosDeRegistro(modulo string, id int64) ([]int64, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	rel, ok := documentosPorModulo[modulo]
	if !ok {
		return nil, nil
	}
	rows, err := queryRowsWith(a.db, `SELECT id_documento FROM `+rel.tabla+` WHERE `+rel.fk+` = ? ORDER BY id_documento`, id)
	if err != nil {
		return nil, fmt.Errorf("leyendo documentos del registro: %w", err)
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		if v, ok := row["id_documento"]; ok {
			ids = append(ids, int64(undoInt(v)))
		}
	}
	return ids, nil
}

// DuplicarRegistro crea una copia del registro id del módulo indicado con sus
// documentos y, en expedientes, sus frentes adicionales. No copia el historial
// (los triggers lo recrean al insertar). El registro copiado se asigna a la
// hoja activa.
func (a *App) DuplicarRegistro(modulo string, id int64) (int64, error) {
	if a.db == nil {
		return 0, fmt.Errorf("no hay base de datos abierta")
	}
	cfg, ok := Modulos[modulo]
	if !ok {
		return 0, &validacionError{msg: "el módulo no soporta duplicación"}
	}
	var exists int
	a.mu.RLock()
	err := a.db.QueryRow(`SELECT 1 FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ? LIMIT 1`, id).Scan(&exists)
	a.mu.RUnlock()
	if err == sql.ErrNoRows {
		return 0, &validacionError{msg: "el registro a duplicar no existe"}
	}
	if err != nil {
		return 0, err
	}
	registro, err := a.ObtenerFilaPorId(modulo, int(id))
	if err != nil {
		if strings.Contains(err.Error(), "no encontrado") {
			return 0, &validacionError{msg: "el registro a duplicar no existe"}
		}
		return 0, err
	}
	data := make(map[string]interface{}, len(registro))
	for k, v := range registro {
		switch k {
		case cfg.IDColumna, "fecha_creacion", "fecha_actualizacion", "id_hoja",
			"papelera", "documentos", "frentes_adicionales":
			continue
		}
		if texto, esTexto := v.(string); esTexto && strings.TrimSpace(texto) == "" {
			v = nil
		}
		data[k] = v
	}
	if modulo == "expedientes" {
		if frentes, ok := registro["frentes_adicionales"].([]Row); ok {
			encoded, err := json.Marshal(frentes)
			if err != nil {
				return 0, fmt.Errorf("serializando frentes adicionales: %w", err)
			}
			data[expedienteFrentesJSONField] = string(encoded)
		}
	}
	docIDs, err := a.documentosDeRegistro(modulo, id)
	if err != nil {
		return 0, err
	}
	return a.GuardarFila(modulo, data, docIDs)
}

func snapshotCount(tx *sql.Tx, cfg ModuloConfig, id int64) (int, error) {
	var count int
	err := tx.QueryRow("SELECT COUNT(*) FROM "+cfg.HistorialTabla+" WHERE "+cfg.IDColumna+" = ?", id).Scan(&count)
	return count, err
}

func documentText(tx *sql.Tx, modulo string, id int64) (string, error) {
	rel := documentosPorModulo[modulo]
	var value sql.NullString
	err := tx.QueryRow(`SELECT GROUP_CONCAT(d.nombre, ' / ') FROM `+rel.tabla+` md JOIN cat_documento d ON d.id = md.id_documento WHERE md.`+rel.fk+` = ?`, id).Scan(&value)
	if err != nil {
		return "", err
	}
	if !value.Valid {
		return "", nil
	}
	return value.String, nil
}

func updateLatestSnapshotDocuments(tx *sql.Tx, cfg ModuloConfig, id int64) error {
	docs, err := documentText(tx, moduleForTable(cfg.Tabla), id)
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE "+cfg.HistorialTabla+" SET documentos = ? WHERE id_movimiento = (SELECT MAX(id_movimiento) FROM "+cfg.HistorialTabla+" WHERE "+cfg.IDColumna+" = ?)", docs, id)
	return err
}

func moduleForTable(table string) string {
	for module, cfg := range Modulos {
		if cfg.Tabla == table {
			return module
		}
	}
	return ""
}

func insertSnapshot(tx *sql.Tx, cfg ModuloConfig, id int64) error {
	module := moduleForTable(cfg.Tabla)
	docs, err := documentText(tx, module, id)
	if err != nil {
		return err
	}
	mainCols := map[string]bool{}
	rows, err := tx.Query("PRAGMA table_info(" + cfg.Tabla + ")")
	if err != nil {
		return err
	}
	for rows.Next() {
		var n int
		var name, typ string
		var notnull, pk int
		var def interface{}
		if err := rows.Scan(&n, &name, &typ, &notnull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		mainCols[name] = true
	}
	rows.Close()
	histCols := map[string]bool{}
	rows, err = tx.Query("PRAGMA table_info(" + cfg.HistorialTabla + ")")
	if err != nil {
		return err
	}
	for rows.Next() {
		var n int
		var name, typ string
		var notnull, pk int
		var def interface{}
		if err := rows.Scan(&n, &name, &typ, &notnull, &def, &pk); err != nil {
			rows.Close()
			return err
		}
		histCols[name] = true
	}
	rows.Close()
	cols := []string{cfg.IDColumna, "documentos"}
	selects := []string{"m." + cfg.IDColumna, "?"}
	args := []interface{}{docs}
	for _, col := range cfg.Columnas {
		if mainCols[col] && histCols[col] {
			cols = append(cols, col)
			selects = append(selects, "m."+col)
		}
	}
	q := "INSERT INTO " + cfg.HistorialTabla + " (" + strings.Join(cols, ",") + ") SELECT " + strings.Join(selects, ",") + " FROM " + cfg.Tabla + " m WHERE m." + cfg.IDColumna + " = ?"
	args = append(args, id)
	_, err = tx.Exec(q, args...)
	return err
}

func (a *App) withTx(fn func(tx *sql.Tx) error) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			tx.Rollback()
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	committed = true
	return nil
}

func (a *App) EliminarFila(moduloKey string, id int64) error {
	return a.EliminarFilas(moduloKey, []int64{id})
}

func (a *App) EliminarFilas(moduloKey string, ids []int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}

	cfg, ok := Modulos[moduloKey]
	if !ok {
		return fmt.Errorf("modulo no soportado: %s", moduloKey)
	}
	if len(ids) == 0 {
		return nil
	}

	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}

	err := a.withTx(func(tx *sql.Tx) error {
		for _, id := range ids {
			beforeUndo, err := captureAppUndoStateTx(tx, moduloKey, id)
			if err != nil {
				return err
			}
			if beforeUndo == nil {
				return fmt.Errorf("registro %d no encontrado en %s", id, moduloKey)
			}
			if err := guardarEnPapeleraTx(tx, beforeUndo); err != nil {
				return err
			}
			if cfg.HistorialTabla != "" {
				qHist := `DELETE FROM ` + cfg.HistorialTabla + ` WHERE ` + cfg.IDColumna + ` = ?`
				if _, err := tx.Exec(qHist, id); err != nil {
					return err
				}
			}

			qDel := `DELETE FROM ` + cfg.Tabla + ` WHERE ` + cfg.IDColumna + ` = ?`
			result, err := tx.Exec(qDel, id)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected != 1 {
				return fmt.Errorf("registro %d no encontrado en %s", id, moduloKey)
			}
			if err := recordAppUndoTx(tx, "module:"+moduloKey, "record-delete", "record", id, beforeUndo, nil); err != nil {
				return err
			}
		}
		return nil
	})
	return err
}

// --- Hojas / años ---

type Hoja struct {
	ID     int64  `json:"id"`
	Anio   int    `json:"anio"`
	Nombre string `json:"nombre"`
	Activo bool   `json:"activo"`
}

// tablaExiste devuelve true si la tabla existe en la BD (conexión o tx).
func tablaExiste(queryer rowQueryer, tabla string) (bool, error) {
	var count int
	rows, err := queryer.Query(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = ?`, tabla)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return false, rows.Err()
	}
	if err := rows.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, rows.Err()
}

// columnaExiste devuelve true si la tabla tiene la columna indicada.
// El nombre de la tabla es una constante interna, no se interpola input del usuario.
func columnaExiste(queryer rowQueryer, tabla, columna string) (bool, error) {
	var count int
	rows, err := queryer.Query(`SELECT COUNT(*) FROM pragma_table_info('`+tabla+`') WHERE name = ?`, columna)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	if !rows.Next() {
		return false, rows.Err()
	}
	if err := rows.Scan(&count); err != nil {
		return false, err
	}
	return count > 0, rows.Err()
}

// columnasDeTabla devuelve el conjunto de columnas reales de la tabla.
func columnasDeTabla(queryer rowQueryer, tabla string) (map[string]bool, error) {
	rows, err := queryer.Query("PRAGMA table_info(" + tabla + ")")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columnas := make(map[string]bool)
	for rows.Next() {
		var cid, notnull, pk int
		var name, typ string
		var def interface{}
		if err := rows.Scan(&cid, &name, &typ, &notnull, &def, &pk); err != nil {
			return nil, err
		}
		columnas[name] = true
	}
	return columnas, rows.Err()
}

// hojaActiva devuelve el id de la hoja activa. Devuelve 0 cuando el mecanismo de
// hojas no está disponible (BD sin la migración 009). Defensivamente crea o
// activa la hoja del año en curso si no existe ninguna activa.
// El llamador debe mantener a.mu (RLock o Lock) y a.db no nil.
func (a *App) hojaActiva() (int64, error) {
	existe, err := tablaExiste(a.db, "bd_hojas")
	if err != nil {
		return 0, err
	}
	if !existe {
		return 0, nil
	}
	var id int64
	err = a.db.QueryRow(`SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1`).Scan(&id)
	if err == nil {
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}
	// Defensivo: la migración siembra la hoja del año actual; si no hay activa,
	// se activa la hoja del año en curso o se crea.
	anio := time.Now().Year()
	var existente int64
	if err := a.db.QueryRow(`SELECT id FROM bd_hojas WHERE anio = ?`, anio).Scan(&existente); err == nil {
		if _, err := a.db.Exec(`UPDATE bd_hojas SET activo = 1 WHERE id = ?`, existente); err != nil {
			return 0, err
		}
		return existente, nil
	}
	res, err := a.db.Exec(`INSERT INTO bd_hojas (anio, activo) VALUES (?, 1)`, anio)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (a *App) ListarHojas() ([]Hoja, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}
	existe, err := tablaExiste(a.db, "bd_hojas")
	if err != nil {
		return nil, err
	}
	if !existe {
		return []Hoja{}, nil
	}
	filas, err := a.queryRows(`SELECT id, anio, nombre, activo FROM bd_hojas ORDER BY anio`)
	if err != nil {
		return nil, err
	}
	hojas := make([]Hoja, 0, len(filas))
	for _, fila := range filas {
		hojas = append(hojas, Hoja{
			ID:     int64(undoInt(fila["id"])),
			Anio:   undoInt(fila["anio"]),
			Nombre: undoText(fila["nombre"]),
			Activo: undoInt(fila["activo"]) == 1,
		})
	}
	return hojas, nil
}

// CrearHoja crea una hoja a partir de un nombre libre (año de 4 dígitos u otro
// identificador alfanumérico), copia la pertenencia de catálogos desde
// copiarDesde (si > 0) y la deja como hoja activa.
func (a *App) CrearHoja(nombre string, copiarDesde int64) (Hoja, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return Hoja{}, fmt.Errorf("no hay base de datos abierta")
	}
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return Hoja{}, fmt.Errorf("el nombre de la hoja es obligatorio")
	}
	var anio *int
	if v, err := strconv.Atoi(nombre); err == nil && v >= 1000 && v <= 9999 {
		anio = &v
	}
	if anio != nil {
		var yaExiste int
		if err := a.db.QueryRow(`SELECT COUNT(*) FROM bd_hojas WHERE anio = ?`, *anio).Scan(&yaExiste); err != nil {
			return Hoja{}, err
		}
		if yaExiste > 0 {
			return Hoja{}, fmt.Errorf("ya existe una hoja para el año %d", *anio)
		}
	}
	var yaNombre int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM bd_hojas WHERE lower(nombre) = lower(?)`, nombre).Scan(&yaNombre); err != nil {
		return Hoja{}, err
	}
	if yaNombre > 0 {
		return Hoja{}, fmt.Errorf("ya existe una hoja con el nombre «%s»", nombre)
	}
	// anio es NOT NULL UNIQUE: para nombres no numéricos usamos un valor
	// sintético creciente; el rótulo real queda en nombre.
	var valorAnio int
	if anio != nil {
		valorAnio = *anio
	} else {
		var maxAnio int
		_ = a.db.QueryRow(`SELECT COALESCE(MAX(anio), 2000) FROM bd_hojas`).Scan(&maxAnio)
		valorAnio = maxAnio + 1
	}
	nombreSQL := sql.NullString{String: nombre, Valid: anio == nil}
	var nuevaID int64
	err := a.withTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`INSERT INTO bd_hojas (anio, nombre, activo) VALUES (?, ?, 0)`, valorAnio, nombreSQL)
		if err != nil {
			return err
		}
		nuevaID, err = res.LastInsertId()
		if err != nil {
			return err
		}
		if copiarDesde > 0 {
			if _, err := tx.Exec(`INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
				SELECT tabla, id_valor, ? FROM cat_hojas WHERE id_hoja = ?`, nuevaID, copiarDesde); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`UPDATE bd_hojas SET activo = CASE WHEN id = ? THEN 1 ELSE 0 END`, nuevaID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return Hoja{}, err
	}
	a.catalogs = nil
	return Hoja{ID: nuevaID, Anio: valorAnio, Nombre: nombreSQL.String, Activo: true}, nil
}

// EliminarHoja borra una hoja que no sea la activa ni la única, y que no
// tenga registros asociados.
func (a *App) EliminarHoja(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	var existe, activo int
	if err := a.db.QueryRow(`SELECT COUNT(*), COALESCE((SELECT activo FROM bd_hojas WHERE id = ?), 0) FROM bd_hojas WHERE id = ?`, id, id).Scan(&existe, &activo); err != nil {
		return err
	}
	if existe == 0 {
		return fmt.Errorf("la hoja %d no existe", id)
	}
	if activo == 1 {
		return fmt.Errorf("no se puede eliminar la hoja activa; active otra primero")
	}
	var total int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM bd_hojas`).Scan(&total); err != nil {
		return err
	}
	if total <= 1 {
		return fmt.Errorf("no se puede eliminar la única hoja existente")
	}
	tablas := []string{
		"expedientes", "req_materiales", "memorandums", "recobros", "valuaciones",
		"aprobacion_jd", "certificacion_bdu", "vacaciones", "reposos_medicos",
	}
	registros := 0
	for _, tabla := range tablas {
		var c int
		if err := a.db.QueryRow(`SELECT COUNT(*) FROM `+tabla+` WHERE id_hoja = ?`, id).Scan(&c); err != nil {
			return err
		}
		registros += c
	}
	if registros > 0 {
		return fmt.Errorf("la hoja tiene %d registro(s); elimínalos o muévelos a otra hoja antes de borrarla", registros)
	}
	if _, err := a.db.Exec(`DELETE FROM cat_hojas WHERE id_hoja = ?`, id); err != nil {
		return err
	}
	if _, err := a.db.Exec(`DELETE FROM bd_hojas WHERE id = ?`, id); err != nil {
		return err
	}
	a.catalogs = nil
	return nil
}

// ActivarHoja deja la hoja indicada como única activa.
func (a *App) ActivarHoja(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	var yaExiste int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM bd_hojas WHERE id = ?`, id).Scan(&yaExiste); err != nil {
		return err
	}
	if yaExiste == 0 {
		return fmt.Errorf("la hoja %d no existe", id)
	}
	if _, err := a.db.Exec(`UPDATE bd_hojas SET activo = CASE WHEN id = ? THEN 1 ELSE 0 END`, id); err != nil {
		return err
	}
	a.catalogs = nil
	return nil
}

// RenombrarHoja cambia el rótulo (nombre) de una hoja existente. El campo
// anio (NOT NULL UNIQUE) no se toca: las hojas creadas sin nombre numérico
// usan un anio sintético creciente, por lo que el rótulo real vive en nombre.
func (a *App) RenombrarHoja(id int64, nombre string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return fmt.Errorf("el nombre de la hoja es obligatorio")
	}
	var yaExiste int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM bd_hojas WHERE id = ?`, id).Scan(&yaExiste); err != nil {
		return err
	}
	if yaExiste == 0 {
		return fmt.Errorf("la hoja %d no existe", id)
	}
	var yaRótulo int
	if err := a.db.QueryRow(`
		SELECT COUNT(*) FROM bd_hojas
		WHERE id != ? AND (
			(nombre IS NOT NULL AND lower(nombre) = lower(?))
			OR (nombre IS NULL AND CAST(anio AS TEXT) = ?)
		)`, id, nombre, nombre).Scan(&yaRótulo); err != nil {
		return err
	}
	if yaRótulo > 0 {
		return fmt.Errorf("ya existe una hoja con el nombre «%s»", nombre)
	}
	if _, err := a.db.Exec(`UPDATE bd_hojas SET nombre = ? WHERE id = ?`, sql.NullString{String: nombre, Valid: true}, id); err != nil {
		return err
	}
	a.catalogs = nil
	return nil
}

// --- Papelera ---

type PapeleraItem struct {
	ID               int64  `json:"id"`
	Modulo           string `json:"modulo"`
	ModuloNombre     string `json:"modulo_nombre"`
	Identificador    string `json:"identificador"`
	FechaEliminacion string `json:"fecha_eliminacion"`
}

func papeleraExiste(tx *sql.Tx) (bool, error) {
	var count int
	if err := tx.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'papelera'`).Scan(&count); err != nil {
		return false, err
	}
	return count > 0, nil
}

func guardarEnPapeleraTx(tx *sql.Tx, state *appUndoState) error {
	if state == nil {
		return nil
	}
	existe, err := papeleraExiste(tx)
	if err != nil || !existe {
		return err
	}
	raw, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("serializando registro para la papelera: %w", err)
	}
	tieneHoja, err := columnaExiste(tx, "papelera", "id_hoja")
	if err != nil {
		return err
	}
	if tieneHoja {
		idHoja := int64(undoInt(state.Registro["id_hoja"]))
		if idHoja == 0 {
			idHoja = 1
		}
		_, err = tx.Exec(`INSERT INTO papelera (modulo, id_registro, datos_json, id_hoja) VALUES (?, ?, ?, ?)`, state.Modulo, state.ID, string(raw), idHoja)
		return err
	}
	_, err = tx.Exec(`INSERT INTO papelera (modulo, id_registro, datos_json) VALUES (?, ?, ?)`, state.Modulo, state.ID, string(raw))
	return err
}

func identificadorPapelera(state *appUndoState) string {
	if state == nil || state.Registro == nil {
		return ""
	}
	for _, key := range []string{"solped", "asunto", "descripcion_proceso", "descripcion_materiales", "serial_equipo"} {
		if value := rowGetStr(state.Registro, key); value != "" {
			return value
		}
	}
	return fmt.Sprintf("#%d", state.ID)
}

func (a *App) PapeleraListar() ([]PapeleraItem, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}
	var existe int
	if err := a.db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'papelera'`).Scan(&existe); err != nil {
		return nil, err
	}
	if existe == 0 {
		return []PapeleraItem{}, nil
	}
	where := ""
	args := []interface{}{}
	if idHoja, err := a.hojaActiva(); err == nil && idHoja > 0 {
		if tieneHoja, err := columnaExiste(a.db, "papelera", "id_hoja"); err == nil && tieneHoja {
			where = " WHERE id_hoja = ?"
			args = append(args, idHoja)
		}
	}
	filas, err := a.queryRows(`SELECT id, modulo, datos_json, fecha_eliminacion FROM papelera`+where+` ORDER BY id DESC`, args...)
	if err != nil {
		return nil, err
	}
	items := make([]PapeleraItem, 0, len(filas))
	for _, fila := range filas {
		item := PapeleraItem{
			ID:               int64(undoInt(fila["id"])),
			Modulo:           rowGetStr(fila, "modulo"),
			FechaEliminacion: rowGetStr(fila, "fecha_eliminacion"),
		}
		item.ModuloNombre = Modulos[item.Modulo].Nombre
		if item.ModuloNombre == "" {
			item.ModuloNombre = item.Modulo
		}
		var state appUndoState
		if err := json.Unmarshal([]byte(rowGetStr(fila, "datos_json")), &state); err == nil {
			item.Identificador = identificadorPapelera(&state)
		}
		if item.Identificador == "" {
			item.Identificador = "#" + rowGetStr(fila, "id")
		}
		items = append(items, item)
	}
	return items, nil
}

func (a *App) PapeleraRestaurar(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	return a.withTx(func(tx *sql.Tx) error {
		var modulo, raw string
		if err := tx.QueryRow(`SELECT modulo, datos_json FROM papelera WHERE id = ?`, id).Scan(&modulo, &raw); err != nil {
			return fmt.Errorf("el registro no está en la papelera: %w", err)
		}
		var state appUndoState
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			return fmt.Errorf("el snapshot de la papelera está dañado: %w", err)
		}
		if state.Modulo == "" {
			state.Modulo = modulo
		}
		if err := a.restoreAppUndoState(tx, &state); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM papelera WHERE id = ?`, id); err != nil {
			return err
		}
		return nil
	})
}

func (a *App) PapeleraBorrar(id int64) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	result, err := a.db.Exec(`DELETE FROM papelera WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected != 1 {
		return fmt.Errorf("el registro no está en la papelera")
	}
	return nil
}

func (a *App) NukearBD() (int, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay base de datos abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return 0, fmt.Errorf("no se puede vaciar la base sin backup: %w", err)
	}
	eliminados := 0
	err := a.withTx(func(tx *sql.Tx) error {
		for _, key := range modulosRegistro {
			cfg := Modulos[key]
			filas, err := queryRowsWith(tx, `SELECT `+cfg.IDColumna+` FROM `+cfg.Tabla+` ORDER BY `+cfg.IDColumna)
			if err != nil {
				return err
			}
			for _, fila := range filas {
				id := int64(undoInt(fila[cfg.IDColumna]))
				before, err := captureAppUndoStateTx(tx, key, id)
				if err != nil {
					return err
				}
				if before == nil {
					continue
				}
				if err := guardarEnPapeleraTx(tx, before); err != nil {
					return err
				}
				if cfg.HistorialTabla != "" {
					if _, err := tx.Exec(`DELETE FROM `+cfg.HistorialTabla+` WHERE `+cfg.IDColumna+` = ?`, id); err != nil {
						return err
					}
				}
				if _, err := tx.Exec(`DELETE FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, id); err != nil {
					return err
				}
				eliminados++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return eliminados, nil
}

func (a *App) CrearBaseDatosAnio(anio int) (string, error) {
	if anio < 1000 || anio > 9999 {
		return "", fmt.Errorf("año inválido: debe tener 4 dígitos")
	}
	dir, err := uploadDataDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo preparar el directorio de bases de datos: %w", err)
	}
	path := filepath.Join(dir, fmt.Sprintf("expedientes_%d.db", anio))
	if _, err := os.Stat(path); err == nil {
		return "", fmt.Errorf("ya existe una base de datos para el año %d", anio)
	}
	db, err := sql.Open("sqlite3", path+dsnParams)
	if err != nil {
		return "", fmt.Errorf("no se pudo crear la base de datos: %w", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		removeDatabaseFiles(path)
		return "", fmt.Errorf("no se pudo crear la base de datos: %w", err)
	}
	if err := db.Close(); err != nil {
		removeDatabaseFiles(path)
		return "", fmt.Errorf("no se pudo crear la base de datos: %w", err)
	}
	if err := a.AbrirBaseDatos(path); err != nil {
		removeDatabaseFiles(path)
		return "", err
	}
	return path, nil
}

func (a *App) ObtenerHistorialFila(moduloKey string, id int) ([]Row, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()

	cfg, ok := Modulos[moduloKey]
	if !ok {
		return nil, fmt.Errorf("modulo no soportado: %s", moduloKey)
	}

	if cfg.HistorialTabla == "" {
		return nil, fmt.Errorf("modulo %s no tiene soporte para historial", moduloKey)
	}

	query := cfg.buildQueryHistorial()
	if moduloKey == "expedientes" {
		hasFrentes, err := columnaExiste(a.db, cfg.HistorialTabla, "frentes_adicionales")
		if err != nil {
			return nil, err
		}
		if hasFrentes {
			query = strings.Replace(query, "h.id_movimiento,", "h.id_movimiento, COALESCE(h.frentes_adicionales, '[]') AS frentes_adicionales,", 1)
		}
	}
	return a.queryRows(query, id)
}

func (a *App) ObtenerColumnasVista(vista string) ([]string, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("no hay BD abierta")
	}

	// Validar que la vista esté en el whitelist de módulos conocidos
	vistaValida := false
	for _, cfg := range Modulos {
		if cfg.Vista == vista {
			vistaValida = true
			break
		}
	}
	if !vistaValida {
		return nil, fmt.Errorf("vista no válida: %s", vista)
	}

	rows, err := a.db.Query("SELECT * FROM " + vista + " LIMIT 0")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return rows.Columns()
}

func (a *App) ObtenerRutaProcesos() ([]Row, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.queryRows(queryObtenerRutaProcesos)
}

func (a *App) ObtenerDocumentosPendientes(modulo string) ([]Row, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}

	idHoja, err := a.hojaActiva()
	if err != nil {
		return nil, err
	}
	filtroHoja := ""
	if idHoja > 0 {
		filtroHoja = " AND id_hoja = ?"
	}

	modulos := modulosRegistro
	if modulo != "" {
		if _, ok := Modulos[modulo]; !ok {
			return nil, fmt.Errorf("modulo invalido")
		}
		modulos = []string{modulo}
	}

	partes := make([]string, 0, len(modulos))
	for _, key := range modulos {
		cfg := Modulos[key]
		cols := pendientesColumnasPorModulo[key]
		solped := "NULL"
		if cols.Solped != "" {
			solped = cols.Solped
		}
		proceso := "NULL"
		if cols.Proceso != "" {
			proceso = cols.Proceso
		}
		partes = append(partes, fmt.Sprintf(
			`SELECT '%s' AS modulo, CAST(%s AS TEXT) AS id_registro, %s AS solped_equiv, documentos, estatus_detalle AS estatus, %s AS nro_proceso FROM %s WHERE estatus_detalle IS NOT NULL AND (SELECT COALESCE(visualizacion, '') FROM cat_estatus_detalle WHERE nombre = estatus_detalle) != '%s'`+filtroHoja,
			key, cfg.IDColumna, solped, proceso, cfg.Vista, estatusFirmado))
	}

	q := "SELECT modulo, id_registro, solped_equiv, documentos, estatus, nro_proceso FROM (" + strings.Join(partes, " UNION ALL ") + ") ORDER BY estatus, modulo, CAST(id_registro AS INTEGER) DESC"
	args := make([]interface{}, 0, len(partes))
	if idHoja > 0 {
		for range partes {
			args = append(args, idHoja)
		}
	}
	return a.queryRows(q, args...)
}

func (a *App) ObtenerDocumentosPendientesTodos() ([]Row, error) {
	return a.ObtenerDocumentosPendientes("")
}

type RutaProcesosLegend struct {
	ID        int    `json:"id"`
	Nombre    string `json:"nombre"`
	Color     string `json:"color"`
	Ambito    string `json:"ambito"`
	IDHoja    *int   `json:"id_hoja,omitempty"`
	Bloqueado bool   `json:"bloqueado"`
}

type RutaProcesosJunta struct {
	ID          int    `json:"id"`
	IDHoja      int    `json:"id_hoja"`
	Numero      string `json:"numero"`
	Consecutiva int    `json:"consecutiva"`
	Fecha       string `json:"fecha"`
	Nombre      string `json:"nombre"`
}

type RutaProcesosJuntaSemana struct {
	ID          int      `json:"id"`
	IDJunta     int      `json:"id_junta"`
	Numero      int      `json:"numero"`
	FechaInicio string   `json:"fecha_inicio"`
	FechaFin    string   `json:"fecha_fin"`
	Dias        []string `json:"dias"`         // fechas reales entre inicio y fin
	DiasNombres []string `json:"dias_nombres"` // letras de día: L, M, X, J, V, S, D
	NumDias     int      `json:"num_dias"`     // cantidad de días
}

type RutaProcesosJuntaProceso struct {
	ID       int                                      `json:"id"`
	IDJunta  int                                      `json:"id_junta"`
	Numero   int                                      `json:"numero"`
	Proceso  string                                   `json:"proceso"`
	Timeline map[string][]RutaProcesosCronogramaEntry `json:"timeline"`
}

type RutaProcesosCronogramaEntry struct {
	ID            int    `json:"id"`
	IDProceso     int    `json:"id_junta_proceso"`
	Fecha         string `json:"fecha"`
	IDLeyenda     int    `json:"id_leyenda"`
	Nota          string `json:"nota,omitempty"`
	NombreLeyenda string `json:"status_name,omitempty"`
	HexColor      string `json:"hex_color,omitempty"`
}

type RutaProcesosJuntaLeyenda struct {
	ID        int `json:"id"`
	IDJunta   int `json:"id_junta"`
	IDLeyenda int `json:"id_leyenda"`
	Orden     int `json:"orden"`
}

type RutaProcesosHoja struct {
	ID     int    `json:"id"`
	Nombre string `json:"nombre"`
}

type RutaProcesosGanttData struct {
	Hojas        []RutaProcesosHoja         `json:"hojas"`
	CurrentHoja  *RutaProcesosHoja          `json:"current_hoja"`
	Juntas       []RutaProcesosJunta        `json:"juntas"`
	CurrentJunta *RutaProcesosJunta         `json:"current_junta"`
	Semanas      []RutaProcesosJuntaSemana  `json:"semanas"`
	Procesos     []RutaProcesosJuntaProceso `json:"procesos"`
	Legend       []RutaProcesosLegend       `json:"legend"`
	JuntaLegend  []RutaProcesosJuntaLeyenda `json:"junta_legend"`
	CanUndo      bool                       `json:"can_undo"`
	CanRedo      bool                       `json:"can_redo"`
}

func (a *App) ObtenerRutaProcesosData(idHoja int, idJunta int) (*RutaProcesosGanttData, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return nil, fmt.Errorf("no hay BD abierta")
	}

	// 1. Leyendas
	legendRows, err := a.db.Query(`SELECT id, nombre, color, ambito, id_hoja, bloqueado FROM ruta_procesos_leyenda`)
	if err != nil {
		return nil, err
	}
	defer legendRows.Close()
	var legend []RutaProcesosLegend
	for legendRows.Next() {
		var l RutaProcesosLegend
		var bloqueado int
		if err := legendRows.Scan(&l.ID, &l.Nombre, &l.Color, &l.Ambito, &l.IDHoja, &bloqueado); err != nil {
			log.Printf("ObtenerRutaProcesosData: scan leyenda: %v", err)
			continue
		}
		l.Bloqueado = bloqueado == 1
		legend = append(legend, l)
	}
	if err := legendRows.Err(); err != nil {
		return nil, err
	}
	if legend == nil {
		legend = []RutaProcesosLegend{}
	}

	// 2. Hojas
	hojaRows, err := a.db.Query("SELECT id, nombre FROM ruta_procesos_hoja ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer hojaRows.Close()
	var hojas []RutaProcesosHoja
	for hojaRows.Next() {
		var h RutaProcesosHoja
		if err := hojaRows.Scan(&h.ID, &h.Nombre); err != nil {
			log.Printf("ObtenerRutaProcesosData: scan hoja: %v", err)
			continue
		}
		hojas = append(hojas, h)
	}
	if err := hojaRows.Err(); err != nil {
		return nil, err
	}
	if hojas == nil {
		hojas = []RutaProcesosHoja{}
	}

	var currentHoja *RutaProcesosHoja
	if len(hojas) > 0 {
		if idHoja == 0 {
			currentHoja = &hojas[0]
			idHoja = currentHoja.ID
		} else {
			for i := range hojas {
				if hojas[i].ID == idHoja {
					currentHoja = &hojas[i]
					break
				}
			}
			if currentHoja == nil {
				currentHoja = &hojas[0]
				idHoja = currentHoja.ID
			}
		}
	}

	// 3. Juntas
	var juntas []RutaProcesosJunta
	if currentHoja != nil {
		juntaRows, err := a.db.Query("SELECT id, id_hoja, numero, consecutiva, fecha, nombre FROM ruta_procesos_junta WHERE id_hoja = ? ORDER BY numero", currentHoja.ID)
		if err != nil {
			return nil, err
		}
		defer juntaRows.Close()
		for juntaRows.Next() {
			var j RutaProcesosJunta
			if err := juntaRows.Scan(&j.ID, &j.IDHoja, &j.Numero, &j.Consecutiva, &j.Fecha, &j.Nombre); err != nil {
				log.Printf("ObtenerRutaProcesosData: scan junta: %v", err)
				continue
			}
			juntas = append(juntas, j)
		}
		if err := juntaRows.Err(); err != nil {
			return nil, err
		}
	}
	if juntas == nil {
		juntas = []RutaProcesosJunta{}
	}

	var currentJunta *RutaProcesosJunta
	if len(juntas) > 0 {
		if idJunta == 0 {
			currentJunta = &juntas[0]
		} else {
			for i := range juntas {
				if juntas[i].ID == idJunta {
					currentJunta = &juntas[i]
					break
				}
			}
		}
	}

	// 4. Semanas, Procesos, JuntaLegend (para TODAS las juntas de la hoja)
	var semanas []RutaProcesosJuntaSemana
	var procesos []RutaProcesosJuntaProceso
	var juntaLegend []RutaProcesosJuntaLeyenda

	if len(juntas) > 0 {
		juntaIDs := make([]interface{}, len(juntas))
		phs := make([]string, len(juntas))
		for i, j := range juntas {
			juntaIDs[i] = j.ID
			phs[i] = "?"
		}
		inClause := strings.Join(phs, ",")

		// 4a. Semanas
		semRows, err := a.db.Query("SELECT id, id_junta, numero, fecha_inicio, fecha_fin FROM ruta_procesos_junta_semana WHERE id_junta IN ("+inClause+") ORDER BY numero", juntaIDs...)
		if err == nil {
			for semRows.Next() {
				var s RutaProcesosJuntaSemana
				if err := semRows.Scan(&s.ID, &s.IDJunta, &s.Numero, &s.FechaInicio, &s.FechaFin); err == nil {
					s.Dias, s.DiasNombres = calcDiasSemana(s.FechaInicio, s.FechaFin)
					s.NumDias = len(s.Dias)
					semanas = append(semanas, s)
				}
			}
			if err := semRows.Err(); err != nil {
				semRows.Close()
				return nil, err
			}
			semRows.Close()
		}

		// 4b. Procesos
		procRows, err := a.db.Query("SELECT id, id_junta, numero, proceso FROM ruta_procesos_junta_proceso WHERE id_junta IN ("+inClause+") ORDER BY numero", juntaIDs...)
		if err == nil {
			for procRows.Next() {
				var p RutaProcesosJuntaProceso
				if err := procRows.Scan(&p.ID, &p.IDJunta, &p.Numero, &p.Proceso); err == nil {
					p.Timeline = make(map[string][]RutaProcesosCronogramaEntry)
					procesos = append(procesos, p)
				}
			}
			if err := procRows.Err(); err != nil {
				procRows.Close()
				return nil, err
			}
			procRows.Close()
		}

		// 4c. Cronograma (cargar entradas diarias para todos los procesos)
		if len(procesos) > 0 {
			args := make([]interface{}, len(procesos))
			cPhs := make([]string, len(procesos))
			procMap := make(map[int]*RutaProcesosJuntaProceso, len(procesos))
			for i := range procesos {
				procMap[procesos[i].ID] = &procesos[i]
				args[i] = procesos[i].ID
				cPhs[i] = "?"
			}

			cronoRows, err := a.db.Query(
				`SELECT c.id, c.id_junta_proceso, c.fecha, c.nota, l.nombre, l.color
				 FROM ruta_procesos_cronograma c
				 LEFT JOIN ruta_procesos_leyenda l ON c.id_leyenda = l.id
				 WHERE c.id_junta_proceso IN (`+strings.Join(cPhs, ",")+`)`,
				args...)
			if err == nil {
				for cronoRows.Next() {
					var e RutaProcesosCronogramaEntry
					var notaNull, nomNull, colorNull sql.NullString
					if err := cronoRows.Scan(&e.ID, &e.IDProceso, &e.Fecha, &notaNull, &nomNull, &colorNull); err == nil {
						if notaNull.Valid {
							e.Nota = notaNull.String
						}
						if nomNull.Valid {
							e.NombreLeyenda = nomNull.String
						}
						if colorNull.Valid {
							e.HexColor = colorNull.String
						}

						if p, ok := procMap[e.IDProceso]; ok {
							p.Timeline[e.Fecha] = append(p.Timeline[e.Fecha], e)
						}
					}
				}
				if err := cronoRows.Err(); err != nil {
					cronoRows.Close()
					return nil, err
				}
				cronoRows.Close()
			}
		}

		// 4d. Junta — Leyendas
		jlRows, err := a.db.Query("SELECT id, id_junta, id_leyenda, orden FROM ruta_procesos_junta_leyenda WHERE id_junta IN ("+inClause+") ORDER BY orden", juntaIDs...)
		if err == nil {
			for jlRows.Next() {
				var jl RutaProcesosJuntaLeyenda
				if err := jlRows.Scan(&jl.ID, &jl.IDJunta, &jl.IDLeyenda, &jl.Orden); err == nil {
					juntaLegend = append(juntaLegend, jl)
				}
			}
			if err := jlRows.Err(); err != nil {
				jlRows.Close()
				return nil, err
			}
			jlRows.Close()
		}
	}

	if semanas == nil {
		semanas = []RutaProcesosJuntaSemana{}
	}
	if procesos == nil {
		procesos = []RutaProcesosJuntaProceso{}
	}
	if juntaLegend == nil {
		juntaLegend = []RutaProcesosJuntaLeyenda{}
	}

	return &RutaProcesosGanttData{
		Hojas:        hojas,
		CurrentHoja:  currentHoja,
		Juntas:       juntas,
		CurrentJunta: currentJunta,
		Semanas:      semanas,
		Procesos:     procesos,
		Legend:       legend,
		JuntaLegend:  juntaLegend,
	}, nil
}

func calcDiasSemana(inicio, fin string) ([]string, []string) {
	tStart, err := time.Parse("2006-01-02", inicio)
	if err != nil {
		return []string{inicio}, []string{"?"}
	}
	tEnd, err := time.Parse("2006-01-02", fin)
	if err != nil {
		tEnd = tStart.AddDate(0, 0, 4) // fallback: 5 días
	}
	if tEnd.Before(tStart) {
		tEnd = tStart
	}
	nombresDia := map[time.Weekday]string{
		time.Monday: "L", time.Tuesday: "M", time.Wednesday: "X",
		time.Thursday: "J", time.Friday: "V", time.Saturday: "S", time.Sunday: "D",
	}
	var dias []string
	var nombres []string
	for d := tStart; !d.After(tEnd); d = d.AddDate(0, 0, 1) {
		dias = append(dias, d.Format("2006-01-02"))
		if n, ok := nombresDia[d.Weekday()]; ok {
			nombres = append(nombres, n)
		} else {
			nombres = append(nombres, "?")
		}
	}
	return dias, nombres
}

// ============================================================
// Funciones CRUD v2 — Ruta Procesos
// ============================================================

// --- Hojas ---

func (a *App) CrearRutaProcesosHoja(nombre string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	var id int64
	err := a.withRutaProcesosMutation("hoja-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		res, err := tx.Exec("INSERT INTO ruta_procesos_hoja (nombre) VALUES (?)", strings.TrimSpace(nombre))
		if err != nil {
			return nil, err
		}
		id, err = res.LastInsertId()
		return []rutaProcesosCapture{{"ruta_procesos_hoja", "id = ?", []interface{}{id}}}, err
	})
	return id, err
}

func (a *App) EliminarRutaProcesosHoja(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{
		{"ruta_procesos_hoja", "id = ?", []interface{}{id}},
		{"ruta_procesos_junta", "id_hoja = ?", []interface{}{id}},
		{"ruta_procesos_junta_semana", "id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?)", []interface{}{id}},
		{"ruta_procesos_junta_proceso", "id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?)", []interface{}{id}},
		{"ruta_procesos_cronograma", "id_junta_proceso IN (SELECT p.id FROM ruta_procesos_junta_proceso p JOIN ruta_procesos_junta j ON j.id = p.id_junta WHERE j.id_hoja = ?)", []interface{}{id}},
		{"ruta_procesos_leyenda", "id_hoja = ?", []interface{}{id}},
		{"ruta_procesos_junta_leyenda", "id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?) OR id_leyenda IN (SELECT id FROM ruta_procesos_leyenda WHERE id_hoja = ?)", []interface{}{id, id}},
	}
	return a.withRutaProcesosMutation("hoja-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		var blocked int
		if err := tx.QueryRow(`SELECT EXISTS(
			SELECT 1 FROM ruta_procesos_leyenda
			WHERE id_hoja = ? AND bloqueado = 1
		)`, id).Scan(&blocked); err != nil {
			return nil, err
		}
		if blocked == 1 {
			return nil, fmt.Errorf("la hoja contiene una leyenda bloqueada y no se puede eliminar")
		}

		var crossHojaCronograma int
		if err := tx.QueryRow(`SELECT EXISTS(
			SELECT 1
			FROM ruta_procesos_cronograma c
			JOIN ruta_procesos_junta_proceso p ON p.id = c.id_junta_proceso
			JOIN ruta_procesos_junta j ON j.id = p.id_junta
			JOIN ruta_procesos_leyenda l ON l.id = c.id_leyenda
			WHERE l.ambito = 'hoja'
			  AND j.id_hoja <> l.id_hoja
			  AND (j.id_hoja = ? OR l.id_hoja = ?)
		)`, id, id).Scan(&crossHojaCronograma); err != nil {
			return nil, err
		}
		if crossHojaCronograma == 1 {
			return nil, fmt.Errorf("el cronograma contiene una referencia inconsistente entre hojas")
		}

		statements := []struct {
			query string
			args  []interface{}
		}{
			{
				"DELETE FROM ruta_procesos_cronograma WHERE id_junta_proceso IN (SELECT p.id FROM ruta_procesos_junta_proceso p JOIN ruta_procesos_junta j ON j.id = p.id_junta WHERE j.id_hoja = ?)",
				[]interface{}{id},
			},
			{
				"DELETE FROM ruta_procesos_junta_leyenda WHERE id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?) OR id_leyenda IN (SELECT id FROM ruta_procesos_leyenda WHERE id_hoja = ?)",
				[]interface{}{id, id},
			},
			{"DELETE FROM ruta_procesos_junta_proceso WHERE id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?)", []interface{}{id}},
			{"DELETE FROM ruta_procesos_junta_semana WHERE id_junta IN (SELECT id FROM ruta_procesos_junta WHERE id_hoja = ?)", []interface{}{id}},
			{"DELETE FROM ruta_procesos_junta WHERE id_hoja = ?", []interface{}{id}},
			{"DELETE FROM ruta_procesos_leyenda WHERE id_hoja = ?", []interface{}{id}},
			{"DELETE FROM ruta_procesos_hoja WHERE id = ?", []interface{}{id}},
		}
		for _, statement := range statements {
			if _, err := tx.Exec(statement.query, statement.args...); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
}

// --- Juntas ---

func (a *App) CrearRutaProcesosJunta(idHoja, consecutiva int, numero, fecha, nombre string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	if strings.TrimSpace(nombre) == "" {
		nombre = "JUNTA DIRECTIVA"
	}
	var idJunta int64
	err := a.withRutaProcesosMutation("junta-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		res, err := tx.Exec("INSERT INTO ruta_procesos_junta (id_hoja, numero, consecutiva, fecha, nombre) VALUES (?, ?, ?, ?, ?)", idHoja, numero, consecutiva, fecha, nombre)
		if err != nil {
			return nil, err
		}
		idJunta, err = res.LastInsertId()
		if err == nil {
			_, err = tx.Exec(`INSERT INTO ruta_procesos_junta_leyenda (id_junta, id_leyenda, orden)
				SELECT ?, id, 0 FROM ruta_procesos_leyenda WHERE ambito = 'global' OR (ambito = 'hoja' AND id_hoja = ?)`, idJunta, idHoja)
		}
		return []rutaProcesosCapture{
			{"ruta_procesos_junta", "id = ?", []interface{}{idJunta}},
			{"ruta_procesos_junta_leyenda", "id_junta = ?", []interface{}{idJunta}},
		}, err
	})
	return idJunta, err
}

func (a *App) ActualizarRutaProcesosJunta(id, consecutiva int, numero, fecha, nombre string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	if strings.TrimSpace(nombre) == "" {
		nombre = "JUNTA DIRECTIVA"
	}
	action := "junta-update"
	var numActual string
	var consecutivaActual int
	var fechaActual, nombreActual string
	if err := a.db.QueryRow(`SELECT numero, consecutiva, fecha, nombre FROM ruta_procesos_junta WHERE id = ?`, id).Scan(&numActual, &consecutivaActual, &fechaActual, &nombreActual); err == nil &&
		numActual == numero && consecutivaActual == consecutiva && nombreActual == nombre && fechaActual != fecha {
		action = "junta-fecha"
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_junta", "id = ?", []interface{}{id}}}
	return a.withRutaProcesosMutation(action, specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("UPDATE ruta_procesos_junta SET numero = ?, consecutiva = ?, fecha = ?, nombre = ? WHERE id = ?", numero, consecutiva, fecha, nombre, id)
		return specs, err
	})
}

func (a *App) ActualizarRutaProcesosJuntaCampo(id int, campo, valor string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	var column string
	switch campo {
	case "nombre":
		valor = strings.TrimSpace(valor)
		if valor == "" {
			return fmt.Errorf("el nombre no puede estar vacío")
		}
		column = "nombre"
	case "numero":
		valor = strings.TrimSpace(valor)
		if valor == "" {
			return fmt.Errorf("el número de reunión no puede estar vacío")
		}
		column = "numero"
	case "consecutiva":
		if _, err := strconv.Atoi(valor); err != nil {
			return fmt.Errorf("valor numérico inválido")
		}
		column = "consecutiva"
	case "fecha":
		if valor == "" {
			return fmt.Errorf("la fecha no puede estar vacía")
		}
		column = "fecha"
	default:
		return fmt.Errorf("campo inválido")
	}
	action := "junta-update"
	if campo == "fecha" {
		action = "junta-fecha"
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_junta", "id = ?", []interface{}{id}}}
	return a.withRutaProcesosMutation(action, specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("UPDATE ruta_procesos_junta SET "+column+" = ? WHERE id = ?", valor, id)
		return specs, err
	})
}

func (a *App) EliminarRutaProcesosJunta(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{
		{"ruta_procesos_junta", "id = ?", []interface{}{id}},
		{"ruta_procesos_junta_semana", "id_junta = ?", []interface{}{id}},
		{"ruta_procesos_junta_proceso", "id_junta = ?", []interface{}{id}},
		{"ruta_procesos_cronograma", "id_junta_proceso IN (SELECT id FROM ruta_procesos_junta_proceso WHERE id_junta = ?)", []interface{}{id}},
		{"ruta_procesos_junta_leyenda", "id_junta = ?", []interface{}{id}},
	}
	return a.withRutaProcesosMutation("junta-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("DELETE FROM ruta_procesos_junta WHERE id = ?", id)
		return nil, err
	})
}

// --- Semanas ---

func (a *App) AgregarRutaProcesosSemana(idJunta, numero int, fechaInicio, fechaFin string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	inicio, err := time.Parse("2006-01-02", fechaInicio)
	if err != nil {
		return 0, fmt.Errorf("Fechas de semana inválidas")
	}
	fin, err := time.Parse("2006-01-02", fechaFin)
	if err != nil {
		return 0, fmt.Errorf("Fechas de semana inválidas")
	}
	if fin.Before(inicio) {
		return 0, fmt.Errorf("La fecha 'hasta' no puede ser anterior a 'desde'")
	}
	if fin.After(inicio.Add(4 * 24 * time.Hour)) {
		return 0, fmt.Errorf("El rango de la semana no puede superar 5 días")
	}
	if inicio.Weekday() == time.Saturday || inicio.Weekday() == time.Sunday ||
		fin.Weekday() == time.Saturday || fin.Weekday() == time.Sunday {
		return 0, fmt.Errorf("Las semanas van de lunes a viernes")
	}
	var id int64
	err = a.withRutaProcesosMutation("semana-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		res, err := tx.Exec("INSERT INTO ruta_procesos_junta_semana (id_junta, numero, fecha_inicio, fecha_fin) VALUES (?, ?, ?, ?)", idJunta, numero, fechaInicio, fechaFin)
		if err == nil {
			id, err = res.LastInsertId()
		}
		return []rutaProcesosCapture{{"ruta_procesos_junta_semana", "id = ?", []interface{}{id}}}, err
	})
	return id, err
}

func (a *App) EliminarRutaProcesosSemanas(idJunta int, numeros []int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_junta_semana", "id_junta = ?", []interface{}{idJunta}}}
	return a.withRutaProcesosMutation("semana-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		for _, n := range numeros {
			if _, err := tx.Exec("DELETE FROM ruta_procesos_junta_semana WHERE id_junta = ? AND numero = ?", idJunta, n); err != nil {
				return nil, err
			}
		}
		rows, err := tx.Query("SELECT id FROM ruta_procesos_junta_semana WHERE id_junta = ? ORDER BY numero", idJunta)
		if err != nil {
			return nil, err
		}
		var ids []int
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				rows.Close()
				return nil, err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		if err := rows.Close(); err != nil {
			return nil, err
		}
		for i, id := range ids {
			if _, err := tx.Exec("UPDATE ruta_procesos_junta_semana SET numero = ? WHERE id = ?", i+1, id); err != nil {
				return nil, err
			}
		}
		return specs, nil
	})
}

// --- Procesos de Junta ---

func (a *App) AgregarRutaProcesosProceso(idJunta, unusedNumero int, proceso string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	var id int64
	err := a.withRutaProcesosMutation("proceso-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		var numero int
		if err := tx.QueryRow("SELECT COALESCE(MAX(numero), 0) + 1 FROM ruta_procesos_junta_proceso WHERE id_junta = ?", idJunta).Scan(&numero); err != nil {
			return nil, err
		}
		res, err := tx.Exec("INSERT INTO ruta_procesos_junta_proceso (id_junta, numero, proceso) VALUES (?, ?, ?)", idJunta, numero, proceso)
		if err == nil {
			id, err = res.LastInsertId()
		}
		return []rutaProcesosCapture{{"ruta_procesos_junta_proceso", "id = ?", []interface{}{id}}}, err
	})
	return id, err
}

func (a *App) EliminarRutaProcesosProceso(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{
		{"ruta_procesos_junta_proceso", "id = ?", []interface{}{id}},
		{"ruta_procesos_cronograma", "id_junta_proceso = ?", []interface{}{id}},
	}
	return a.withRutaProcesosMutation("proceso-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("DELETE FROM ruta_procesos_junta_proceso WHERE id = ?", id)
		return nil, err
	})
}

func (a *App) ReordenarRutaProcesosProceso(idJunta, idProceso, direction int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if direction != -1 && direction != 1 {
		return fmt.Errorf("dirección de reordenamiento inválida")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var curNum, swapID int
	if err := tx.QueryRow("SELECT numero FROM ruta_procesos_junta_proceso WHERE id = ? AND id_junta = ?", idProceso, idJunta).Scan(&curNum); err != nil {
		return err
	}
	newNum := curNum + direction
	if err := tx.QueryRow("SELECT id FROM ruta_procesos_junta_proceso WHERE id_junta = ? AND numero = ?", idJunta, newNum).Scan(&swapID); err == sql.ErrNoRows {
		return nil
	} else if err != nil {
		return err
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_junta_proceso", "id IN (?, ?)", []interface{}{idProceso, swapID}}}
	before, err := captureRutaProcesos(tx, specs)
	if err != nil {
		return err
	}
	temporary := -(idProceso + 1000000)
	if _, err = tx.Exec("UPDATE ruta_procesos_junta_proceso SET numero = ? WHERE id = ?", temporary, idProceso); err == nil {
		_, err = tx.Exec("UPDATE ruta_procesos_junta_proceso SET numero = ? WHERE id = ?", curNum, swapID)
	}
	if err == nil {
		_, err = tx.Exec("UPDATE ruta_procesos_junta_proceso SET numero = ? WHERE id = ?", newNum, idProceso)
	}
	if err != nil {
		return err
	}
	after, err := captureRutaProcesos(tx, specs)
	if err == nil {
		err = recordRutaProcesosHistoryTx(tx, "proceso-reordenar", before, after)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

// --- Leyendas ---

func (a *App) CrearRutaProcesosLeyenda(nombre, color, ambito string, idHoja *int, idJunta *int) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	var idHojaVal interface{}
	if ambito == "hoja" && idHoja != nil {
		idHojaVal = *idHoja
	}

	if ambito != "global" && ambito != "hoja" && ambito != "junta" {
		return 0, fmt.Errorf("ámbito de leyenda inválido")
	}
	if ambito == "hoja" && idHoja == nil || ambito == "junta" && idJunta == nil {
		return 0, fmt.Errorf("el ámbito de leyenda requiere un destino")
	}
	var idLey int64
	err := a.withRutaProcesosMutation("leyenda-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		res, err := tx.Exec("INSERT INTO ruta_procesos_leyenda (nombre, color, ambito, id_hoja) VALUES (?, ?, ?, ?)", nombre, color, ambito, idHojaVal)
		if err != nil {
			return nil, err
		}
		idLey, err = res.LastInsertId()
		if err != nil {
			return nil, err
		}
		switch ambito {
		case "global":
			_, err = tx.Exec("INSERT INTO ruta_procesos_junta_leyenda (id_junta, id_leyenda, orden) SELECT id, ?, 0 FROM ruta_procesos_junta", idLey)
		case "hoja":
			_, err = tx.Exec("INSERT INTO ruta_procesos_junta_leyenda (id_junta, id_leyenda, orden) SELECT id, ?, 0 FROM ruta_procesos_junta WHERE id_hoja = ?", idLey, *idHoja)
		case "junta":
			_, err = tx.Exec("INSERT INTO ruta_procesos_junta_leyenda (id_junta, id_leyenda, orden) VALUES (?, ?, 0)", *idJunta, idLey)
		}
		return []rutaProcesosCapture{
			{"ruta_procesos_leyenda", "id = ?", []interface{}{idLey}},
			{"ruta_procesos_junta_leyenda", "id_leyenda = ?", []interface{}{idLey}},
		}, err
	})
	return idLey, err
}

func (a *App) ActualizarRutaProcesosLeyenda(id int, nombre, color string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_leyenda", "id = ?", []interface{}{id}}}
	return a.withRutaProcesosMutation("leyenda-update", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		if err := validarRutaProcesosLeyendaDesbloqueadaTx(tx, id, "actualizar"); err != nil {
			return nil, err
		}
		_, err := tx.Exec("UPDATE ruta_procesos_leyenda SET nombre = ?, color = ? WHERE id = ?", nombre, color, id)
		return specs, err
	})
}

func (a *App) EliminarRutaProcesosLeyenda(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{
		{"ruta_procesos_leyenda", "id = ?", []interface{}{id}},
		{"ruta_procesos_junta_leyenda", "id_leyenda = ?", []interface{}{id}},
		{"ruta_procesos_cronograma", "id_leyenda = ?", []interface{}{id}},
	}
	return a.withRutaProcesosMutation("leyenda-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		if err := validarRutaProcesosLeyendaDesbloqueadaTx(tx, id, "eliminar"); err != nil {
			return nil, err
		}
		_, err := tx.Exec("DELETE FROM ruta_procesos_leyenda WHERE id = ?", id)
		return nil, err
	})
}

func validarRutaProcesosLeyendaDesbloqueadaTx(tx *sql.Tx, id int, operacion string) error {
	var bloqueado int
	if err := tx.QueryRow("SELECT bloqueado FROM ruta_procesos_leyenda WHERE id = ?", id).Scan(&bloqueado); err == sql.ErrNoRows {
		return fmt.Errorf("leyenda no encontrada")
	} else if err != nil {
		return err
	}
	if bloqueado == 1 {
		return fmt.Errorf("la leyenda está bloqueada y no se puede %s", operacion)
	}
	return nil
}

func (a *App) ReordenarRutaProcesosLeyenda(idJunta, idLeyenda, direction int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if direction != -1 && direction != 1 {
		return fmt.Errorf("dirección de reordenamiento inválida")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	specs := []rutaProcesosCapture{{"ruta_procesos_junta_leyenda", "id_junta = ?", []interface{}{idJunta}}}
	before, err := captureRutaProcesos(tx, specs)
	if err != nil {
		return err
	}
	rows, err := tx.Query("SELECT id, id_leyenda, orden FROM ruta_procesos_junta_leyenda WHERE id_junta = ? ORDER BY orden ASC, id ASC", idJunta)
	if err != nil {
		return err
	}

	type item struct {
		id        int
		idLeyenda int
		orden     int
	}
	var items []item
	for rows.Next() {
		var it item
		if err := rows.Scan(&it.id, &it.idLeyenda, &it.orden); err != nil {
			rows.Close()
			return err
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}

	idx := -1
	for i, it := range items {
		if it.idLeyenda == idLeyenda {
			idx = i
			break
		}
	}

	if idx == -1 {
		return fmt.Errorf("leyenda no encontrada en la junta")
	}

	swapIdx := idx + direction
	if swapIdx < 0 || swapIdx >= len(items) {
		return nil
	}
	items[idx], items[swapIdx] = items[swapIdx], items[idx]

	for i, it := range items {
		if _, err := tx.Exec("UPDATE ruta_procesos_junta_leyenda SET orden = ? WHERE id = ?", i, it.id); err != nil {
			return err
		}
	}
	after, err := captureRutaProcesos(tx, specs)
	if err == nil {
		err = recordRutaProcesosHistoryTx(tx, "leyenda-reordenar", before, after)
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) ToggleBloquearRutaProcesosLeyenda(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_leyenda", "id = ?", []interface{}{id}}}
	return a.withRutaProcesosMutation("leyenda-bloquear", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("UPDATE ruta_procesos_leyenda SET bloqueado = CASE WHEN bloqueado THEN 0 ELSE 1 END WHERE id = ?", id)
		return specs, err
	})
}

// --- Cronograma ---

func (a *App) GuardarCronogramaDia(idProceso int, fecha string, idLeyenda int, nota string) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return 0, fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	var id int64
	err := a.withRutaProcesosMutation("crono-crear", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		var idJunta, idHoja int
		if err := tx.QueryRow(`
			SELECT p.id_junta, j.id_hoja
			FROM ruta_procesos_junta_proceso p
			JOIN ruta_procesos_junta j ON j.id = p.id_junta
			WHERE p.id = ?`, idProceso).Scan(&idJunta, &idHoja); err == sql.ErrNoRows {
			return nil, fmt.Errorf("proceso no encontrado")
		} else if err != nil {
			return nil, err
		}

		var ambito string
		var idHojaLeyenda sql.NullInt64
		if err := tx.QueryRow("SELECT ambito, id_hoja FROM ruta_procesos_leyenda WHERE id = ?", idLeyenda).Scan(&ambito, &idHojaLeyenda); err == sql.ErrNoRows {
			return nil, fmt.Errorf("leyenda no encontrada")
		} else if err != nil {
			return nil, err
		}

		var linked int
		if err := tx.QueryRow(`SELECT EXISTS(
			SELECT 1
			FROM ruta_procesos_junta_leyenda
			WHERE id_junta = ? AND id_leyenda = ?
		)`, idJunta, idLeyenda).Scan(&linked); err != nil {
			return nil, err
		}
		if linked == 0 {
			return nil, fmt.Errorf("la leyenda no está vinculada a la junta del proceso")
		}
		switch ambito {
		case "global", "junta":
		case "hoja":
			if !idHojaLeyenda.Valid || idHojaLeyenda.Int64 != int64(idHoja) {
				return nil, fmt.Errorf("la leyenda de hoja no pertenece a la hoja del proceso")
			}
		default:
			return nil, fmt.Errorf("ámbito de leyenda inválido")
		}

		res, err := tx.Exec("INSERT INTO ruta_procesos_cronograma (id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?)", idProceso, fecha, idLeyenda, nota)
		if err == nil {
			id, err = res.LastInsertId()
		}
		return []rutaProcesosCapture{{"ruta_procesos_cronograma", "id = ?", []interface{}{id}}}, err
	})
	return id, err
}

func (a *App) EliminarCronogramaDia(id int) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	specs := []rutaProcesosCapture{{"ruta_procesos_cronograma", "id = ?", []interface{}{id}}}
	return a.withRutaProcesosMutation("crono-eliminar", specs, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		_, err := tx.Exec("DELETE FROM ruta_procesos_cronograma WHERE id = ?", id)
		return nil, err
	})
}

type RutaProcesosCronogramaInput struct {
	IDProceso int    `json:"id_proceso"`
	Fecha     string `json:"fecha"`
	IDLeyenda int    `json:"id_leyenda"`
	Nota      string `json:"nota"`
}

func (a *App) GuardarCronogramaDiasMulti(entradas []RutaProcesosCronogramaInput) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if len(entradas) == 0 {
		return fmt.Errorf("selecciona al menos un día")
	}
	for _, e := range entradas {
		if e.IDProceso == 0 || e.Fecha == "" || e.IDLeyenda == 0 {
			return fmt.Errorf("datos de cronograma incompletos")
		}
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	return a.withRutaProcesosMutation("crono-crear-multi", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		ids := make([]interface{}, 0, len(entradas))
		for _, e := range entradas {
			var count int
			err := tx.QueryRow("SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id_junta_proceso = ? AND fecha = ? AND id_leyenda = ?", e.IDProceso, e.Fecha, e.IDLeyenda).Scan(&count)
			if err != nil {
				return nil, err
			}
			if count > 0 {
				continue
			}
			res, err := tx.Exec("INSERT INTO ruta_procesos_cronograma (id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?)", e.IDProceso, e.Fecha, e.IDLeyenda, e.Nota)
			if err != nil {
				return nil, err
			}
			id, err := res.LastInsertId()
			if err != nil {
				return nil, err
			}
			ids = append(ids, id)
		}
		if len(ids) == 0 {
			return nil, nil
		}
		phs := make([]string, len(ids))
		for i := range ids {
			phs[i] = "?"
		}
		return []rutaProcesosCapture{{"ruta_procesos_cronograma", "id IN (" + strings.Join(phs, ",") + ")", ids}}, nil
	})
}

func (a *App) EliminarCronogramaDiasMulti(entradas []RutaProcesosCronogramaInput) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	if len(entradas) == 0 {
		return fmt.Errorf("selecciona al menos un día")
	}
	for _, e := range entradas {
		if e.IDProceso == 0 || e.Fecha == "" {
			return fmt.Errorf("datos de cronograma incompletos")
		}
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	return a.withRutaProcesosMutation("crono-eliminar-multi", nil, func(tx *sql.Tx) ([]rutaProcesosCapture, error) {
		var ids []interface{}
		for _, e := range entradas {
			rows, err := tx.Query("SELECT id FROM ruta_procesos_cronograma WHERE id_junta_proceso = ? AND fecha = ?", e.IDProceso, e.Fecha)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var id int
				if err := rows.Scan(&id); err == nil {
					ids = append(ids, id)
				}
			}
			if err := rows.Err(); err != nil {
				rows.Close()
				return nil, err
			}
			rows.Close()

			if _, err := tx.Exec("DELETE FROM ruta_procesos_cronograma WHERE id_junta_proceso = ? AND fecha = ?", e.IDProceso, e.Fecha); err != nil {
				return nil, err
			}
		}
		if len(ids) == 0 {
			return nil, nil
		}
		phs := make([]string, len(ids))
		for i := range ids {
			phs[i] = "?"
		}
		return []rutaProcesosCapture{{"ruta_procesos_cronograma", "id IN (" + strings.Join(phs, ",") + ")", ids}}, nil
	})
}

type rutaProcesosSnapshot struct {
	Hojas        []map[string]interface{} `json:"hojas"`
	Juntas       []map[string]interface{} `json:"juntas"`
	Semanas      []map[string]interface{} `json:"semanas"`
	Procesos     []map[string]interface{} `json:"procesos"`
	Cronograma   []map[string]interface{} `json:"cronograma"`
	Leyendas     []map[string]interface{} `json:"leyendas"`
	JuntaLeyenda []map[string]interface{} `json:"junta_leyenda"`
}

type rutaProcesosCapture struct {
	Table string
	Where string
	Args  []interface{}
}

type rutaProcesosQuerier interface {
	Query(query string, args ...interface{}) (*sql.Rows, error)
}

func captureRutaProcesos(queryer rutaProcesosQuerier, specs []rutaProcesosCapture) (*rutaProcesosSnapshot, error) {
	snapshot := &rutaProcesosSnapshot{}
	targets := map[string]*[]map[string]interface{}{
		"ruta_procesos_hoja":          &snapshot.Hojas,
		"ruta_procesos_junta":         &snapshot.Juntas,
		"ruta_procesos_junta_semana":  &snapshot.Semanas,
		"ruta_procesos_junta_proceso": &snapshot.Procesos,
		"ruta_procesos_cronograma":    &snapshot.Cronograma,
		"ruta_procesos_leyenda":       &snapshot.Leyendas,
		"ruta_procesos_junta_leyenda": &snapshot.JuntaLeyenda,
	}
	for _, spec := range specs {
		target, ok := targets[spec.Table]
		if !ok {
			return nil, fmt.Errorf("tabla de Ruta no soportada: %s", spec.Table)
		}
		query := "SELECT * FROM " + spec.Table
		if spec.Where != "" {
			query += " WHERE " + spec.Where
		}
		rows, err := queryer.Query(query, spec.Args...)
		if err != nil {
			return nil, err
		}
		cols, err := rows.Columns()
		if err != nil {
			rows.Close()
			return nil, err
		}
		for rows.Next() {
			values := make([]interface{}, len(cols))
			pointers := make([]interface{}, len(cols))
			for i := range values {
				pointers[i] = &values[i]
			}
			if err := rows.Scan(pointers...); err != nil {
				rows.Close()
				return nil, err
			}
			row := make(map[string]interface{}, len(cols))
			for i, col := range cols {
				if value, ok := values[i].([]byte); ok {
					row[col] = string(value)
				} else {
					row[col] = values[i]
				}
			}
			*target = append(*target, row)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	return snapshot, nil
}

func (a *App) withRutaProcesosMutation(action string, beforeSpecs []rutaProcesosCapture, mutate func(*sql.Tx) ([]rutaProcesosCapture, error)) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := captureRutaProcesos(tx, beforeSpecs)
	if err != nil {
		return err
	}
	afterSpecs, err := mutate(tx)
	if err != nil {
		return err
	}
	after, err := captureRutaProcesos(tx, afterSpecs)
	if err != nil {
		return err
	}
	if err := recordRutaProcesosHistoryTx(tx, action, before, after); err != nil {
		return err
	}
	return tx.Commit()
}

type rutaProcesosTableDelta struct {
	Keys []interface{}            `json:"keys"`
	Rows []map[string]interface{} `json:"rows"`
}

type rutaProcesosDeltaState struct {
	Version int                               `json:"version"`
	Tables  map[string]rutaProcesosTableDelta `json:"tables"`
}

func snapshotTables(s *rutaProcesosSnapshot) map[string][]map[string]interface{} {
	return map[string][]map[string]interface{}{
		"ruta_procesos_hoja":          s.Hojas,
		"ruta_procesos_junta":         s.Juntas,
		"ruta_procesos_junta_semana":  s.Semanas,
		"ruta_procesos_junta_proceso": s.Procesos,
		"ruta_procesos_cronograma":    s.Cronograma,
		"ruta_procesos_leyenda":       s.Leyendas,
		"ruta_procesos_junta_leyenda": s.JuntaLeyenda,
	}
}

func deltaRowKey(row map[string]interface{}) string {
	return fmt.Sprint(row["id"])
}

func buildRutaProcesosDelta(before, after *rutaProcesosSnapshot) (rutaProcesosDeltaState, rutaProcesosDeltaState) {
	beforeState := rutaProcesosDeltaState{Version: 1, Tables: map[string]rutaProcesosTableDelta{}}
	afterState := rutaProcesosDeltaState{Version: 1, Tables: map[string]rutaProcesosTableDelta{}}
	if before == nil || after == nil {
		return beforeState, afterState
	}
	for table, beforeRows := range snapshotTables(before) {
		afterRows := snapshotTables(after)[table]
		beforeByKey := make(map[string]map[string]interface{}, len(beforeRows))
		afterByKey := make(map[string]map[string]interface{}, len(afterRows))
		for _, row := range beforeRows {
			beforeByKey[deltaRowKey(row)] = row
		}
		for _, row := range afterRows {
			afterByKey[deltaRowKey(row)] = row
		}
		keys := make([]interface{}, 0)
		beforeTarget := make([]map[string]interface{}, 0)
		afterTarget := make([]map[string]interface{}, 0)
		for key, beforeRow := range beforeByKey {
			afterRow, exists := afterByKey[key]
			beforeJSON, _ := json.Marshal(beforeRow)
			afterJSON, _ := json.Marshal(afterRow)
			if !exists || string(beforeJSON) != string(afterJSON) {
				keys = append(keys, beforeRow["id"])
				beforeTarget = append(beforeTarget, beforeRow)
				if exists {
					afterTarget = append(afterTarget, afterRow)
				}
			}
		}
		for key, afterRow := range afterByKey {
			if _, exists := beforeByKey[key]; !exists {
				keys = append(keys, afterRow["id"])
				afterTarget = append(afterTarget, afterRow)
			}
		}
		if len(keys) > 0 {
			beforeState.Tables[table] = rutaProcesosTableDelta{Keys: keys, Rows: beforeTarget}
			afterState.Tables[table] = rutaProcesosTableDelta{Keys: keys, Rows: afterTarget}
		}
	}
	return beforeState, afterState
}

func (a *App) captureRutaProcesosSnapshot() (*rutaProcesosSnapshot, error) {
	return a.captureRutaProcesosTables(
		"ruta_procesos_hoja", "ruta_procesos_junta", "ruta_procesos_junta_semana",
		"ruta_procesos_junta_proceso", "ruta_procesos_cronograma",
		"ruta_procesos_leyenda", "ruta_procesos_junta_leyenda",
	)
}

func (a *App) captureRutaProcesosTables(tables ...string) (*rutaProcesosSnapshot, error) {
	specs := make([]rutaProcesosCapture, 0, len(tables))
	for _, table := range tables {
		specs = append(specs, rutaProcesosCapture{Table: table})
	}
	return captureRutaProcesos(a.db, specs)
}

type rutaProcesosExecer interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
}

func (a *App) restoreRutaProcesosSnapshot(s *rutaProcesosSnapshot) error {
	return a.restoreRutaProcesosSnapshotWith(a.db, s)
}

func (a *App) restoreRutaProcesosSnapshotWith(exec rutaProcesosExecer, s *rutaProcesosSnapshot) error {
	if s == nil {
		return nil
	}
	_, err := exec.Exec(`DELETE FROM ruta_procesos_junta_leyenda; DELETE FROM ruta_procesos_cronograma; DELETE FROM ruta_procesos_junta_proceso; DELETE FROM ruta_procesos_junta_semana; DELETE FROM ruta_procesos_junta; DELETE FROM ruta_procesos_leyenda; DELETE FROM ruta_procesos_hoja;`)
	if err != nil {
		return err
	}
	insert := func(table string, rows []map[string]interface{}) error {
		for _, r := range rows {
			cols := make([]string, 0, len(r))
			qs := make([]string, 0, len(r))
			args := make([]interface{}, 0, len(r))
			for k, v := range r {
				cols = append(cols, k)
				qs = append(qs, "?")
				args = append(args, v)
			}
			if len(cols) == 0 {
				continue
			}
			q := "INSERT OR REPLACE INTO " + table + " (" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(qs, ",") + ")"
			if _, err := exec.Exec(q, args...); err != nil {
				return err
			}
		}
		return nil
	}
	if err := insert("ruta_procesos_hoja", s.Hojas); err != nil {
		return err
	}
	if err := insert("ruta_procesos_junta", s.Juntas); err != nil {
		return err
	}
	if err := insert("ruta_procesos_junta_semana", s.Semanas); err != nil {
		return err
	}
	if err := insert("ruta_procesos_junta_proceso", s.Procesos); err != nil {
		return err
	}
	if err := insert("ruta_procesos_leyenda", s.Leyendas); err != nil {
		return err
	}
	if err := insert("ruta_procesos_cronograma", s.Cronograma); err != nil {
		return err
	}
	if err := insert("ruta_procesos_junta_leyenda", s.JuntaLeyenda); err != nil {
		return err
	}
	return nil
}

func applyRutaProcesosDelta(exec rutaProcesosExecer, state rutaProcesosDeltaState) error {
	if state.Version != 1 {
		return fmt.Errorf("versión de delta de Ruta no soportada: %d", state.Version)
	}
	deleteOrder := []string{
		"ruta_procesos_junta_leyenda", "ruta_procesos_cronograma",
		"ruta_procesos_junta_proceso", "ruta_procesos_junta_semana",
		"ruta_procesos_junta", "ruta_procesos_leyenda", "ruta_procesos_hoja",
	}
	insertOrder := []string{
		"ruta_procesos_hoja", "ruta_procesos_leyenda", "ruta_procesos_junta",
		"ruta_procesos_junta_semana", "ruta_procesos_junta_proceso",
		"ruta_procesos_cronograma", "ruta_procesos_junta_leyenda",
	}
	for _, table := range deleteOrder {
		delta, ok := state.Tables[table]
		if !ok || len(delta.Keys) == 0 {
			continue
		}
		retained := make(map[string]bool, len(delta.Rows))
		for _, row := range delta.Rows {
			retained[fmt.Sprint(row["id"])] = true
		}
		deleteKeys := make([]interface{}, 0, len(delta.Keys))
		for _, key := range delta.Keys {
			if !retained[fmt.Sprint(key)] {
				deleteKeys = append(deleteKeys, key)
			}
		}
		if len(deleteKeys) > 0 {
			placeholders := make([]string, len(deleteKeys))
			for i := range placeholders {
				placeholders[i] = "?"
			}
			if _, err := exec.Exec("DELETE FROM "+table+" WHERE id IN ("+strings.Join(placeholders, ",")+")", deleteKeys...); err != nil {
				return err
			}
		}
	}
	ordinalColumns := map[string]string{
		"ruta_procesos_junta":         "id_hoja",
		"ruta_procesos_junta_semana":  "id_junta",
		"ruta_procesos_junta_proceso": "id_junta",
	}
	// Move only retained delta rows below their scope's current range before
	// assigning final ordinals, so swaps and delete/renumber undo cannot collide.
	for _, table := range insertOrder {
		scopeColumn, ok := ordinalColumns[table]
		if !ok {
			continue
		}
		delta, ok := state.Tables[table]
		if !ok {
			continue
		}
		for _, row := range delta.Rows {
			query := "UPDATE " + table + " SET numero = (SELECT COALESCE(MIN(existing.numero), 0) - 1 FROM " + table + " AS existing WHERE existing." + scopeColumn + " = " + table + "." + scopeColumn + ") WHERE id = ?"
			if _, err := exec.Exec(query, row["id"]); err != nil {
				return err
			}
		}
	}
	for _, table := range insertOrder {
		delta, ok := state.Tables[table]
		if !ok {
			continue
		}
		for _, row := range delta.Rows {
			cols := make([]string, 0, len(row))
			args := make([]interface{}, 0, len(row))
			qs := make([]string, 0, len(row))
			sets := make([]string, 0, len(row))
			updateArgs := make([]interface{}, 0, len(row))
			for column, value := range row {
				cols = append(cols, column)
				args = append(args, value)
				qs = append(qs, "?")
				if column != "id" {
					sets = append(sets, column+" = ?")
					updateArgs = append(updateArgs, value)
				}
			}
			if len(cols) == 0 {
				continue
			}
			updateArgs = append(updateArgs, row["id"])
			result, err := exec.Exec("UPDATE "+table+" SET "+strings.Join(sets, ",")+" WHERE id = ?", updateArgs...)
			if err != nil {
				return err
			}
			affected, err := result.RowsAffected()
			if err != nil {
				return err
			}
			if affected == 0 {
				query := "INSERT INTO " + table + " (" + strings.Join(cols, ",") + ") VALUES (" + strings.Join(qs, ",") + ")"
				if _, err := exec.Exec(query, args...); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func decodeRutaProcesosState(raw string) (rutaProcesosDeltaState, *rutaProcesosSnapshot, error) {
	var delta rutaProcesosDeltaState
	if err := json.Unmarshal([]byte(raw), &delta); err == nil && delta.Version == 1 && delta.Tables != nil {
		return delta, nil, nil
	}
	var snapshot rutaProcesosSnapshot
	if err := json.Unmarshal([]byte(raw), &snapshot); err != nil {
		return rutaProcesosDeltaState{}, nil, err
	}
	return rutaProcesosDeltaState{}, &snapshot, nil
}

func recordRutaProcesosHistoryTx(tx *sql.Tx, action string, before, after *rutaProcesosSnapshot) error {
	beforeDelta, afterDelta := buildRutaProcesosDelta(before, after)
	if len(beforeDelta.Tables) == 0 && len(afterDelta.Tables) == 0 {
		return nil
	}
	b, err := json.Marshal(beforeDelta)
	if err != nil {
		return fmt.Errorf("serializando estado anterior de Ruta: %w", err)
	}
	af, err := json.Marshal(afterDelta)
	if err != nil {
		return fmt.Errorf("serializando estado posterior de Ruta: %w", err)
	}
	var cursor int
	if err := tx.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&cursor); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM ruta_procesos_historico WHERE id > ?`, cursor); err != nil {
		return err
	}
	result, err := tx.Exec(`INSERT INTO ruta_procesos_historico(action,before_state,after_state) VALUES (?,?,?)`, action, string(b), string(af))
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE ruta_procesos_historico_cursor SET pos = ? WHERE id = 1`, id); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM ruta_procesos_historico WHERE id NOT IN (SELECT id FROM ruta_procesos_historico ORDER BY id DESC LIMIT ?)`, maxRutaProcesosHistory); err != nil {
		return err
	}
	return nil
}

func (a *App) UndoRutaProcesos() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pos int
	if err := tx.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&pos); err != nil {
		return err
	}
	if pos <= 0 {
		return fmt.Errorf("no hay acciones para deshacer")
	}
	var id, previousID int
	var beforeJSON string
	if err := tx.QueryRow(`SELECT id, before_state FROM ruta_procesos_historico WHERE id = ?`, pos).Scan(&id, &beforeJSON); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM ruta_procesos_historico WHERE id < ?`, id).Scan(&previousID); err != nil {
		return err
	}
	delta, snapshot, err := decodeRutaProcesosState(beforeJSON)
	if err != nil {
		return err
	}
	if snapshot != nil {
		err = a.restoreRutaProcesosSnapshotWith(tx, snapshot)
	} else {
		err = applyRutaProcesosDelta(tx, delta)
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE ruta_procesos_historico_cursor SET pos = ? WHERE id = 1`, previousID); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) RedoRutaProcesos() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay BD abierta")
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var pos, nextID int
	if err := tx.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&pos); err != nil {
		return err
	}
	if err := tx.QueryRow(`SELECT COALESCE(MIN(id),0) FROM ruta_procesos_historico WHERE id > ?`, pos).Scan(&nextID); err != nil {
		return err
	}
	if nextID == 0 {
		return fmt.Errorf("no hay acciones para rehacer")
	}
	var afterJSON string
	if err := tx.QueryRow(`SELECT after_state FROM ruta_procesos_historico WHERE id = ?`, nextID).Scan(&afterJSON); err != nil {
		return err
	}
	delta, snapshot, err := decodeRutaProcesosState(afterJSON)
	if err != nil {
		return err
	}
	if snapshot != nil {
		err = a.restoreRutaProcesosSnapshotWith(tx, snapshot)
	} else {
		err = applyRutaProcesosDelta(tx, delta)
	}
	if err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE ruta_procesos_historico_cursor SET pos = ? WHERE id = 1`, nextID); err != nil {
		return err
	}
	return tx.Commit()
}

func (a *App) EstadoRutaProcesos() (bool, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return false, false
	}
	var pos, canUndo, canRedo int
	if err := a.db.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&pos); err != nil {
		return false, false
	}
	if err := a.db.QueryRow(`SELECT
		EXISTS(SELECT 1 FROM ruta_procesos_historico WHERE id = ?),
		EXISTS(SELECT 1 FROM ruta_procesos_historico WHERE id > ?)`, pos, pos).Scan(&canUndo, &canRedo); err != nil {
		return false, false
	}
	return canUndo == 1, canRedo == 1
}

func (a *App) RutaProcesosHistoryLabel(redo bool) string {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.db == nil {
		return ""
	}
	var pos int
	if a.db.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&pos) != nil {
		return ""
	}
	operator := "="
	order := "DESC"
	if redo {
		operator = ">"
		order = "ASC"
	}
	var label string
	query := `SELECT action FROM ruta_procesos_historico WHERE id ` + operator + ` ? ORDER BY id ` + order + ` LIMIT 1`
	_ = a.db.QueryRow(query, pos).Scan(&label)
	return historyDescription(label)
}

type CatalogoItem struct {
	ID            int    `json:"id"`
	Nombre        string `json:"nombre"`
	IDGerencia    int    `json:"id_gerencia,omitempty"`
	Modulo        string `json:"modulo,omitempty"`
	Visualizacion string `json:"visualizacion,omitempty"`
}

func (a *App) ObtenerCatalogos() (map[string][]CatalogoItem, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db == nil {
		return nil, fmt.Errorf("no hay base de datos abierta")
	}

	if a.catalogs != nil {
		return cloneCatalogos(a.catalogs), nil
	}
	// Mecanismo de hojas: cada valor de catálogo pertenece a una o más hojas;
	// el listado queda restringido a la hoja activa.
	tieneHojas, err := tablaExiste(a.db, "cat_hojas")
	if err != nil {
		return nil, err
	}
	var hojaActiva int64
	if tieneHojas {
		if err := a.db.QueryRow(`SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1`).Scan(&hojaActiva); err != nil && err != sql.ErrNoRows {
			return nil, err
		}
	}
	result := make(map[string][]CatalogoItem)
	for key, table := range catalogosValidos {
		cols := "c.id, c.nombre"
		var extraCol string
		if key == "superintendencia" {
			cols = "c.id, c.nombre, c.id_gerencia"
			extraCol = "id_gerencia"
		}
		if key == "documento" {
			cols = "c.id, c.nombre, c.modulo"
			extraCol = "modulo"
		}
		if key == "estatus_detalle" {
			// La columna visualizacion existe desde la migración 016; en BDs
			// previas (p. ej. tests sin migrar) se omite el campo.
			if existe, err := columnaExiste(a.db, table, "visualizacion"); err == nil && existe {
				cols = "c.id, c.nombre, c.visualizacion"
				extraCol = "visualizacion"
			}
		}
		query := "SELECT " + cols + " FROM " + table + " c ORDER BY c.nombre"
		args := []interface{}{}
		if tieneHojas && hojaActiva > 0 {
			// LEFT JOIN: además de los valores de la hoja activa se incluyen
			// los valores SIN NINGUNA pertenencia (legacy/importados por
			// importar_datos.py); los que solo pertenecen a otra hoja
			// quedan ocultos.
			query = "SELECT " + cols + " FROM " + table + " c LEFT JOIN cat_hojas ch ON ch.tabla = '" + table + "' AND ch.id_valor = c.id AND ch.id_hoja = ? WHERE ch.tabla IS NOT NULL OR NOT EXISTS (SELECT 1 FROM cat_hojas WHERE tabla = '" + table + "' AND id_valor = c.id) ORDER BY c.nombre"
			args = append(args, hojaActiva)
		}
		rows, err := a.db.Query(query, args...)
		if err != nil {
			return nil, err
		}

		var items []CatalogoItem
		var loopErr error
		for rows.Next() {
			var item CatalogoItem
			var extraVal sql.NullInt64
			var moduloVal sql.NullString
			scanArgs := []interface{}{&item.ID, &item.Nombre}
			if extraCol == "id_gerencia" {
				scanArgs = append(scanArgs, &extraVal)
			}
			if extraCol == "modulo" || extraCol == "visualizacion" {
				scanArgs = append(scanArgs, &moduloVal)
			}
			if err := rows.Scan(scanArgs...); err != nil {
				loopErr = err
				break
			}
			if extraCol != "" && extraVal.Valid {
				item.IDGerencia = int(extraVal.Int64)
			}
			if extraCol == "modulo" && moduloVal.Valid {
				item.Modulo = moduloVal.String
			}
			if extraCol == "visualizacion" && moduloVal.Valid {
				item.Visualizacion = moduloVal.String
			}
			items = append(items, item)
		}
		rows.Close()
		if loopErr != nil {
			return nil, loopErr
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("ObtenerCatalogos: iteración %s: %w", key, err)
		}
		result[key] = items
	}
	a.catalogs = result
	return cloneCatalogos(result), nil
}

func cloneCatalogos(source map[string][]CatalogoItem) map[string][]CatalogoItem {
	clone := make(map[string][]CatalogoItem, len(source))
	for key, items := range source {
		clone[key] = append([]CatalogoItem(nil), items...)
	}
	return clone
}

func (a *App) OptimizarBD() error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede optimizar sin backup: %w", err)
	}
	_, err := a.exec(queryVacuum)
	return err
}

func (a *App) GuardarNuevoCatalogo(tabla, nombre string, extra map[string]interface{}) (int64, error) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.db == nil {
		return 0, fmt.Errorf("no hay base de datos abierta")
	}

	if err := validateCatalogMutation(tabla, nombre); err != nil {
		return 0, err
	}
	if err := validateCatalogScope(extra); err != nil {
		return 0, err
	}
	if tabla == "cat_superintendencia" && extraString(extra, "col") == "id_gerencia" {
		if err := validateSuperintendenciaGerencia(a.db, extra); err != nil {
			return 0, err
		}
	}
	if tabla == "cat_documento" {
		col, colOK := extra["col"].(string)
		value, valueOK := extra["val"].(string)
		if !colOK || col != "modulo" || !valueOK || strings.TrimSpace(value) == "" {
			return 0, fmt.Errorf("cat_documento requiere extra_col=modulo válido")
		}
		scope, _ := extra["scope"].(string)
		requested := strings.TrimSpace(value)
		if scope == "" {
			scope = moduloDefault
		}
		if requested != "global" && requested != scope {
			return 0, fmt.Errorf("el documento no pertenece al modulo solicitado")
		}
	}

	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}

	cols := []string{"nombre"}
	args := []interface{}{strings.TrimSpace(nombre)}
	placeholders := []string{"?"}

	if v, ok := extra["col"]; ok && v != "" {
		colName, isStr := v.(string)
		if !isStr || !columnasExtraValidas[colName] {
			return 0, fmt.Errorf("columna extra no válida: %v", v)
		}
		if colName == "id_gerencia" && tabla != "cat_superintendencia" || colName == "modulo" && tabla != "cat_documento" {
			return 0, fmt.Errorf("la columna %s no pertenece a %s", colName, tabla)
		}
		if val, ok2 := extra["val"]; ok2 && val != nil {
			if colName == "modulo" {
				modulo, valid := val.(string)
				if !valid || modulo == "" {
					return 0, fmt.Errorf("modulo invalido")
				}
				if modulo != "global" {
					_, valid = Modulos[modulo]
				}
				if !valid {
					return 0, fmt.Errorf("modulo invalido")
				}
			}
			cols = append(cols, colName)
			args = append(args, val)
			placeholders = append(placeholders, "?")
		}
	}

	// Visualización de estatus: solo aplica a cat_estatus_detalle.
	if vis, ok := extra["visualizacion"]; ok {
		visStr, isStr := vis.(string)
		if !isStr || (visStr != "" && visStr != "pendiente" && visStr != "firmado") {
			return 0, fmt.Errorf("visualizacion invalida")
		}
		if tabla != "cat_estatus_detalle" {
			return 0, fmt.Errorf("la visualizacion solo aplica a cat_estatus_detalle")
		}
		if visStr != "" {
			cols = append(cols, "visualizacion")
			args = append(args, visStr)
			placeholders = append(placeholders, "?")
		}
	}

	q := `INSERT INTO ` + tabla + ` (` + strings.Join(cols, ", ") +
		`) VALUES (` + strings.Join(placeholders, ", ") + `)`
	tx, err := a.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if duplicado, err := catalogoNombreDuplicadoTx(tx, tabla, 0, strings.TrimSpace(nombre), extra); err != nil {
		return 0, err
	} else if duplicado {
		return 0, errCatalogoDuplicado(tabla, strings.TrimSpace(nombre))
	}
	res, err := tx.Exec(q, args...)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return 0, errCatalogoDuplicado(tabla, strings.TrimSpace(nombre))
		}
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	// Pertenencia a la hoja activa (mecanismo de hojas).
	existeHoja, err := tablaExiste(tx, "cat_hojas")
	if err != nil {
		return 0, err
	}
	if existeHoja {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO cat_hojas (tabla, id_valor, id_hoja)
			VALUES (?, ?, (SELECT id FROM bd_hojas WHERE activo = 1))`, tabla, id); err != nil {
			return 0, err
		}
	}
	afterRow, err := catalogRowTx(tx, tabla, id)
	if err != nil {
		return 0, err
	}
	if err := recordCatalogMutationTx(tx, catalogScope(extra), "catalog-create", tabla, id, nil, afterRow); err != nil {
		return 0, err
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	a.catalogs = nil
	return id, nil
}

func (a *App) ActualizarCatalogo(tabla string, id int64, nombre string, extras ...map[string]interface{}) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	if err := validateCatalogMutation(tabla, nombre); err != nil {
		return err
	}
	if err := a.crearBackup(); err != nil {
		log.Printf("Backup falló: %v", err)
	}
	var extra map[string]interface{}
	if len(extras) > 0 {
		extra = extras[0]
	}
	if err := validateCatalogScope(extra); err != nil {
		return err
	}
	if tabla == "cat_superintendencia" && extraString(extra, "col") == "id_gerencia" {
		if err := validateSuperintendenciaGerencia(a.db, extra); err != nil {
			return err
		}
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if duplicado, err := catalogoNombreDuplicadoTx(tx, tabla, id, strings.TrimSpace(nombre), extra); err != nil {
		return err
	} else if duplicado {
		return errCatalogoDuplicado(tabla, strings.TrimSpace(nombre))
	}
	before, err := catalogRowTx(tx, tabla, id)
	if err != nil {
		return err
	}
	if tabla == "cat_superintendencia" && extraString(extra, "col") == "id_gerencia" {
		newGerencia, err := strconv.ParseInt(strings.TrimSpace(extraString(extra, "val")), 10, 64)
		if err != nil {
			return fmt.Errorf("id_gerencia invalido")
		}
		oldGerencia, ok := catalogInt64(before, "id_gerencia")
		if !ok {
			return fmt.Errorf("id_gerencia invalido")
		}
		if err := rejectReferencedSuperintendenciaReparenting(tx, id, oldGerencia, newGerencia); err != nil {
			return err
		}
	}
	if tabla == "cat_documento" {
		scope, _ := extra["scope"].(string)
		if scope == "" {
			scope = moduloDefault
		}
		if rowModulo, ok := catalogModulo(before); !ok || (scope == "global" && rowModulo != "global") || (scope != "global" && rowModulo != "global" && scope != rowModulo) {
			return fmt.Errorf("no autorizado para el modulo del documento")
		}
	}
	sets := []string{"nombre = ?"}
	args := []interface{}{strings.TrimSpace(nombre)}
	if extra != nil {
		if raw, ok := extra["col"]; ok && raw != "" {
			column, ok := raw.(string)
			if !ok || !columnasExtraValidas[column] {
				return fmt.Errorf("columna extra no válida: %v", raw)
			}
			if column == "id_gerencia" && tabla != "cat_superintendencia" || column == "modulo" && tabla != "cat_documento" {
				return fmt.Errorf("la columna %s no pertenece a %s", column, tabla)
			}
			if column == "modulo" {
				modulo, valid := extra["val"].(string)
				if !valid || modulo == "" {
					return fmt.Errorf("modulo invalido")
				}
				if modulo != "global" {
					_, valid = Modulos[modulo]
				}
				if !valid {
					return fmt.Errorf("modulo invalido")
				}
				if tabla == "cat_documento" {
					if current, ok := catalogModulo(before); !ok || modulo != current {
						return fmt.Errorf("no se puede reasignar el documento a otro modulo")
					}
				}
			}
			sets = append(sets, column+" = ?")
			args = append(args, extra["val"])
		}
	}
	// Visualización de estatus: solo aplica a cat_estatus_detalle.
	if vis, ok := extra["visualizacion"]; ok {
		visStr, isStr := vis.(string)
		if !isStr || (visStr != "" && visStr != "pendiente" && visStr != "firmado") {
			return fmt.Errorf("visualizacion invalida")
		}
		if tabla != "cat_estatus_detalle" {
			return fmt.Errorf("la visualizacion solo aplica a cat_estatus_detalle")
		}
		sets = append(sets, "visualizacion = ?")
		args = append(args, visStr)
	}
	args = append(args, id)
	result, err := tx.Exec("UPDATE "+tabla+" SET "+strings.Join(sets, ", ")+" WHERE id = ?", args...)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return errCatalogoDuplicado(tabla, strings.TrimSpace(nombre))
		}
		return err
	}
	if affected, err := result.RowsAffected(); err != nil || affected != 1 {
		if err != nil {
			return err
		}
		return fmt.Errorf("valor de catálogo %d no encontrado", id)
	}
	after, err := catalogRowTx(tx, tabla, id)
	if err != nil {
		return err
	}
	if err := recordCatalogMutationTx(tx, catalogScope(extra), "catalog-update", tabla, id, before, after); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.catalogs = nil
	return nil
}

// EliminarCatalogo quita el valor del catálogo sin tocar los registros de los
// módulos que lo referencian (falla si está en uso).
func (a *App) EliminarCatalogo(tabla string, id int64, modulo ...string) error {
	return a.eliminarCatalogo(tabla, id, false, modulo...)
}

// EliminarCatalogoConRegistros elimina además los registros de la hoja activa
// que usan el valor del catálogo en las tablas de módulo correspondientes.
func (a *App) EliminarCatalogoConRegistros(tabla string, id int64, modulo ...string) error {
	return a.eliminarCatalogo(tabla, id, true, modulo...)
}

// columnasIDPorCatalogo mapea cada tabla de catálogo a las columnas de las
// tablas de módulo que la referencian (p. ej. cat_responsables aparece como
// id_emisor e id_receptor).
var columnasIDPorCatalogo = map[string][]string{
	"cat_gerencia":          {"id_gerencia"},
	"cat_superintendencia":  {"id_superintendencia"},
	"cat_plan_contratacion": {"id_plan"},
	"cat_modalidad":         {"id_modalidad"},
	"cat_art":               {"id_art"},
	"cat_tipo_contrato":     {"id_tipo_contrato"},
	"cat_estatus_detalle":   {"id_estatus"},
	"cat_resultado_proceso": {"id_resultado"},
	"cat_empresas":          {"id_empresa"},
	"cat_responsables":      {"id_emisor", "id_receptor"},
}

func (a *App) eliminarCatalogo(tabla string, id int64, conRegistros bool, modulo ...string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	if err := validateCatalogMutation(tabla, "valor"); err != nil {
		return err
	}
	if err := a.crearBackupForzado(); err != nil {
		return fmt.Errorf("no se puede eliminar sin backup: %w", err)
	}
	// La hoja activa se resuelve antes de la tx (bd_hojas no se modifica aquí).
	idHoja, err := a.hojaActiva()
	if err != nil {
		return err
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	before, err := catalogRowTx(tx, tabla, id)
	if err != nil {
		return err
	}
	scope := moduloDefault
	if len(modulo) > 0 && modulo[0] != "" {
		scope = modulo[0]
	}
	if scope != "global" {
		if _, ok := Modulos[scope]; !ok {
			return fmt.Errorf("modulo invalido")
		}
	}
	if tabla == "cat_documento" {
		if rowModulo, ok := catalogModulo(before); !ok || (scope == "global" && rowModulo != "global") || (scope != "global" && rowModulo != "global" && scope != rowModulo) {
			return fmt.Errorf("no autorizado para el modulo del documento")
		}
	}
	// Mecanismo de hojas: primero se quita la pertenencia a la hoja activa.
	// El valor solo se borra físicamente cuando ya no pertenece a ninguna hoja.
	existeHoja, err := tablaExiste(tx, "cat_hojas")
	if err != nil {
		return err
	}
	if existeHoja {
		if _, err := tx.Exec(`DELETE FROM cat_hojas WHERE tabla = ? AND id_valor = ? AND id_hoja = (SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1)`, tabla, id); err != nil {
			return fmt.Errorf("quitando la pertenencia del valor de catálogo: %w", err)
		}
	}
	// Con con_registros se borran los registros de la hoja activa de las tablas
	// de módulo que tienen la columna id_<catálogo> (mapeo genérico por módulo).
	if conRegistros && idHoja > 0 {
		for _, idCol := range columnasIDPorCatalogo[tabla] {
			for _, cfg := range Modulos {
				tableCols, err := columnasDeTabla(tx, cfg.Tabla)
				if err != nil {
					return err
				}
				if !tableCols[idCol] || !tableCols["id_hoja"] {
					continue
				}
				if _, err := tx.Exec(`DELETE FROM `+cfg.Tabla+` WHERE `+idCol+` = ? AND id_hoja = ?`, id, idHoja); err != nil {
					return fmt.Errorf("borrando registros de %s: %w", cfg.Nombre, err)
				}
			}
		}
	}
	if existeHoja {
		var resto int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE tabla = ? AND id_valor = ?`, tabla, id).Scan(&resto); err != nil {
			return err
		}
		if resto > 0 {
			// El valor sigue perteneciendo a otra hoja: solo se quita la
			// pertenencia (y se dejan intactos los registros de otras hojas).
			if err := recordCatalogMutationTx(tx, "module:"+scope, "catalog-delete", tabla, id, before, nil); err != nil {
				return err
			}
			if err := tx.Commit(); err != nil {
				return err
			}
			a.catalogs = nil
			return nil
		}
	}
	if conRegistros {
		// Los registros de OTRAS hojas que referencian el valor impiden su
		// borrado físico (FK); se avisa antes de tocar el catálogo.
		for _, idCol := range columnasIDPorCatalogo[tabla] {
			for _, cfg := range Modulos {
				tableCols, err := columnasDeTabla(tx, cfg.Tabla)
				if err != nil {
					return err
				}
				if !tableCols[idCol] {
					continue
				}
				var usado int
				if tableCols["id_hoja"] {
					err = tx.QueryRow(`SELECT COUNT(*) FROM `+cfg.Tabla+` WHERE `+idCol+` = ? AND COALESCE(id_hoja, 0) != ?`, id, idHoja).Scan(&usado)
				} else {
					err = tx.QueryRow(`SELECT COUNT(*) FROM `+cfg.Tabla+` WHERE `+idCol+` = ?`, id).Scan(&usado)
				}
				if err != nil {
					return err
				}
				if usado > 0 {
					return fmt.Errorf("el valor sigue en uso en registros de otras hojas del módulo %s", cfg.Nombre)
				}
			}
		}
	}
	if _, err := tx.Exec("DELETE FROM "+tabla+" WHERE id = ?", id); err != nil {
		return fmt.Errorf("el valor de catálogo está siendo utilizado y no puede eliminarse: %w", err)
	}
	if err := recordCatalogMutationTx(tx, "module:"+scope, "catalog-delete", tabla, id, before, nil); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	a.catalogs = nil
	return nil
}

// estatusActualRegistro devuelve el id_estatus actual de un registro de módulo
// (0 si el registro no existe o no tiene estatus). El llamador debe mantener
// a.mu (RLock o Lock) y a.db no nil.
func (a *App) estatusActualRegistro(cfg ModuloConfig, id int64) (int64, error) {
	var est sql.NullInt64
	if err := a.db.QueryRow(`SELECT id_estatus FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, id).Scan(&est); err != nil {
		return 0, err
	}
	return est.Int64, nil
}

// estatusOcultoEnFormulario devuelve true si el estatus no se ofrece como
// opción en el select del formulario (PENDIENTE/FIRMADO) y debe preservarse
// al editar. El llamador debe mantener a.mu (RLock o Lock) y a.db no nil.
func (a *App) estatusOcultoEnFormulario(idEstatus int64) (bool, error) {
	var nombre string
	if err := a.db.QueryRow(`SELECT nombre FROM cat_estatus_detalle WHERE id = ?`, idEstatus).Scan(&nombre); err != nil {
		return false, err
	}
	return nombre == "PENDIENTE" || nombre == "FIRMADO", nil
}

func validateCatalogMutation(table, name string) error {
	valid := false
	for _, candidate := range catalogosValidos {
		if candidate == table {
			valid = true
			break
		}
	}
	if !valid {
		return fmt.Errorf("tabla de catálogo no válida: %s", table)
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("nombre de catálogo requerido")
	}
	return nil
}

// errCatalogoDuplicado construye el error de validación legible cuando el
// nombre que se intenta guardar ya existe en el catálogo.
func errCatalogoDuplicado(tabla, nombre string) error {
	etiqueta := etiquetasCatalogos[tabla]
	if etiqueta == "" {
		etiqueta = tabla
	}
	return &validacionError{msg: fmt.Sprintf("Ya existe un valor con el nombre '%s' en el catálogo de %s. Usa un nombre distinto.", nombre, etiqueta)}
}

// moduloCatalogoGuardado devuelve el valor que tendrá la columna modulo de
// cat_documento al guardar (el default de la tabla es 'global').
func moduloCatalogoGuardado(extra map[string]interface{}) string {
	if col, _ := extra["col"].(string); col == "modulo" {
		if val, ok := extra["val"].(string); ok && strings.TrimSpace(val) != "" {
			return strings.TrimSpace(val)
		}
	}
	return "global"
}

// catalogoNombreDuplicadoTx reporta si ya existe otro valor (id distinto) con
// el mismo nombre en el catálogo. cat_documento tiene UNIQUE(nombre, modulo),
// por lo que la comparación incluye el módulo que se va a guardar.
func catalogoNombreDuplicadoTx(tx *sql.Tx, tabla string, id int64, nombre string, extra map[string]interface{}) (bool, error) {
	q := `SELECT COUNT(*) FROM ` + tabla + ` WHERE nombre = ? AND id != ?`
	args := []interface{}{nombre, id}
	if tabla == "cat_documento" {
		q += ` AND modulo = ?`
		args = append(args, moduloCatalogoGuardado(extra))
	}
	var n int
	if err := tx.QueryRow(q, args...).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

func catalogScope(extra map[string]interface{}) string {
	modulo, _ := extra["scope"].(string)
	if modulo != "global" {
		if _, ok := Modulos[modulo]; !ok {
			modulo = moduloDefault
		}
	}
	if modulo == "" {
		modulo = moduloDefault
	}
	return "module:" + modulo
}

func validateCatalogScope(extra map[string]interface{}) error {
	if extra == nil {
		return nil
	}
	if raw, ok := extra["scope"]; ok {
		modulo, valid := raw.(string)
		if !valid || modulo == "" {
			return fmt.Errorf("modulo invalido")
		}
		if modulo != "global" {
			_, valid = Modulos[modulo]
		}
		if !valid {
			return fmt.Errorf("modulo invalido")
		}
	}
	return nil
}

func extraString(extra map[string]interface{}, key string) string {
	value, _ := extra[key].(string)
	return value
}

func validateSuperintendenciaGerencia(db *sql.DB, extra map[string]interface{}) error {
	gerencia, ok := extra["val"].(string)
	if !ok || strings.TrimSpace(gerencia) == "" {
		return fmt.Errorf("id_gerencia invalido")
	}
	id, err := strconv.ParseInt(strings.TrimSpace(gerencia), 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("id_gerencia invalido")
	}
	var exists int
	if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM cat_gerencia WHERE id = ?)`, id).Scan(&exists); err != nil {
		return err
	}
	if exists == 0 {
		return fmt.Errorf("la gerencia %d no existe", id)
	}
	return nil
}

func rejectReferencedSuperintendenciaReparenting(tx *sql.Tx, superintendenciaID, oldGerencia, newGerencia int64) error {
	if oldGerencia == newGerencia {
		return nil
	}
	for _, cfg := range Modulos {
		if !containsString(cfg.Columnas, "id_superintendencia") {
			continue
		}
		var referenced int
		if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM "+cfg.Tabla+" WHERE id_superintendencia = ?)", superintendenciaID).Scan(&referenced); err != nil {
			return err
		}
		if referenced != 0 {
			return fmt.Errorf("no se puede cambiar la gerencia de la superintendencia %d: está referenciada por el módulo %s", superintendenciaID, cfg.Nombre)
		}
	}
	return nil
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func catalogInt64(row Row, column string) (int64, bool) {
	value, ok := row[column]
	if !ok || value == nil {
		return 0, false
	}
	switch value := value.(type) {
	case int64:
		return value, true
	case int:
		return int64(value), true
	case []byte:
		parsed, err := strconv.ParseInt(string(value), 10, 64)
		return parsed, err == nil
	default:
		parsed, err := strconv.ParseInt(fmt.Sprint(value), 10, 64)
		return parsed, err == nil
	}
}

func catalogModulo(row Row) (string, bool) {
	value, ok := row["modulo"]
	if !ok || value == nil {
		return "", false
	}
	modulo, ok := value.(string)
	return modulo, ok && modulo != ""
}

func catalogRowTx(tx *sql.Tx, table string, id int64) (Row, error) {
	rows, err := tx.Query("SELECT * FROM "+table+" WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	if !rows.Next() {
		return nil, fmt.Errorf("valor de catálogo %d no encontrado", id)
	}
	values := make([]interface{}, len(columns))
	pointers := make([]interface{}, len(columns))
	for i := range values {
		pointers[i] = &values[i]
	}
	if err := rows.Scan(pointers...); err != nil {
		return nil, err
	}
	row := make(Row, len(columns))
	for i, column := range columns {
		if value, ok := values[i].([]byte); ok {
			row[column] = string(value)
		} else {
			row[column] = values[i]
		}
	}
	return row, nil
}

func recordCatalogMutationTx(tx *sql.Tx, scope, action, table string, id int64, beforeRow, afterRow Row) error {
	before, err := json.Marshal(catalogUndoState{Table: table, ID: id, Row: beforeRow})
	if err != nil {
		return err
	}
	after, err := json.Marshal(catalogUndoState{Table: table, ID: id, Row: afterRow})
	if err != nil {
		return err
	}
	return recordUndoEntryTx(tx, scope, action, "catalog", id, string(before), string(after))
}
