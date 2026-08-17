package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// --- Pure functions ---

func TestSeq(t *testing.T) {
	got := seq(3)
	if len(got) != 3 || got[0] != 1 || got[2] != 3 {
		t.Errorf("seq(3) = %v", got)
	}
	if len(seq(0)) != 0 {
		t.Error("seq(0) should be empty")
	}
}

func TestSeqFromTo(t *testing.T) {
	tests := []struct {
		from, to int
		want     []int
	}{
		{1, 3, []int{1, 2, 3}},
		{5, 7, []int{5, 6, 7}},
		{5, 3, nil},
		{1, 1, []int{1}},
	}
	for _, tt := range tests {
		got := seqFromTo(tt.from, tt.to)
		if len(got) != len(tt.want) {
			t.Errorf("seqFromTo(%d,%d) len=%d, want %d", tt.from, tt.to, len(got), len(tt.want))
			continue
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("seqFromTo(%d,%d)[%d]=%d, want %d", tt.from, tt.to, i, got[i], tt.want[i])
			}
		}
	}
}

func TestDict(t *testing.T) {
	d := dict("a", 1, "b", "two")
	if d["a"] != 1 || d["b"] != "two" {
		t.Errorf("dict(a,1,b,two) = %v", d)
	}

	d = dict("a", 1, 2, "three") // odd: non-string key skipped
	if d["a"] != 1 || len(d) != 1 {
		t.Errorf("dict with non-string key: %v", d)
	}
}

func TestRowGet(t *testing.T) {
	r := Row{"name": "test", "age": 25}
	if rowGet(r, "name") != "test" {
		t.Error("rowGet name failed")
	}
	if rowGet(r, "missing") != nil {
		t.Error("rowGet missing should be nil")
	}
	if rowGet(nil, "any") != nil {
		t.Error("rowGet nil row should be nil")
	}
}

func TestRowGetStr(t *testing.T) {
	r := Row{"name": "test", "num": 42, "nil": nil}
	if rowGetStr(r, "name") != "test" {
		t.Error("rowGetStr name failed")
	}
	if rowGetStr(r, "num") != "42" {
		t.Errorf("rowGetStr num = %q", rowGetStr(r, "num"))
	}
	if rowGetStr(r, "nil") != "" {
		t.Error("rowGetStr nil should be empty")
	}
	if rowGetStr(r, "missing") != "" {
		t.Error("rowGetStr missing should be empty")
	}
	if rowGetStr(nil, "any") != "" {
		t.Error("rowGetStr nil row should be empty")
	}
}

func TestRowGetNum(t *testing.T) {
	r := Row{"f": 3.14, "i": int64(42), "s": "2.5", "nil": nil}
	if rowGetNum(r, "f") != 3.14 {
		t.Error("rowGetNum float64 failed")
	}
	if rowGetNum(r, "i") != 42 {
		t.Error("rowGetNum int64 failed")
	}
	if rowGetNum(r, "s") != 2.5 {
		t.Errorf("rowGetNum string = %f", rowGetNum(r, "s"))
	}
	if rowGetNum(r, "nil") != 0 {
		t.Error("rowGetNum nil should be 0")
	}
	if rowGetNum(r, "missing") != 0 {
		t.Error("rowGetNum missing should be 0")
	}
	if rowGetNum(nil, "any") != 0 {
		t.Error("rowGetNum nil row should be 0")
	}
}

func TestEstatusClass(t *testing.T) {
	tests := map[string]string{
		"":                         "bg-yellow-500/20 text-yellow-400",
		"FIRMADO":                  "bg-emerald-500/20 text-emerald-400",
		"firmado":                  "bg-emerald-500/20 text-emerald-400",
		"PENDIENTE":                "bg-yellow-500/20 text-yellow-400",
		"DEVUELTO PARA CORRECCIÓN": "bg-yellow-500/20 text-yellow-400",
		"DEVUELTO SIN FIRMA":       "bg-yellow-500/20 text-yellow-400",
		"DESCONOCIDO":              "bg-gray-500/20 text-gray-400",
	}
	for input, want := range tests {
		got := estatusClass(input)
		if got != want {
			t.Errorf("estatusClass(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestEtiquetaEstatusYBadge(t *testing.T) {
	catalogs := map[string][]CatalogoItem{
		"estatus_detalle": {
			{ID: 1, Nombre: "PENDIENTE", Visualizacion: "pendiente"},
			{ID: 2, Nombre: "FIRMADO", Visualizacion: "firmado"},
			{ID: 3, Nombre: "DEVUELTO PARA CORRECCIÓN", Visualizacion: "pendiente"},
			{ID: 4, Nombre: "DEVUELTO SIN FIRMA", Visualizacion: "pendiente"},
			{ID: 5, Nombre: "SE ENTREGA CON LA FIRMA", Visualizacion: "firmado"},
			{ID: 7, Nombre: "SE RECIBE PARA LA FIRMA", Visualizacion: "pendiente"},
			{ID: 8, Nombre: "EN TRAMITE"},
		},
	}
	etiquetas := map[string]string{
		"PENDIENTE":                "Pendiente",
		"FIRMADO":                  "Firmado",
		"DEVUELTO PARA CORRECCIÓN": "Devuelto para corrección",
		"DEVUELTO SIN FIRMA":       "Devuelto sin firma",
		"SE ENTREGA CON LA FIRMA":  "Firmado",
		"SE RECIBE PARA LA FIRMA":  "Pendiente",
		"EN TRAMITE":               "EN TRAMITE",
		"NO APLICA":                "NO APLICA",
		"":                         "",
	}
	for nombre, want := range etiquetas {
		if got := etiquetaEstatus(catalogs, nombre); got != want {
			t.Errorf("etiquetaEstatus(%q) = %q, want %q", nombre, got, want)
		}
	}
	badges := map[string]string{
		"PENDIENTE":                "bg-yellow-500/20 text-yellow-400",
		"FIRMADO":                  "bg-emerald-500/20 text-emerald-400",
		"DEVUELTO PARA CORRECCIÓN": "bg-yellow-500/20 text-yellow-400",
		"DEVUELTO SIN FIRMA":       "bg-yellow-500/20 text-yellow-400",
		"SE ENTREGA CON LA FIRMA":  "bg-emerald-500/20 text-emerald-400",
		"EN TRAMITE":               "bg-gray-500/20 text-gray-400",
		"":                         "bg-gray-500/20 text-gray-400",
	}
	for nombre, want := range badges {
		if got := estatusBadge(catalogs, nombre); got != want {
			t.Errorf("estatusBadge(%q) = %q, want %q", nombre, got, want)
		}
	}
	if got := estatusBadge(nil, "PENDIENTE"); got != "bg-gray-500/20 text-gray-400" {
		t.Errorf("estatusBadge(nil, PENDIENTE) = %q, want gray", got)
	}
	if got := etiquetaEstatus(nil, "PENDIENTE"); got != "PENDIENTE" {
		t.Errorf("etiquetaEstatus(nil, PENDIENTE) = %q, want crudo", got)
	}
}

func TestFormatNumGo(t *testing.T) {
	tests := []struct {
		input interface{}
		want  string
	}{
		{nil, ""},
		{float64(0), ""},
		{float64(1234.56), "1.234,56"},
		{int64(5000000), "5.000.000,00"},
		{"", ""},
		{"0", ""},
		{"1234.56", "1.234,56"},
		{"notanumber", "notanumber"},
		{int(42), "42,00"},
		{true, "true"},
	}
	for _, tt := range tests {
		got := formatNumGo(tt.input)
		if got != tt.want {
			t.Errorf("formatNumGo(%v) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestParseSpanishNumber(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"1.500,75", "1500.75"},
		{"1,500.75", "1.50075"}, // removes all commas
		{"42", "42"},
		{"3,1416", "3.1416"},
		{"", ""},
		{"sin coma", "sin coma"},
	}
	for _, tt := range tests {
		got := parseSpanishNumber(tt.input)
		if got != tt.want {
			t.Errorf("parseSpanishNumber(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}

func TestJsonEncode(t *testing.T) {
	tests := []struct {
		input interface{}
		check string
	}{
		{map[string]string{"key": "value"}, `"key":"value"`},
		{[]int{1, 2, 3}, `[1,2,3]`},
		{map[string]string{"html": "</script>"}, `\u003c/script\u003e`},
	}
	for _, tt := range tests {
		got := string(jsonEncode(tt.input))
		if !strings.Contains(got, tt.check) {
			t.Errorf("jsonEncode(%v): expected to contain %q, got %q", tt.input, tt.check, got)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("hello world", 5); got != "hello..." {
		t.Errorf("truncate = %q, want hello...", got)
	}
	if got := truncate("hi", 10); got != "hi" {
		t.Errorf("truncate short = %q", got)
	}
	if got := truncate("", 5); got != "" {
		t.Errorf("truncate empty = %q", got)
	}
}

func TestIsSelected(t *testing.T) {
	if !isSelected(1, "1") {
		t.Error("isSelected(1, \"1\") should be true")
	}
	if isSelected(2, "1") {
		t.Error("isSelected(2, \"1\") should be false")
	}
	if !isSelected("text", "text") {
		t.Error("isSelected(\"text\", \"text\") should be true")
	}
}

func TestDefaultVal(t *testing.T) {
	if defaultVal(nil, "fallback") != "fallback" {
		t.Error("defaultVal(nil) failed")
	}
	if defaultVal("real", "fallback") != "real" {
		t.Error("defaultVal(real) failed")
	}
}

// --- Handler helpers ---

func TestModuloDesdeRequest_Default(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/registro", nil)
	modulo, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		t.Error("moduloDesdeRequest should return ok=true for default module")
	}
	if modulo != "expedientes" {
		t.Errorf("default module = %q, want expedientes", modulo)
	}
	if cfg.Tabla == "" {
		t.Error("cfg.Tabla should not be empty for expedientes")
	}
}

func TestModuloDesdeRequest_Explicit(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/registro?modulo=memorandums", nil)
	modulo, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		t.Error("moduloDesdeRequest should return ok=true for memorandums")
	}
	if modulo != "memorandums" {
		t.Errorf("module = %q, want memorandums", modulo)
	}
	if cfg.Tabla == "" {
		t.Error("cfg.Tabla should not be empty")
	}
}

func TestModuloDesdeRequest_Invalid(t *testing.T) {
	r := httptest.NewRequest("GET", "/api/registro?modulo=inexistente", nil)
	_, _, ok := moduloDesdeRequest(r)
	if ok {
		t.Error("moduloDesdeRequest should return ok=false for invalid module")
	}
}

func TestUnifiedCatalogFilters_Coverage(t *testing.T) {
	if _, ok := UnifiedCatalogFilters["id_gerencia"]; !ok {
		t.Error("UnifiedCatalogFilters missing id_gerencia")
	}
	if _, ok := UnifiedCatalogFilters["id_estatus"]; !ok {
		t.Error("UnifiedCatalogFilters missing id_estatus")
	}
	if len(UnifiedCatalogFilters) != 12 {
		t.Errorf("UnifiedCatalogFilters has %d entries, expected 12", len(UnifiedCatalogFilters))
	}
}

func TestRutaProcesosUndoSequenceHTTP(t *testing.T) {
	app := testApp(t)
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}
	server := httptest.NewServer(h)
	defer server.Close()

	postForm := func(path string, data string) string {
		t.Helper()
		resp, err := http.Post(server.URL+path, "application/x-www-form-urlencoded", strings.NewReader(data))
		if err != nil {
			t.Fatalf("POST %s failed: %v", path, err)
		}
		defer resp.Body.Close()
		buf := new(strings.Builder)
		io.Copy(buf, resp.Body)
		return buf.String()
	}

	// 1. Crear Hoja
	res1 := postForm("/api/ruta-procesos-hoja-crear", "nombre=Junio+2026")
	t.Logf("Crear Hoja: %s", res1)

	// 2. Crear Junta
	res2 := postForm("/api/ruta-procesos-junta-crear", "id_hoja=1&numero=1&consecutiva=0&fecha=2026-08-01&nombre=JUNTA+DIRECTIVA")
	t.Logf("Crear Junta: %s", res2)

	// 3. Crear Proceso
	res3 := postForm("/api/ruta-procesos-proceso-agregar", "id_junta=1&numero=1&proceso=Proceso+1")
	t.Logf("Crear Proceso: %s", res3)

	// 4. Cambiar fecha de Junta
	res4 := postForm("/api/ruta-procesos-junta-actualizar", "id=1&nombre=JUNTA+DIRECTIVA&numero=1&consecutiva=0&fecha=2026-08-05")
	t.Logf("Actualizar Junta: %s", res4)

	// Log de la tabla ruta_procesos_historico
	rows, _ := app.db.Query("SELECT id, action FROM ruta_procesos_historico ORDER BY id ASC")
	for rows.Next() {
		var id int
		var act string
		rows.Scan(&id, &act)
		t.Logf("Historial ID=%d Action=%s", id, act)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}
	rows.Close()

	// 5. Primer Undo (debería deshacer fecha)
	resUndo1 := postForm("/api/ruta-procesos-undo", "")
	t.Logf("Undo 1: %s", resUndo1)

	// Verificar estado de la junta y procesos en DB después de Undo 1
	var fechaActual string
	app.db.QueryRow("SELECT fecha FROM ruta_procesos_junta WHERE id=1").Scan(&fechaActual)
	var procCount int
	app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id_junta=1").Scan(&procCount)
	t.Logf("Después de Undo 1 -> Junta fecha: %s (esperado 2026-08-01), Proceso count: %d (esperado 1)", fechaActual, procCount)

	// 6. Segundo Undo (debería deshacer proceso)
	resUndo2 := postForm("/api/ruta-procesos-undo", "")
	t.Logf("Undo 2: %s", resUndo2)

	app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id_junta=1").Scan(&procCount)
	t.Logf("Después de Undo 2 -> Proceso count: %d (esperado 0)", procCount)
}
