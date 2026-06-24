package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"math"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

//go:embed all:web/static
var frontendFS embed.FS

//go:embed web/templates/*
var templateFS embed.FS

type TemplateHandler struct {
	app    *App
	tmpl   *template.Template
	static http.Handler
	manual *manualRenderer
}

func (h *TemplateHandler) renderTemplate(w http.ResponseWriter, tmplName string, data interface{}) {
	var buf bytes.Buffer
	if err := h.tmpl.ExecuteTemplate(&buf, tmplName, data); err != nil {
		log.Printf("render error for %s: %v", tmplName, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	buf.WriteTo(w)
}

func NewTemplateHandler(app *App) (*TemplateHandler, error) {
	funcMap := template.FuncMap{
		"add":             func(a, b int) int { return a + b },
		"sub":             func(a, b int) int { return a - b },
		"seq":             seq,
		"seqFromTo":       seqFromTo,
		"pagRange":        pagRange,
		"dict":            dict,
		"rowGet":          rowGet,
		"rowGetStr":       rowGetStr,
		"rowGetNum":       rowGetNum,
		"estatusClass":    estatusClass,
		"estatusBadge":    estatusBadge,
		"etiquetaEstatus": etiquetaEstatus,
		"formatNum":       formatNumGo,
		"jsonEncode":      jsonEncode,
		"hasDB":           func() bool { app.mu.RLock(); defer app.mu.RUnlock(); return app.db != nil },
		"truncate":        truncate,
		"isSelected":      isSelected,
		"default":         defaultVal,
		"fechaEsp": func(s string) string {
			t, err := time.Parse("2006-01-02", s)
			if err != nil {
				return s
			}
			return t.Format("02/01/2006")
		},
		"excelOrder": func(modulo, col string) int {
			cfg, ok := Modulos[modulo]
			if !ok {
				return 999
			}
			viewAlias := map[string]string{
				"id_gerencia": "gerencia", "id_superintendencia": "superintendencia",
				"id_emisor": "emisor", "id_documento": "documentos",
				"id_receptor": "receptor", "id_estatus": "estatus_detalle",
				"id_plan": "plan_contrataciones", "id_modalidad": "modalidad_contratacion",
				"id_art": "art", "id_tipo_contrato": "tipo_contrato",
				"id_resultado": "resultados_proceso", "id_empresa": "empresa_adjudicada",
			}
			if alias, ok := viewAlias[col]; ok {
				col = alias
			}
			for i, c := range cfg.OrdenExcel {
				if c == col {
					return i + 1
				}
			}
			return 999
		},
	}

	tmpl, err := template.New("").Funcs(funcMap).ParseFS(templateFS, "web/templates/*.html")
	if err != nil {
		return nil, err
	}

	subFS, err := fs.Sub(frontendFS, "web/static")
	if err != nil {
		return nil, err
	}
	manual, err := newManualRenderer()
	if err != nil {
		return nil, err
	}

	return &TemplateHandler{
		app:    app,
		tmpl:   tmpl,
		static: http.FileServer(http.FS(subFS)),
		manual: manual,
	}, nil
}

const moduloDefault = "expedientes"

func modulosSinQueries() map[string]ModuloConfig {
	return Modulos
}

func moduloDesdeRequest(r *http.Request) (string, ModuloConfig, bool) {
	modulo := r.URL.Query().Get("modulo")
	if modulo == "" {
		modulo = moduloDefault
	}
	cfg, ok := Modulos[modulo]
	return modulo, cfg, ok
}

func clampCurrentPage(current, total int) int {
	if current < 1 {
		return 1
	}
	if total > 0 && current > total {
		return total
	}
	return current
}

// --- Funciones helper para templates ---

func seq(n int) []int {
	s := make([]int, n)
	for i := range s {
		s[i] = i + 1
	}
	return s
}

func seqFromTo(from, to int) []int {
	if to < from {
		return nil
	}
	s := make([]int, to-from+1)
	for i := range s {
		s[i] = from + i
	}
	return s
}

// pagRange devuelve una ventana de números de página alrededor de `cur`.
// window es el número de páginas a mostrar a cada lado de la página actual.
func pagRange(cur, total, window int) []int {
	if total <= 1 {
		return nil
	}
	start := cur - window
	if start < 1 {
		start = 1
	}
	end := cur + window
	if end > total {
		end = total
	}
	result := make([]int, 0, end-start+1)
	for i := start; i <= end; i++ {
		result = append(result, i)
	}
	return result
}

func dict(values ...interface{}) map[string]interface{} {
	d := make(map[string]interface{})
	for i := 0; i+1 < len(values); i += 2 {
		if key, ok := values[i].(string); ok {
			d[key] = values[i+1]
		}
	}
	return d
}

func rowGet(r Row, key string) interface{} {
	if r == nil {
		return nil
	}
	return r[key]
}

func rowGetStr(r Row, key string) string {
	if r == nil {
		return ""
	}
	v, ok := r[key]
	if !ok || v == nil {
		return ""
	}
	return fmt.Sprintf("%v", v)
}

func rowGetNum(r Row, key string) float64 {
	if r == nil {
		return 0
	}
	v, ok := r[key]
	if !ok || v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return n
	case int64:
		return float64(n)
	case int:
		return float64(n)
	case string:
		f, err := strconv.ParseFloat(n, 64)
		if err != nil {
			log.Printf("toFloat64: error parsing %q: %v", n, err)
		}
		return f
	}
	return 0
}

func estatusClass(estatus string) string {
	if estatus == "" {
		return "bg-yellow-500/20 text-yellow-400"
	}
	switch strings.ToUpper(estatus) {
	case "FIRMADO":
		return "bg-emerald-500/20 text-emerald-400"
	case "PENDIENTE":
		return "bg-yellow-500/20 text-yellow-400"
	case "DEVUELTO PARA CORRECCIÓN", "DEVUELTO SIN FIRMA":
		return "bg-yellow-500/20 text-yellow-400"
	default:
		return "bg-gray-500/20 text-gray-400"
	}
}

// estatusVisualizacion busca en el catálogo estatus_detalle la visualización
// ('pendiente'/'firmado') del estatus por nombre; devuelve "" si no está.
func estatusVisualizacion(catalogs map[string][]CatalogoItem, nombre string) string {
	for _, item := range catalogs["estatus_detalle"] {
		if strings.EqualFold(item.Nombre, nombre) {
			return item.Visualizacion
		}
	}
	return ""
}

// etiquetaEstatus devuelve la etiqueta visual del estatus. Los dos estados
// devueltos conservan su nombre propio; el resto usa su visualizacion agrupada.
func etiquetaEstatus(catalogs map[string][]CatalogoItem, nombre string) string {
	switch strings.ToUpper(strings.TrimSpace(nombre)) {
	case "DEVUELTO PARA CORRECCIÓN":
		return "Devuelto para corrección"
	case "DEVUELTO SIN FIRMA":
		return "Devuelto sin firma"
	}
	switch estatusVisualizacion(catalogs, nombre) {
	case "pendiente":
		return "Pendiente"
	case "firmado":
		return "Firmado"
	}
	return nombre
}

// estatusBadge devuelve las clases CSS del badge de estatus según su
// visualizacion: firmado -> emerald, pendiente -> yellow, sin visualizacion o
// valor vacío -> gray.
func estatusBadge(catalogs map[string][]CatalogoItem, nombre string) string {
	switch strings.ToUpper(strings.TrimSpace(nombre)) {
	case "DEVUELTO PARA CORRECCIÓN", "DEVUELTO SIN FIRMA":
		return "bg-yellow-500/20 text-yellow-400"
	}
	switch estatusVisualizacion(catalogs, nombre) {
	case "firmado":
		return "bg-emerald-500/20 text-emerald-400"
	case "pendiente":
		return "bg-yellow-500/20 text-yellow-400"
	}
	return "bg-gray-500/20 text-gray-400"
}

func formatNumGo(v interface{}) string {
	if v == nil {
		return ""
	}
	var f float64
	switch n := v.(type) {
	case float64:
		if n == 0 {
			return ""
		}
		f = n
	case int64:
		f = float64(n)
	case int:
		f = float64(n)
	case string:
		if n == "" {
			return ""
		}
		parsed, err := strconv.ParseFloat(n, 64)
		if err != nil {
			return n
		}
		if parsed == 0 {
			return ""
		}
		f = parsed
	default:
		return fmt.Sprintf("%v", v)
	}
	rounded := math.Round(f*100) / 100
	isNegative := rounded < 0
	if isNegative {
		rounded = -rounded
	}
	intPart := int64(rounded)
	decPart := int64((rounded-float64(intPart))*100 + 0.5)
	intStr := strconv.FormatInt(intPart, 10)
	var withDots strings.Builder
	for i, c := range intStr {
		if i > 0 && (len(intStr)-i)%3 == 0 {
			withDots.WriteByte('.')
		}
		withDots.WriteByte(byte(c))
	}
	result := withDots.String()
	if isNegative {
		result = "-" + result
	}
	return result + "," + fmt.Sprintf("%02d", decPart)
}

var columnasNumericas = map[string]bool{
	"presupuesto_base_usd": true, "presupuesto_base_bs": true, "tipo_cambio": true,
	"monto_adjudicado_usd": true, "monto_adjudicado_bs": true, "monto_valuacion": true,
	"presupuesto_base_total_usd": true, "monto_adjudicado_total_usd": true,
	"monto_contrato": true, "monto_ejecutado": true, "monto_pagado": true,
	"costo_servicio_usd": true, "nota_debito_reverso": true,
	"cantidad_frentes": true, "cantidad_dias": true, "dias_periodo": true,
	"tiempo_ejecucion": true, "anio": true,
}

func parseSpanishNumber(s string) string {
	if strings.Contains(s, ",") {
		s = strings.ReplaceAll(s, ".", "")
		s = strings.Replace(s, ",", ".", 1)
	}
	return s
}

func jsonEncode(v interface{}) template.JS {
	b, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	s := string(b)
	s = strings.ReplaceAll(s, "</script>", "<\\/script>")
	s = strings.ReplaceAll(s, "<!--", "<\\!--")
	return template.JS(s)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	runes := []rune(s)
	return string(runes[:n]) + "..."
}

func isSelected(val interface{}, target string) bool {
	return fmt.Sprintf("%v", val) == target
}

func defaultVal(val, def interface{}) interface{} {
	s := fmt.Sprintf("%v", val)
	if s == "" || s == "<nil>" {
		return def
	}
	return val
}

type CatalogFilter struct {
	Label  string `json:"label"`
	Key    string `json:"key"`
	RowKey string `json:"-"`
}

var UnifiedCatalogFilters = map[string]CatalogFilter{
	"id_gerencia":         {"Gerencia", "gerencia", "gerencia"},
	"id_superintendencia": {"Superintendencia", "superintendencia", "superintendencia"},
	"id_documento":        {"Documento", "documento", "documento"},
	"id_plan":             {"Plan Contratación", "plan_contratacion", "plan_contrataciones"},
	"id_modalidad":        {"Modalidad", "modalidad", "modalidad_contratacion"},
	"id_art":              {"ART", "art", "art"},
	"id_tipo_contrato":    {"Tipo Contrato", "tipo_contrato", "tipo_contrato"},
	"id_estatus":          {"Estatus Detalle", "estatus_detalle", "estatus_detalle"},
	"id_resultado":        {"Resultado Proceso", "resultado_proceso", "resultados_proceso"},
	"id_empresa":          {"Empresa", "empresas", "empresa_adjudicada"},
	"id_emisor":           {"Emisor / Remitente", "responsables", "emisor"},
	"id_receptor":         {"Receptor", "responsables", "receptor"},
}

// --- PageData ---

type PageData struct {
	Title          string
	HasDB          bool
	Catalogs       map[string][]CatalogoItem
	ActiveModule   string
	Modulos        map[string]ModuloConfig
	Filas          []Row
	Error          string
	PageSize       int
	TotalPages     int
	CurrentPage    int
	SortColumn     string
	SortDir        string
	DBPath         string
	Registro       Row
	CatalogFilters map[string]CatalogFilter
}

func (h *TemplateHandler) preparePageData(r *http.Request) *PageData {
	modulo, _, _ := moduloDesdeRequest(r)

	pagina := 1
	if p := r.URL.Query().Get("pagina"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			pagina = n
		}
	}

	data := &PageData{
		Title:          "App Control Documentos Presidencia",
		HasDB:          h.app.db != nil,
		DBPath:         h.app.dbPath,
		ActiveModule:   modulo,
		Modulos:        Modulos,
		PageSize:       10,
		CurrentPage:    pagina,
		TotalPages:     1,
		SortColumn:     ordenEstatusEspecial,
		SortDir:        "DESC",
		CatalogFilters: UnifiedCatalogFilters,
	}

	h.app.mu.RLock()
	data.HasDB = h.app.db != nil
	data.DBPath = h.app.dbPath
	h.app.mu.RUnlock()

	if !data.HasDB {
		return data
	}

	catalogs, err := h.app.ObtenerCatalogos()
	if err != nil {
		log.Printf("preparePageData: error catalogs: %v", err)
		catalogs = make(map[string][]CatalogoItem)
	}
	data.Catalogs = catalogs

	data.ActiveModule = modulo
	sortCol := r.URL.Query().Get("sort")
	dir := strings.ToUpper(r.URL.Query().Get("dir"))
	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}
	if sortCol == "" {
		sortCol = ordenEstatusEspecial
	}
	data.SortColumn = sortCol
	data.SortDir = dir

	filas, totalPages, err := h.app.ObtenerFilasPaginado(modulo, sortCol+" "+dir, pagina, data.PageSize)
	if err != nil {
		log.Printf("preparePageData: error filas: %v", err)
		data.Error = "Error al cargar datos: " + err.Error()
	}
	pagina = clampCurrentPage(pagina, totalPages)
	data.Filas = filas
	data.CurrentPage = pagina
	data.TotalPages = totalPages

	return data
}

// --- ServeHTTP ---

func (h *TemplateHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p := r.URL.Path
	if p == "/manual" {
		http.Redirect(w, r, "/manual/", http.StatusMovedPermanently)
		return
	}
	if strings.HasPrefix(p, "/manual/") {
		h.handleManual(w, r)
		return
	}

	// Prevenir cache para rutas dinámicas (API y páginas HTML)
	if p == "/" || p == "/index.html" || strings.HasPrefix(p, "/api/") {
		w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
		w.Header().Set("Pragma", "no-cache")
		w.Header().Set("Expires", "0")
	}

	// --- API routes ---
	switch {
	case p == "/api/guardar-expediente" && r.Method == http.MethodPost:
		h.handleGuardarExpediente(w, r)
		return
	case p == "/api/buscar-duplicado" && r.Method == http.MethodGet:
		h.handleBuscarDuplicado(w, r)
		return
	case p == "/api/duplicar-expediente" && r.Method == http.MethodPost:
		h.handleDuplicarExpediente(w, r)
		return
	case p == "/api/eliminar-expediente" && r.Method == http.MethodPost:
		h.handleEliminarExpediente(w, r)
		return
	case p == "/api/cargar-expediente" && r.Method == http.MethodGet:
		h.handleCargarExpediente(w, r)
		return
	case p == "/api/filtrar-expedientes" && r.Method == http.MethodGet:
		h.handleFiltrarExpedientes(w, r)
		return
	case p == "/api/cambiar-modulo" && r.Method == http.MethodGet:
		h.handleCambiarModulo(w, r)
		return
	case p == "/api/exportar-excel" && r.Method == http.MethodGet:
		h.handleExportarExcel(w, r)
		return
	case p == "/api/columnas-modulo" && r.Method == http.MethodGet:
		h.handleColumnasModulo(w, r)
		return
	case p == "/api/historial" && r.Method == http.MethodGet:
		h.handleHistorial(w, r)
		return
	case p == "/api/abrir-bd" && r.Method == http.MethodPost:
		h.handleAbrirBD(w, r)
		return
	case p == "/api/ruta-procesos" && r.Method == http.MethodGet:
		h.handleRutaProcesos(w, r)
		return
	case p == "/api/ruta-procesos-cronograma-guardar" && r.Method == http.MethodPost:
		h.handleGuardarCronogramaDia(w, r)
		return
	case p == "/api/ruta-procesos-cronograma-guardar-multi" && r.Method == http.MethodPost:
		h.handleGuardarCronogramaDiasMulti(w, r)
		return
	case p == "/api/ruta-procesos-cronograma-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarCronogramaDia(w, r)
		return
	case p == "/api/ruta-procesos-cronograma-eliminar-multi" && r.Method == http.MethodPost:
		h.handleEliminarCronogramaDiasMulti(w, r)
		return
	case p == "/api/ruta-procesos-hoja-crear" && r.Method == http.MethodPost:
		h.handleCrearRutaProcesoHoja(w, r)
		return
	case p == "/api/ruta-procesos-hoja-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarRutaProcesoHoja(w, r)
		return
	case p == "/api/ruta-procesos-junta-crear" && r.Method == http.MethodPost:
		h.handleCrearJunta(w, r)
		return
	case p == "/api/ruta-procesos-junta-actualizar" && r.Method == http.MethodPost:
		h.handleActualizarJunta(w, r)
		return
	case p == "/api/ruta-procesos-junta-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarJunta(w, r)
		return
	case p == "/api/ruta-procesos-semana-agregar" && r.Method == http.MethodPost:
		h.handleAgregarSemana(w, r)
		return
	case p == "/api/ruta-procesos-semana-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarSemanas(w, r)
		return
	case p == "/api/ruta-procesos-proceso-agregar" && r.Method == http.MethodPost:
		h.handleAgregarProceso(w, r)
		return
	case p == "/api/ruta-procesos-proceso-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarProceso(w, r)
		return
	case p == "/api/ruta-procesos-proceso-reordenar" && r.Method == http.MethodPost:
		h.handleReordenarProceso(w, r)
		return
	case p == "/api/ruta-procesos-leyenda-crear" && r.Method == http.MethodPost:
		h.handleCrearLeyenda(w, r)
		return
	case p == "/api/ruta-procesos-leyenda-actualizar" && r.Method == http.MethodPost:
		h.handleActualizarLeyenda(w, r)
		return
	case p == "/api/ruta-procesos-leyenda-eliminar" && r.Method == http.MethodPost:
		h.handleEliminarLeyenda(w, r)
		return
	case p == "/api/ruta-procesos-leyenda-reordenar" && r.Method == http.MethodPost:
		h.handleReordenarLeyenda(w, r)
		return
	case p == "/api/ruta-procesos-leyenda-bloquear" && r.Method == http.MethodPost:
		h.handleToggleBloquearLeyenda(w, r)
		return
	case p == "/api/ruta-procesos-undo" && r.Method == http.MethodPost:
		h.handleUndoRutaProcesos(w, r)
		return
	case p == "/api/ruta-procesos-redo" && r.Method == http.MethodPost:
		h.handleRedoRutaProcesos(w, r)
		return
	case p == "/api/ruta-procesos-history-status" && r.Method == http.MethodGet:
		h.handleEstadoRutaProcesos(w, r)
		return
	case p == "/api/modulo-undo" && r.Method == http.MethodPost:
		h.handleUndoModulo(w, r)
		return
	case p == "/api/modulo-redo" && r.Method == http.MethodPost:
		h.handleRedoModulo(w, r)
		return
	case p == "/api/modulo-history-status" && r.Method == http.MethodGet:
		h.handleEstadoUndoModulo(w, r)
		return
	case p == "/api/pendientes" && r.Method == http.MethodGet:
		h.handlePendientes(w, r)
		return
	case p == "/api/guardar-catalogo" && r.Method == http.MethodPost:
		h.handleGuardarCatalogo(w, r)
		return
	case p == "/api/catalogos" && r.Method == http.MethodGet:
		h.handleCatalogos(w, r)
		return
	case p == "/api/actualizar-catalogo" && r.Method == http.MethodPost:
		h.handleActualizarCatalogo(w, r)
		return
	case p == "/api/eliminar-catalogo" && r.Method == http.MethodPost:
		h.handleEliminarCatalogo(w, r)
		return
	case p == "/api/optimizar-bd" && r.Method == http.MethodPost:
		h.handleOptimizarBD(w, r)
		return
	case p == "/api/papelera-listar" && r.Method == http.MethodGet:
		h.handlePapeleraListar(w, r)
		return
	case p == "/api/papelera-restaurar" && r.Method == http.MethodPost:
		h.handlePapeleraRestaurar(w, r)
		return
	case p == "/api/papelera-borrar" && r.Method == http.MethodPost:
		h.handlePapeleraBorrar(w, r)
		return
	case p == "/api/nukear-bd" && r.Method == http.MethodPost:
		h.handleNukearBD(w, r)
		return
	case p == "/api/eliminar-seleccion" && r.Method == http.MethodPost:
		h.handleEliminarSeleccion(w, r)
		return
	case p == "/api/crear-bd-anio" && r.Method == http.MethodPost:
		h.handleCrearBDAnio(w, r)
		return
	case p == "/api/hojas" && r.Method == http.MethodGet:
		h.handleHojas(w, r)
		return
	case p == "/api/hojas/crear" && r.Method == http.MethodPost:
		h.handleHojasCrear(w, r)
		return
	case p == "/api/hojas/activar" && r.Method == http.MethodPost:
		h.handleHojasActivar(w, r)
		return
	case p == "/api/hojas/eliminar" && r.Method == http.MethodPost:
		h.handleHojasEliminar(w, r)
		return
	case p == "/api/hojas/renombrar" && r.Method == http.MethodPost:
		h.handleHojasRenombrar(w, r)
		return
	case p == "/api/bd-recientes" && r.Method == http.MethodGet:
		h.handleBDRecientes(w, r)
		return
	case p == "/api/bd-recientes/eliminar" && r.Method == http.MethodPost:
		h.handleBDRecientesEliminar(w, r)
		return
	}

	// --- Page routes ---
	if p == "/" || p == "/index.html" {
		data := h.preparePageData(r)
		h.renderTemplate(w, "index.html", data)
		return
	}

	// --- Static files ---
	r2 := new(http.Request)
	*r2 = *r
	r2.URL.Path = strings.TrimPrefix(p, "/")
	r2.RequestURI = r2.URL.RequestURI()

	h.static.ServeHTTP(w, r2)
}

// --- API handlers ---

func (h *TemplateHandler) handleGuardarExpediente(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}

	modulo, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}

	data := make(map[string]interface{})
	idStr := r.FormValue(cfg.IDColumna)
	var savedID int64
	if idStr != "" {
		if id, err := strconv.ParseInt(idStr, 10, 64); err == nil && id > 0 {
			savedID = id
		}
	}
	for _, col := range cfg.Columnas {
		if col == "id_documento" {
			continue
		}
		v := r.FormValue(col)
		if v == "" {
			// PENDIENTE y FIRMADO no se ofrecen como opciones del select de
			// estatus; al editar un registro con ese estatus se preserva el
			// valor actual en lugar de sobrescribirlo con NULL.
			if col == "id_estatus" && savedID > 0 {
				if cur, err := h.app.estatusActualRegistro(cfg, savedID); err == nil && cur > 0 {
					if oculto, err2 := h.app.estatusOcultoEnFormulario(cur); err2 == nil && oculto {
						data[col] = cur
						continue
					}
				}
			}
			data[col] = nil
		} else if columnasNumericas[col] && strings.Contains(v, ",") {
			data[col] = parseSpanishNumber(v)
		} else {
			data[col] = v
		}
	}
	if modulo == "expedientes" {
		if rawValues, present := r.Form[expedienteFrentesJSONField]; present {
			raw := ""
			if len(rawValues) > 0 {
				raw = rawValues[0]
			}
			if _, err := parseExpedienteFrentesJSON(raw); err != nil {
				writeJSONError(w, err.Error(), http.StatusBadRequest)
				return
			}
			data[expedienteFrentesJSONField] = raw
		}
	}
	if modulo == "recobros" {
		if rawValues, present := r.Form["fechas_adicionales"]; present {
			raw := ""
			if len(rawValues) > 0 {
				raw = rawValues[0]
			}
			if _, err := parseRecobroFechasJSON(raw); err != nil {
				writeJSONError(w, err.Error(), http.StatusBadRequest)
				return
			}
			data["fechas_adicionales"] = raw
		}
	}
	documentoIDs := make([]int64, 0, len(r.Form["id_documento"]))
	for _, rawID := range r.Form["id_documento"] {
		if rawID == "" {
			continue
		}
		docID, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || docID <= 0 {
			writeJSONError(w, "documento inválido", http.StatusBadRequest)
			return
		}
		documentoIDs = append(documentoIDs, docID)
	}

	if savedID > 0 {
		data[cfg.IDColumna] = savedID
	}

	if modulo == "expedientes" && r.FormValue("confirmar_duplicado") != "1" {
		columna, etiqueta, valor, idDuplicado, err := h.app.expedienteDuplicado(data, savedID)
		if err != nil {
			log.Printf("handleGuardarExpediente: error verificando duplicados: %v", err)
		} else if idDuplicado > 0 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"success": false,
				"error":   fmt.Sprintf("Ya hay un documento con este %s: %s. ¿Deseas pasar a su formulario?", etiqueta, valor),
				"duplicado": map[string]interface{}{
					"columna": columna,
					"valor":   valor,
					"id":      idDuplicado,
				},
			})
			return
		}
	}

	newID, err := h.app.GuardarFila(modulo, data, documentoIDs)
	if err != nil {
		var verr *recobroValidacionError
		if errors.As(err, &verr) {
			writeJSONError(w, verr.Error(), http.StatusBadRequest)
			return
		}
		writeJSONError(w, "error al guardar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{
		"success": true,
		"id":      newID,
		"message": "Registro guardado correctamente",
	})
}

func (h *TemplateHandler) handleBuscarDuplicado(w http.ResponseWriter, r *http.Request) {
	modulo := strings.TrimSpace(r.URL.Query().Get("modulo"))
	if modulo != "expedientes" {
		writeJSONError(w, "la búsqueda de duplicados solo aplica a expedientes", http.StatusBadRequest)
		return
	}

	columna := strings.TrimSpace(r.URL.Query().Get("campo"))
	valor := strings.TrimSpace(r.URL.Query().Get("valor"))
	idActual := int64(0)
	if rawID := strings.TrimSpace(r.URL.Query().Get("id")); rawID != "" {
		parsed, err := strconv.ParseInt(rawID, 10, 64)
		if err != nil || parsed < 0 {
			writeJSONError(w, "ID de registro inválido", http.StatusBadRequest)
			return
		}
		idActual = parsed
	}

	idDuplicado, err := h.app.buscarDuplicadoExpedienteCampo(columna, valor, idActual)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	if idDuplicado == 0 {
		writeJSON(w, map[string]interface{}{"success": true})
		return
	}

	etiqueta := columna
	for _, campo := range camposClaveExpediente {
		if campo.columna == columna {
			etiqueta = campo.etiqueta
			break
		}
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"duplicado": map[string]interface{}{
			"id":       idDuplicado,
			"columna":  columna,
			"etiqueta": etiqueta,
			"valor":    valor,
		},
	})
}

func (h *TemplateHandler) handleDuplicarExpediente(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}

	newID, err := h.app.DuplicarRegistro(modulo, id)
	if err != nil {
		var verr *recobroValidacionError
		if errors.As(err, &verr) {
			writeJSONError(w, verr.Error(), http.StatusBadRequest)
			return
		}
		log.Printf("handleDuplicarExpediente: error duplicando %s %d: %v", modulo, id, err)
		writeJSONError(w, "error al duplicar el registro", http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{
		"success": true,
		"id":      newID,
		"message": "Registro duplicado",
	})
}

func (h *TemplateHandler) handleEliminarExpediente(w http.ResponseWriter, r *http.Request) {
	modulo, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}

	idStr := r.PostFormValue(cfg.IDColumna)
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}

	err = h.app.EliminarFila(modulo, id)
	if err != nil {
		writeJSONError(w, "error al eliminar: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Registro eliminado correctamente",
	})
}

func (h *TemplateHandler) handleCargarExpediente(w http.ResponseWriter, r *http.Request) {
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		http.Error(w, "modulo invalido", http.StatusBadRequest)
		return
	}

	idStr := r.URL.Query().Get("id")
	var registro Row
	if idStr != "" && idStr != "null" {
		id, err := strconv.Atoi(idStr)
		if err == nil && id > 0 {
			registro, err = h.app.ObtenerFilaPorId(modulo, id)
			if err != nil {
				log.Printf("handleCargarExpediente: error obteniendo registro %d en %s: %v", id, modulo, err)
			}
		}
	}

	catalogs, err2 := h.app.ObtenerCatalogos()
	if err2 != nil {
		log.Printf("handleCargarExpediente: error catalogs: %v", err2)
		catalogs = make(map[string][]CatalogoItem)
	}

	// Un formulario solo puede asociar documentos de su propio modulo.
	if docs := catalogs["documento"]; docs != nil {
		filtrados := make([]CatalogoItem, 0, len(docs))
		for _, doc := range docs {
			if doc.Modulo == "" || doc.Modulo == "global" || doc.Modulo == modulo {
				filtrados = append(filtrados, doc)
			}
		}
		catalogs["documento"] = filtrados
	}

	data := map[string]interface{}{
		"Catalogs":     catalogs,
		"Registro":     registro,
		"Expediente":   registro,
		"ActiveModule": modulo,
	}
	if modulo == "expedientes" {
		frentes := []Row{}
		if registro != nil {
			if loaded, ok := registro["frentes_adicionales"].([]Row); ok {
				frentes = loaded
			}
		}
		data["frentes_adicionales"] = frentes
		data["FrentesAdicionales"] = frentes
	}

	tmplName := "form.html"
	h.renderTemplate(w, tmplName, data)
}

func (h *TemplateHandler) handleFiltrarExpedientes(w http.ResponseWriter, r *http.Request) {
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		http.Error(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	q := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("q")))
	sortCol := r.URL.Query().Get("sort")
	dir := strings.ToUpper(r.URL.Query().Get("dir"))
	pagina := 1
	pageSize := 10

	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}
	if sortCol == "" {
		sortCol = ordenEstatusEspecial
	}
	if p := r.URL.Query().Get("pagina"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			pagina = n
		}
	}
	if ps := r.URL.Query().Get("page_size"); ps != "" {
		if n, err := strconv.Atoi(ps); err == nil && n > 0 && n <= 100 {
			pageSize = n
		}
	}

	filas, totalPages, err := h.app.ObtenerFilasPaginadoConFiltro(modulo, sortCol+" "+dir, q, pagina, pageSize)
	if err != nil {
		log.Printf("handleFiltrarExpedientes: error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	pagina = clampCurrentPage(pagina, totalPages)

	pageRows := filas

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	h.app.mu.RLock()
	hasDB := h.app.db != nil
	h.app.mu.RUnlock()

	catalogs, err := h.app.ObtenerCatalogos()
	if err != nil {
		log.Printf("handleFiltrarExpedientes: error catalogs: %v", err)
		catalogs = make(map[string][]CatalogoItem)
	}

	data := map[string]interface{}{
		"ActiveModule": modulo,
		"Filas":        pageRows,
		"Modulos":      modulosSinQueries(),
		"HasDB":        hasDB,
		"Q":            q,
		"SortColumn":   sortCol,
		"SortDir":      dir,
		"CurrentPage":  pagina,
		"TotalPages":   totalPages,
		"PageSize":     pageSize,
		"Catalogs":     catalogs,
	}

	tmplName := "tabla.html"
	h.renderTemplate(w, tmplName, data)
}

func (h *TemplateHandler) handleCambiarModulo(w http.ResponseWriter, r *http.Request) {
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		http.Error(w, "modulo invalido", http.StatusBadRequest)
		return
	}

	pagina := 1
	pageSize := 10
	sortCol := r.URL.Query().Get("sort")
	dir := strings.ToUpper(r.URL.Query().Get("dir"))
	if dir != "ASC" && dir != "DESC" {
		dir = "DESC"
	}
	if sortCol == "" {
		sortCol = ordenEstatusEspecial
	}
	if p := r.URL.Query().Get("pagina"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 {
			pagina = n
		}
	}

	filas, totalPages, err := h.app.ObtenerFilasPaginado(modulo, sortCol+" "+dir, pagina, pageSize)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	pagina = clampCurrentPage(pagina, totalPages)
	h.app.mu.RLock()
	hasDB := h.app.db != nil
	h.app.mu.RUnlock()
	catalogs, err := h.app.ObtenerCatalogos()
	if err != nil {
		log.Printf("handleCambiarModulo: error catalogs: %v", err)
		catalogs = make(map[string][]CatalogoItem)
	}
	data := map[string]interface{}{
		"ActiveModule": modulo,
		"Filas":        filas,
		"Modulos":      modulosSinQueries(),
		"HasDB":        hasDB,
		"Q":            "",
		"SortColumn":   sortCol,
		"SortDir":      dir,
		"CurrentPage":  pagina,
		"TotalPages":   totalPages,
		"PageSize":     pageSize,
		"Catalogs":     catalogs,
	}

	tmplName := "tabla.html"
	h.renderTemplate(w, tmplName, data)
}

func (h *TemplateHandler) handleHistorial(w http.ResponseWriter, r *http.Request) {
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		http.Error(w, "modulo invalido", http.StatusBadRequest)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	rows, err := h.app.ObtenerHistorialFila(modulo, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	data := struct {
		Rows         []Row
		ActiveModule string
	}{
		Rows:         rows,
		ActiveModule: modulo,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	tmplName := "historial.html"
	h.renderTemplate(w, tmplName, data)
}

func (h *TemplateHandler) handleRutaProcesos(w http.ResponseWriter, r *http.Request) {
	idHoja, _ := strconv.Atoi(r.URL.Query().Get("hoja"))
	idJunta, _ := strconv.Atoi(r.URL.Query().Get("junta"))

	data, err := h.app.ObtenerRutaProcesosData(idHoja, idJunta)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	data.CanUndo, data.CanRedo = h.app.EstadoRutaProcesos()

	h.renderTemplate(w, "ruta_procesos.html", data)
}

// --- Junta handlers ---

func (h *TemplateHandler) handleCrearJunta(w http.ResponseWriter, r *http.Request) {
	idHoja, _ := strconv.Atoi(r.FormValue("id_hoja"))
	numero := strings.TrimSpace(r.FormValue("numero"))
	consecutiva, _ := strconv.Atoi(r.FormValue("consecutiva"))
	fecha := r.FormValue("fecha")
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if idHoja == 0 || numero == "" || fecha == "" {
		writeJSONError(w, "Faltan campos obligatorios", http.StatusBadRequest)
		return
	}
	id, err := h.app.CrearRutaProcesosJunta(idHoja, consecutiva, numero, fecha, nombre)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": id})
}

func (h *TemplateHandler) handleActualizarJunta(w http.ResponseWriter, r *http.Request) {
	if field := r.FormValue("field"); field != "" {
		id, _ := strconv.Atoi(r.FormValue("id"))
		value := r.FormValue("value")
		if id == 0 || value == "" {
			writeJSONError(w, "Faltan campos obligatorios", http.StatusBadRequest)
			return
		}
		if err := h.app.ActualizarRutaProcesosJuntaCampo(id, field, value); err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{"success": true})
		return
	}
	id, _ := strconv.Atoi(r.FormValue("id"))
	numero := strings.TrimSpace(r.FormValue("numero"))
	consecutiva, _ := strconv.Atoi(r.FormValue("consecutiva"))
	fecha := r.FormValue("fecha")
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if id == 0 || numero == "" || fecha == "" {
		writeJSONError(w, "Faltan campos obligatorios", http.StatusBadRequest)
		return
	}
	if err := h.app.ActualizarRutaProcesosJunta(id, consecutiva, numero, fecha, nombre); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleEliminarJunta(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarRutaProcesosJunta(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

// --- Hoja handlers ---

func (h *TemplateHandler) handleCrearRutaProcesoHoja(w http.ResponseWriter, r *http.Request) {
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if nombre == "" {
		writeJSONError(w, "Nombre requerido", http.StatusBadRequest)
		return
	}
	id, err := h.app.CrearRutaProcesosHoja(nombre)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": id})
}

func (h *TemplateHandler) handleEliminarRutaProcesoHoja(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id_hoja inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarRutaProcesosHoja(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

// --- Leyenda handlers ---

func (h *TemplateHandler) handleCrearLeyenda(w http.ResponseWriter, r *http.Request) {
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	color := strings.TrimSpace(r.FormValue("color"))
	ambito := r.FormValue("ambito")
	if ambito == "" {
		ambito = "junta"
	}
	if nombre == "" || color == "" {
		writeJSONError(w, "Faltan campos (nombre, color)", http.StatusBadRequest)
		return
	}
	var idHoja *int
	if hVal := r.FormValue("id_hoja"); hVal != "" {
		if v, err := strconv.Atoi(hVal); err == nil {
			idHoja = &v
		}
	}
	var idJunta *int
	if jVal := r.FormValue("id_junta"); jVal != "" {
		if v, err := strconv.Atoi(jVal); err == nil {
			idJunta = &v
		}
	}
	id, err := h.app.CrearRutaProcesosLeyenda(nombre, color, ambito, idHoja, idJunta)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": id})
}

func (h *TemplateHandler) handleActualizarLeyenda(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	color := strings.TrimSpace(r.FormValue("color"))
	if id == 0 || nombre == "" || color == "" {
		writeJSONError(w, "Faltan campos", http.StatusBadRequest)
		return
	}
	if err := h.app.ActualizarRutaProcesosLeyenda(id, nombre, color); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleEliminarLeyenda(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarRutaProcesosLeyenda(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleReordenarLeyenda(w http.ResponseWriter, r *http.Request) {
	idJunta, _ := strconv.Atoi(r.FormValue("id_junta"))
	idLeyenda, _ := strconv.Atoi(r.FormValue("id_leyenda"))
	direction, _ := strconv.Atoi(r.FormValue("direction"))
	if idJunta == 0 || idLeyenda == 0 || (direction != -1 && direction != 1) {
		writeJSONError(w, "Parámetros inválidos", http.StatusBadRequest)
		return
	}
	if err := h.app.ReordenarRutaProcesosLeyenda(idJunta, idLeyenda, direction); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleToggleBloquearLeyenda(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.ToggleBloquearRutaProcesosLeyenda(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleUndoRutaProcesos(w http.ResponseWriter, _ *http.Request) {
	action := h.app.RutaProcesosHistoryLabel(false)
	if err := h.app.UndoRutaProcesos(); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "action": action})
}

func (h *TemplateHandler) handleRedoRutaProcesos(w http.ResponseWriter, _ *http.Request) {
	action := h.app.RutaProcesosHistoryLabel(true)
	if err := h.app.RedoRutaProcesos(); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "action": action})
}

func (h *TemplateHandler) handleEstadoRutaProcesos(w http.ResponseWriter, _ *http.Request) {
	canUndo, canRedo := h.app.EstadoRutaProcesos()
	writeJSON(w, map[string]interface{}{"success": true, "canUndo": canUndo, "canRedo": canRedo})
}

func (h *TemplateHandler) handleUndoModulo(w http.ResponseWriter, r *http.Request) {
	modulo := r.FormValue("modulo")
	action, err := h.app.UndoModulo(modulo)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "action": action, "modulo": modulo})
}

func (h *TemplateHandler) handleRedoModulo(w http.ResponseWriter, r *http.Request) {
	modulo := r.FormValue("modulo")
	action, err := h.app.RedoModulo(modulo)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "action": action, "modulo": modulo})
}

func (h *TemplateHandler) handleEstadoUndoModulo(w http.ResponseWriter, r *http.Request) {
	modulo := r.URL.Query().Get("modulo")
	if _, ok := Modulos[modulo]; !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	canUndo, canRedo := h.app.EstadoUndoModulo(modulo)
	writeJSON(w, map[string]interface{}{"success": true, "canUndo": canUndo, "canRedo": canRedo})
}

// --- Semana handlers ---

func (h *TemplateHandler) handleAgregarSemana(w http.ResponseWriter, r *http.Request) {
	idJunta, _ := strconv.Atoi(r.FormValue("id_junta"))
	numero, _ := strconv.Atoi(r.FormValue("numero"))
	fechaInicio := r.FormValue("fecha_inicio")
	fechaFin := r.FormValue("fecha_fin")
	if idJunta == 0 || numero == 0 || fechaInicio == "" || fechaFin == "" {
		writeJSONError(w, "Faltan campos", http.StatusBadRequest)
		return
	}
	id, err := h.app.AgregarRutaProcesosSemana(idJunta, numero, fechaInicio, fechaFin)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": id})
}

func (h *TemplateHandler) handleEliminarSemanas(w http.ResponseWriter, r *http.Request) {
	idJunta, _ := strconv.Atoi(r.FormValue("id_junta"))
	numerosRaw := r.FormValue("numeros")

	var numeros []int
	if err := json.Unmarshal([]byte(numerosRaw), &numeros); err != nil {
		writeJSONError(w, "numeros debe ser un array JSON", http.StatusBadRequest)
		return
	}
	if idJunta == 0 || len(numeros) == 0 {
		writeJSONError(w, "Faltan datos", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarRutaProcesosSemanas(idJunta, numeros); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

// --- Proceso de Junta handlers ---

func (h *TemplateHandler) handleAgregarProceso(w http.ResponseWriter, r *http.Request) {
	idJunta, _ := strconv.Atoi(r.FormValue("id_junta"))
	numero, _ := strconv.Atoi(r.FormValue("numero"))
	proceso := strings.TrimSpace(r.FormValue("proceso"))
	if idJunta == 0 || proceso == "" {
		writeJSONError(w, "Faltan campos", http.StatusBadRequest)
		return
	}
	id, err := h.app.AgregarRutaProcesosProceso(idJunta, numero, proceso)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": id})
}

func (h *TemplateHandler) handleEliminarProceso(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarRutaProcesosProceso(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleReordenarProceso(w http.ResponseWriter, r *http.Request) {
	idJunta, _ := strconv.Atoi(r.FormValue("id_junta"))
	idProceso, _ := strconv.Atoi(r.FormValue("id_proceso"))
	direction, _ := strconv.Atoi(r.FormValue("direction"))
	if idJunta == 0 || idProceso == 0 || (direction != -1 && direction != 1) {
		writeJSONError(w, "Parámetros inválidos", http.StatusBadRequest)
		return
	}
	if err := h.app.ReordenarRutaProcesosProceso(idJunta, idProceso, direction); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

// --- Cronograma (mismos endpoints, cambia id_proceso por id_junta_proceso) ---

func (h *TemplateHandler) handleGuardarCronogramaDia(w http.ResponseWriter, r *http.Request) {
	idProceso, _ := strconv.Atoi(r.FormValue("id_proceso"))
	fecha := r.FormValue("fecha")
	idLeyenda, _ := strconv.Atoi(r.FormValue("id_leyenda"))
	nota := r.FormValue("nota")
	if idProceso == 0 || fecha == "" || idLeyenda == 0 {
		writeJSONError(w, "Faltan datos", http.StatusBadRequest)
		return
	}
	if _, err := h.app.GuardarCronogramaDia(idProceso, fecha, idLeyenda, nota); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleGuardarCronogramaDiasMulti(w http.ResponseWriter, r *http.Request) {
	entradasRaw := r.FormValue("entradas")
	var entradas []RutaProcesosCronogramaInput
	if err := json.Unmarshal([]byte(entradasRaw), &entradas); err != nil {
		writeJSONError(w, "entradas debe ser un array JSON", http.StatusBadRequest)
		return
	}
	if len(entradas) == 0 {
		writeJSONError(w, "Selecciona al menos un día", http.StatusBadRequest)
		return
	}
	if err := h.app.GuardarCronogramaDiasMulti(entradas); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "guardados": len(entradas)})
}

func (h *TemplateHandler) handleEliminarCronogramaDiasMulti(w http.ResponseWriter, r *http.Request) {
	entradasRaw := r.FormValue("entradas")
	var entradas []RutaProcesosCronogramaInput
	if err := json.Unmarshal([]byte(entradasRaw), &entradas); err != nil {
		writeJSONError(w, "entradas debe ser un array JSON", http.StatusBadRequest)
		return
	}
	if len(entradas) == 0 {
		writeJSONError(w, "Selecciona al menos un día", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarCronogramaDiasMulti(entradas); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "eliminados": len(entradas)})
}

func (h *TemplateHandler) handleEliminarCronogramaDia(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	if id == 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarCronogramaDia(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handlePendientes(w http.ResponseWriter, r *http.Request) {
	modulo := r.URL.Query().Get("modulo")
	if modulo != "" {
		if _, ok := Modulos[modulo]; !ok {
			writeJSONError(w, "modulo invalido", http.StatusBadRequest)
			return
		}
	}
	filas, err := h.app.ObtenerDocumentosPendientes(modulo)
	if err != nil {
		log.Printf("handlePendientes: error: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	catalogs, err := h.app.ObtenerCatalogos()
	if err != nil {
		log.Printf("handlePendientes: error catalogs: %v", err)
		catalogs = make(map[string][]CatalogoItem)
	}

	data := map[string]interface{}{
		"Filas":    filas,
		"Modulos":  modulosSinQueries(),
		"Catalogs": catalogs,
	}
	h.renderTemplate(w, "pendientes.html", data)
}

func (h *TemplateHandler) handleGuardarCatalogo(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}

	tabla := r.FormValue("tabla")
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if err := validateCatalogMutation(tabla, nombre); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	modulo, ok := catalogModule(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	if tabla == "cat_documento" && strings.TrimSpace(r.FormValue("extra_col")) != "modulo" {
		writeJSONError(w, "cat_documento requiere extra_col=modulo", http.StatusBadRequest)
		return
	}
	extra := make(map[string]interface{})
	extra["scope"] = modulo
	if col := r.FormValue("extra_col"); col != "" {
		if !columnasExtraValidas[col] || col == "id_gerencia" && tabla != "cat_superintendencia" || col == "modulo" && tabla != "cat_documento" {
			writeJSONError(w, "columna extra no válida", http.StatusBadRequest)
			return
		}
		extra["col"] = col
		extra["val"] = r.FormValue("extra_val")
	}
	// "Visualizar como" solo aplica a estatus_detalle; se ignora en el resto.
	if tabla == "cat_estatus_detalle" {
		if vis := strings.TrimSpace(r.FormValue("visualizacion")); vis != "" {
			if vis != "pendiente" && vis != "firmado" {
				writeJSONError(w, "visualizacion invalida", http.StatusBadRequest)
				return
			}
			extra["visualizacion"] = vis
		}
	}

	id, err := h.app.GuardarNuevoCatalogo(tabla, nombre, extra)
	if err != nil {
		var verr *recobroValidacionError
		if errors.As(err, &verr) {
			writeJSONError(w, verr.Error(), http.StatusBadRequest)
			return
		}
		writeJSONError(w, "error al guardar el catálogo: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{
		"success": true,
		"id":      id,
		"message": "Registro agregado al catálogo",
	})
}

func (h *TemplateHandler) handleCatalogos(w http.ResponseWriter, _ *http.Request) {
	catalogos, err := h.app.ObtenerCatalogos()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, catalogos)
}

func catalogModule(r *http.Request) (string, bool) {
	modulo := strings.TrimSpace(r.FormValue("modulo"))
	if modulo == "" {
		modulo = moduloDefault
	}
	_, ok := Modulos[modulo]
	return modulo, ok
}

func (h *TemplateHandler) handleActualizarCatalogo(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	tabla := strings.TrimSpace(r.FormValue("tabla"))
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if err := validateCatalogMutation(tabla, nombre); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}
	modulo, ok := catalogModule(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	extra := map[string]interface{}{"scope": modulo}
	if col := strings.TrimSpace(r.FormValue("extra_col")); col != "" {
		if !columnasExtraValidas[col] || col == "id_gerencia" && tabla != "cat_superintendencia" {
			writeJSONError(w, "columna extra no válida", http.StatusBadRequest)
			return
		}
		extra["col"] = col
		extra["val"] = r.FormValue("extra_val")
	}
	// "Visualizar como" solo aplica a estatus_detalle; se ignora en el resto.
	if tabla == "cat_estatus_detalle" {
		if vis := strings.TrimSpace(r.FormValue("visualizacion")); vis != "" {
			if vis != "pendiente" && vis != "firmado" {
				writeJSONError(w, "visualizacion invalida", http.StatusBadRequest)
				return
			}
			extra["visualizacion"] = vis
		}
	}
	if err := h.app.ActualizarCatalogo(tabla, id, nombre, extra); err != nil {
		var verr *recobroValidacionError
		if errors.As(err, &verr) {
			writeJSONError(w, verr.Error(), http.StatusBadRequest)
			return
		}
		writeJSONError(w, "error al actualizar el catálogo: "+err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Registro de catálogo actualizado",
	})
}

func (h *TemplateHandler) handleEliminarCatalogo(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	tabla := strings.TrimSpace(r.FormValue("tabla"))
	if err := validateCatalogMutation(tabla, "valor"); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}
	modulo, ok := catalogModule(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	if r.FormValue("con_registros") == "1" {
		if err := h.app.EliminarCatalogoConRegistros(tabla, id, modulo); err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{
			"success": true,
			"message": "Valor de catálogo y registros de la hoja activa eliminados",
		})
		return
	}
	if err := h.app.EliminarCatalogo(tabla, id, modulo); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Registro de catálogo eliminado",
	})
}

func (h *TemplateHandler) handleOptimizarBD(w http.ResponseWriter, _ *http.Request) {
	if err := h.app.OptimizarBD(); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Base de datos optimizada",
	})
}

func (h *TemplateHandler) handlePapeleraListar(w http.ResponseWriter, _ *http.Request) {
	items, err := h.app.PapeleraListar()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "items": items})
}

func (h *TemplateHandler) handlePapeleraRestaurar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.PapeleraRestaurar(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Registro restaurado correctamente",
	})
}

func (h *TemplateHandler) handlePapeleraBorrar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "ID inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.PapeleraBorrar(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"message": "Registro borrado definitivamente",
	})
}

func (h *TemplateHandler) handleNukearBD(w http.ResponseWriter, _ *http.Request) {
	eliminados, err := h.app.NukearBD()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success":    true,
		"eliminados": eliminados,
		"message":    "Base de datos vaciada; los registros están en la papelera",
	})
}

func (h *TemplateHandler) handleEliminarSeleccion(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	modulo, _, ok := moduloDesdeRequest(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	var ids []int64
	if err := json.Unmarshal([]byte(r.FormValue("ids")), &ids); err != nil {
		writeJSONError(w, "ids debe ser un array JSON", http.StatusBadRequest)
		return
	}
	if len(ids) == 0 {
		writeJSONError(w, "Selecciona al menos un registro", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarFilas(modulo, ids); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success":    true,
		"eliminados": len(ids),
		"message":    "Registros movidos a la papelera",
	})
}

func (h *TemplateHandler) handleCrearBDAnio(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	anio, err := strconv.Atoi(strings.TrimSpace(r.FormValue("anio")))
	if err != nil {
		writeJSONError(w, "año inválido", http.StatusBadRequest)
		return
	}
	path, err := h.app.CrearBaseDatosAnio(anio)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"path":    path,
		"message": "Base de datos creada y abierta correctamente",
	})
}

func (h *TemplateHandler) handleHojas(w http.ResponseWriter, _ *http.Request) {
	hojas, err := h.app.ListarHojas()
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var activa int64
	for _, hoja := range hojas {
		if hoja.Activo {
			activa = hoja.ID
			break
		}
	}
	writeJSON(w, map[string]interface{}{"success": true, "hojas": hojas, "activa": activa})
}

func (h *TemplateHandler) handleHojasCrear(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	var copiarDesde int64
	if v := strings.TrimSpace(r.FormValue("copiar_desde")); v != "" {
		var err error
		copiarDesde, err = strconv.ParseInt(v, 10, 64)
		if err != nil || copiarDesde < 0 {
			writeJSONError(w, "copiar_desde inválido", http.StatusBadRequest)
			return
		}
	}
	hoja, err := h.app.CrearHoja(nombre, copiarDesde)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "id": hoja.ID, "anio": hoja.Anio, "nombre": hoja.Nombre})
}

func (h *TemplateHandler) handleHojasEliminar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.EliminarHoja(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleHojasRenombrar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	nombre := strings.TrimSpace(r.FormValue("nombre"))
	if err := h.app.RenombrarHoja(id, nombre); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true, "nombre": nombre})
}

func (h *TemplateHandler) handleHojasActivar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	id, err := strconv.ParseInt(strings.TrimSpace(r.FormValue("id")), 10, 64)
	if err != nil || id <= 0 {
		writeJSONError(w, "id inválido", http.StatusBadRequest)
		return
	}
	if err := h.app.ActivarHoja(id); err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

func (h *TemplateHandler) handleColumnasModulo(w http.ResponseWriter, r *http.Request) {
	modulo, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		writeJSONError(w, "modulo invalido", http.StatusBadRequest)
		return
	}
	viewCols, err := h.app.ObtenerColumnasVista(cfg.Vista)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	esInterna := func(c string) bool {
		return c == "fecha_creacion" || c == "fecha_actualizacion" || c == "id_hoja" ||
			(modulo == "recobros" && c == "fechas_adicionales")
	}
	filtered := make([]string, 0, len(viewCols))
	for _, c := range viewCols {
		if !esInterna(c) {
			filtered = append(filtered, c)
		}
	}
	tableCols := make([]string, 0, len(cfg.Columnas))
	for _, c := range cfg.Columnas {
		if !esInterna(c) {
			tableCols = append(tableCols, c)
		}
	}
	writeJSON(w, map[string]interface{}{
		"view_cols":  filtered,
		"table_cols": tableCols,
	})
}

func (h *TemplateHandler) handleBDRecientes(w http.ResponseWriter, r *http.Request) {
	paths, err := h.app.listarBDRecientes()
	if err != nil {
		// Si el archivo de recientes no existe o no es legible, se devuelve
		// una lista vacía para que el frontend muestre el selector.
		log.Printf("Error listando BDs recientes: %v", err)
		writeJSON(w, map[string]interface{}{
			"success":   true,
			"recientes": []interface{}{},
		})
		return
	}
	recientes := make([]map[string]interface{}, 0, len(paths))
	for _, path := range paths {
		recientes = append(recientes, map[string]interface{}{
			"path":   path,
			"nombre": filepath.Base(path),
			"existe": true,
		})
	}
	writeJSON(w, map[string]interface{}{
		"success":   true,
		"recientes": recientes,
	})
}

// handleBDRecientesEliminar quita una BD de la lista de recientes.
func (h *TemplateHandler) handleBDRecientesEliminar(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		writeJSONError(w, "error parseando formulario", http.StatusBadRequest)
		return
	}
	path := strings.TrimSpace(r.FormValue("path"))
	if path == "" {
		writeJSONError(w, "falta el campo path", http.StatusBadRequest)
		return
	}
	if err := h.app.QuitarBDReciente(path); err != nil {
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{"success": true})
}

// --- JSON helpers ---

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func writeJSONError(w http.ResponseWriter, msg string, code int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": false,
		"error":   msg,
	})
}
