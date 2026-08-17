package main

import (
	"bytes"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// Construye una BD en user_version=19 con el historial de recobros ANTES de
// fechas_adicionales (estado que existía con la 006) y verifica que la
// migración 020 la lleva a v20: añade la columna a recobros/hist_recobros,
// elimina los triggers de costo forzado y reemplaza la vista.
func TestMigration020RecobrosCostoManualYFechasAdicionales(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recobros-v19.db")
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	for i := 1; i <= 9; i++ {
		content, err := os.ReadFile(fmt.Sprintf("data/sql/migrations/%03d.sql", i))
		if err != nil {
			t.Fatalf("leer migración %03d: %v", i, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("ejecutar migración %03d: %v", i, err)
		}
	}
	if _, err := db.Exec(`PRAGMA user_version = 9`); err != nil {
		t.Fatal(err)
	}
	// El trigger de costo de la 006 está activo en v9: aborta el insert con un
	// costo que no cumple la fórmula.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus)
		VALUES ('V19', 10, 5, 2, 999, 1)`); err == nil {
		t.Fatal("en v9 el trigger de costo debía abortar el insert con costo manual")
	}
	// Con el costo canónico el registro sí se acepta en v9.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, id_estatus)
		VALUES ('V19', 10, 5, 2, 13, 1)`); err != nil {
		t.Fatalf("insertar recobro v19 con costo canónico: %v", err)
	}
	var costoV19 float64
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM recobros WHERE asunto = 'V19'`).Scan(&costoV19); err != nil {
		t.Fatal(err)
	}
	if costoV19 != 13 {
		t.Fatalf("en v9 el costo = %v, want 13", costoV19)
	}

	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations desde v9: %v", err)
	}

	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}

	// fechas_adicionales añadida por la guardia en ambas tablas.
	for _, table := range []string{"recobros", "hist_recobros"} {
		var typeName string
		if err := db.QueryRow(`SELECT type FROM pragma_table_info(?) WHERE name = 'fechas_adicionales'`, table).Scan(&typeName); err != nil {
			t.Fatalf("%s no tiene fechas_adicionales: %v", table, err)
		}
		if typeName != "TEXT" {
			t.Fatalf("%s.fechas_adicionales affinity = %q, want TEXT", table, typeName)
		}
	}

	// Triggers de costo forzado eliminados; los de auditoría siguen.
	for _, trigger := range []string{"trg_rec_validar_costo_insert", "trg_rec_validar_costo_update",
		"trg_hist_rec_validar_costo_insert", "trg_hist_rec_validar_costo_update"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("trigger %s sigue existiendo tras la 020", trigger)
		}
	}
	for _, trigger := range []string{"trg_rec_inicial", "trg_rec_auditoria"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("trigger %s ausente tras la 020", trigger)
		}
	}

	// El costo manual se guarda tal cual y el historial lo conserva con
	// fechas_adicionales.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, fechas_adicionales, id_estatus)
		VALUES ('V20', 10, 5, 2, 777, '[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-15"}]', 1)`); err != nil {
		t.Fatalf("insertar recobro v20: %v", err)
	}
	var costoV20 float64
	var fechasExtra string
	if err := db.QueryRow(`SELECT costo_servicio_usd, fechas_adicionales FROM hist_recobros WHERE id_recobro = (SELECT id_recobro FROM recobros WHERE asunto = 'V20')`).Scan(&costoV20, &fechasExtra); err != nil {
		t.Fatal(err)
	}
	if costoV20 != 777 {
		t.Fatalf("historial conservó costo %v, want 777 (manual)", costoV20)
	}
	if fechasExtra != `[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-15"}]` {
		t.Fatalf("historial no conservó fechas_adicionales: %q", fechasExtra)
	}

	// La vista usa el costo guardado y expone fechas_adicionales.
	var costoVista float64
	var fechasVista string
	if err := db.QueryRow(`SELECT costo_servicio_usd, fechas_adicionales FROM vw_reporte_recobros WHERE asunto = 'V20'`).Scan(&costoVista, &fechasVista); err != nil {
		t.Fatal(err)
	}
	if costoVista != 777 || fechasVista != `[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-15"}]` {
		t.Fatalf("vista = costo %v fechas %q, want 777 con fechas", costoVista, fechasVista)
	}

	// Un UPDATE con costo manual (no fórmula) ya no se rechaza.
	if _, err := db.Exec(`UPDATE recobros SET costo_servicio_usd = 1.23 WHERE asunto = 'V19'`); err != nil {
		t.Fatalf("UPDATE con costo manual rechazado: %v", err)
	}
	var costoManual float64
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM recobros WHERE asunto = 'V19'`).Scan(&costoManual); err != nil {
		t.Fatal(err)
	}
	if costoManual != 1.23 {
		t.Fatalf("costo manual = %v, want 1.23", costoManual)
	}
}

func periodoFechasJSON(n int) string {
	partes := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		partes = append(partes, fmt.Sprintf(`{"fecha_inicio":"2026-01-%02d"}`, i))
	}
	return "[" + strings.Join(partes, ",") + "]"
}

func TestParseRecobroFechasJSON(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantLen int
		wantErr bool
	}{
		{"vacío", "", 0, false},
		{"array vacío", "[]", 0, false},
		{"un periodo", `[{"fecha_inicio":"2026-01-01","fecha_final":"2026-01-31"}]`, 1, false},
		{"fechas opcionales", `[{"fecha_inicio":""},{"fecha_final":""},{"fecha_inicio":"2026-03-01"}]`, 3, false},
		{"sin llaves", `[{"fecha_inicio":null,"fecha_final":null}]`, 1, false},
		{"no array", `{"fecha_inicio":"2026-01-01"}`, 0, true},
		{"malformado", `[{fecha_inicio]`, 0, true},
		{"formato inválido", `[{"fecha_inicio":"01/01/2026"}]`, 0, true},
		{"año inválido", `[{"fecha_inicio":"0002-03-03"}]`, 0, true},
		{"fecha_final inválida", `[{"fecha_final":"2026-13-40"}]`, 0, true},
		{"9 adicionales", periodoFechasJSON(9), 9, false},
		{"10 adicionales", periodoFechasJSON(10), 0, true},
		{"11 adicionales", periodoFechasJSON(11), 0, true},
		{"rango invertido en adicional", `[{"fecha_inicio":"2026-03-10","fecha_final":"2026-03-01"}]`, 0, true},
		{"fechas iguales en adicional", `[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-01"}]`, 1, false},
		{"solo fecha_final en adicional", `[{"fecha_final":"2026-03-31"}]`, 1, false},
		{"ambos vacíos en adicional", `[{"fecha_inicio":"","fecha_final":""}]`, 1, false},
		{"año 0002 en adicional", `[{"fecha_inicio":"0002-03-03","fecha_final":"0002-03-04"}]`, 0, true},
		{"formato dd/mm/aaaa en adicional", `[{"fecha_inicio":"01/01/2026","fecha_final":"01/02/2026"}]`, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fechas, err := parseRecobroFechasJSON(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("esperaba error, obtuve %v", fechas)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if len(fechas) != tt.wantLen {
				t.Fatalf("periodos = %d, want %d", len(fechas), tt.wantLen)
			}
		})
	}
}

// El handler debe preservar el costo manual y las fechas adicionales al
// guardar un recobro.
func TestGuardarRecobroConservaFechasAdicionales(t *testing.T) {
	app := testApp(t)
	extra := `[{"fecha_inicio":"2026-02-10","fecha_final":"2026-02-20"},{"fecha_inicio":"2026-03-01"}]`
	wantExtra := `[{"fecha_inicio":"2026-02-10","fecha_final":"2026-02-20"},{"fecha_inicio":"2026-03-01","fecha_final":""}]`
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "FECHAS EXTRA",
		"costo_servicio_usd": 42.5,
		"fechas_adicionales": extra,
		"id_estatus":         1,
	})
	if err != nil {
		t.Fatalf("guardar recobro: %v", err)
	}
	var costo float64
	var fechas string
	if err := app.db.QueryRow(`SELECT costo_servicio_usd, fechas_adicionales FROM recobros WHERE id_recobro = ?`, id).Scan(&costo, &fechas); err != nil {
		t.Fatal(err)
	}
	if costo != 42.5 {
		t.Fatalf("costo = %v, want 42.5", costo)
	}
	if fechas != wantExtra {
		t.Fatalf("fechas_adicionales = %q, want %q", fechas, wantExtra)
	}
	var fechasHist string
	if err := app.db.QueryRow(`SELECT fechas_adicionales FROM hist_recobros WHERE id_recobro = ?`, id).Scan(&fechasHist); err != nil {
		t.Fatal(err)
	}
	if fechasHist != wantExtra {
		t.Fatalf("historial fechas_adicionales = %q, want %q", fechasHist, wantExtra)
	}
}

func TestGuardarRecobroRechazaFechasAdicionalesInvalidas(t *testing.T) {
	app := testApp(t)
	if _, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "JSON INVALIDO",
		"fechas_adicionales": `["periodo"]`,
		"id_estatus":         1,
	}); err == nil {
		t.Fatal("GuardarFila aceptó fechas_adicionales con elementos escalares")
	}
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM recobros WHERE asunto = 'JSON INVALIDO'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("se guardaron %d recobros con JSON inválido", count)
	}
}

// El esquema base (02_modulos_adicionales.sql) ya incluye fechas_adicionales:
// la guardia no debe alterar nada en BDs nuevas.
func TestApplySchemaMigrationsEnBDNuevaCon020(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nueva.db")
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations: %v", err)
	}
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name LIKE 'trg_rec_validar_costo%'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("triggers de costo presentes en BD nueva: %d", count)
	}
}

// GuardarFila rechaza rangos base invertidos, años base inválidos y montos no
// numéricos sin crear fila, historial ni entradas de Undo; una pareja
// incompleta (solo fecha_inicio) sí es válida y una actualización inválida
// conserva la fila original.
func TestGuardarFilaRecobrosValidaRangosBaseYMontos(t *testing.T) {
	app := testApp(t)
	rechazos := []struct {
		name string
		data map[string]interface{}
	}{
		{"rango base invertido", map[string]interface{}{
			"asunto": "RANGO BASE INVERTIDO", "fecha_inicio": "2026-03-10", "fecha_final": "2026-03-01", "id_estatus": 1,
		}},
		{"año base inválido", map[string]interface{}{
			"asunto": "AÑO BASE INVALIDO", "fecha_inicio": "0002-03-03", "fecha_final": "0002-03-04", "id_estatus": 1,
		}},
		{"monto de servicios no numérico", map[string]interface{}{
			"asunto": "SERVICIOS ABC", "servicios": "abc", "id_estatus": 1,
		}},
	}
	for _, tt := range rechazos {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := app.GuardarFila("recobros", tt.data); err == nil {
				t.Fatalf("GuardarFila aceptó %s", tt.name)
			}
		})
	}
	for _, tabla := range []string{"recobros", "hist_recobros", "app_undo_entries"} {
		var count int
		if err := app.db.QueryRow(`SELECT COUNT(*) FROM ` + tabla).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("%s creció a %d filas tras rechazos", tabla, count)
		}
	}

	// Una pareja incompleta con solo fecha_inicio es válida.
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto": "SOLO FECHA INICIO", "fecha_inicio": "2026-01-01", "id_estatus": 1,
	})
	if err != nil {
		t.Fatalf("GuardarFila con solo fecha_inicio: %v", err)
	}
	var inicio string
	if err := app.db.QueryRow(`SELECT strftime('%Y-%m-%d', fecha_inicio) FROM recobros WHERE id_recobro = ?`, id).Scan(&inicio); err != nil {
		t.Fatal(err)
	}
	if inicio != "2026-01-01" {
		t.Fatalf("fecha_inicio = %q, want 2026-01-01", inicio)
	}

	// Una actualización inválida conserva la fila original y no añade
	// historial ni entradas de Undo.
	histAntes, undoAntes := 0, 0
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM hist_recobros`).Scan(&histAntes); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries`).Scan(&undoAntes); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GuardarFila("recobros", map[string]interface{}{
		"id_recobro":   id,
		"asunto":       "SOLO FECHA INICIO",
		"fecha_inicio": "2026-02-10",
		"fecha_final":  "2026-02-01",
		"id_estatus":   1,
	}); err == nil {
		t.Fatal("actualización con rango invertido debía fallar")
	}
	if err := app.db.QueryRow(`SELECT strftime('%Y-%m-%d', fecha_inicio) FROM recobros WHERE id_recobro = ?`, id).Scan(&inicio); err != nil {
		t.Fatal(err)
	}
	if inicio != "2026-01-01" {
		t.Fatalf("fila modificada tras rechazo: fecha_inicio = %q", inicio)
	}
	var hist, undo int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM hist_recobros`).Scan(&hist); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries`).Scan(&undo); err != nil {
		t.Fatal(err)
	}
	if hist != histAntes || undo != undoAntes {
		t.Fatalf("el rechazo mutó el historial (%d→%d) o el undo (%d→%d)", histAntes, hist, undoAntes, undo)
	}
}

// El handler responde HTTP 400 (con success:false) ante rangos de fechas
// inválidos en recobros sin crear registros; el caso válido responde 200.
func TestGuardarRecobroHTTPRangoInvertidoDevuelve400(t *testing.T) {
	app := testApp(t)
	handler := &TemplateHandler{app: app}

	rechazos := []struct {
		name   string
		values url.Values
	}{
		{"rango base invertido", url.Values{
			"asunto":       {"HTTP RANGO INVERTIDO"},
			"fecha_inicio": {"2026-03-10"},
			"fecha_final":  {"2026-03-01"},
			"id_estatus":   {"1"},
		}},
		{"periodo adicional invertido", url.Values{
			"asunto":             {"HTTP ADICIONAL INVERTIDO"},
			"fechas_adicionales": {`[{"fecha_inicio":"2026-03-10","fecha_final":"2026-03-01"}]`},
			"id_estatus":         {"1"},
		}},
	}
	for _, tt := range rechazos {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/api/guardar-expediente?modulo=recobros", strings.NewReader(tt.values.Encode()))
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, r)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: body=%s", w.Code, w.Body.String())
			}
			if !strings.Contains(w.Body.String(), `"success":false`) {
				t.Fatalf("body sin success:false: %s", w.Body.String())
			}
		})
	}
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM recobros`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("se crearon %d recobros con rangos inválidos", count)
	}

	valido := url.Values{
		"asunto":             {"HTTP RECOBRO VALIDO"},
		"fecha_inicio":       {"2026-01-01"},
		"fecha_final":        {"2026-01-31"},
		"fechas_adicionales": {`[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]`},
		"id_estatus":         {"1"},
	}
	r := httptest.NewRequest(http.MethodPost, "/api/guardar-expediente?modulo=recobros", strings.NewReader(valido.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"success":true`) {
		t.Fatalf("caso válido: status=%d body=%s", w.Code, w.Body.String())
	}
	var id int64
	if err := app.db.QueryRow(`SELECT id_recobro FROM recobros WHERE asunto = 'HTTP RECOBRO VALIDO'`).Scan(&id); err != nil {
		t.Fatalf("el recobro válido no se guardó: %v", err)
	}
}

// exportarRecobrosXLSX llama al endpoint de exportación y devuelve las filas
// de la hoja "Recobros" (encabezados incluidos).
func exportarRecobrosXLSX(t *testing.T, app *App, columnas string) [][]string {
	t.Helper()
	h := &TemplateHandler{app: app}
	r := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo=recobros&columnas="+columnas, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", w.Code, w.Body.String())
	}
	book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatalf("abrir exportación: %v", err)
	}
	defer book.Close()
	filas, err := book.GetRows("Recobros")
	if err != nil {
		t.Fatalf("leer filas exportadas: %v", err)
	}
	return filas
}

// La exportación alinea inicio/final sobre los mismos índices: la fecha base
// va primero y cada periodo adicional ocupa una posición, con huecos vacíos.
func TestExportarRecobrosFechasAlineadasEnXLSX(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "EXPORT FECHAS ALINEADAS",
		"fecha_inicio":       "2026-01-01",
		"fecha_final":        "",
		"fechas_adicionales": `[{"fecha_inicio":"","fecha_final":"2026-02-28"},{"fecha_inicio":"2026-03-01","fecha_final":""}]`,
		"id_estatus":         1,
	})
	if err != nil {
		t.Fatalf("crear recobro para exportación: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id de recobro inválido: %d", id)
	}
	filas := exportarRecobrosXLSX(t, app, "fecha_inicio,fecha_final")
	if len(filas) != 2 {
		t.Fatalf("filas exportadas = %d: %#v", len(filas), filas)
	}
	if filas[0][0] != "Fecha Inicio" || filas[0][1] != "Fecha Final" {
		t.Fatalf("encabezados = %#v", filas[0])
	}
	if filas[1][0] != "2026-01-01 /  / 2026-03-01" {
		t.Errorf("columna inicio = %q", filas[1][0])
	}
	if filas[1][1] != " / 2026-02-28 / " {
		t.Errorf("columna final = %q", filas[1][1])
	}
}

// Datos legados corruptos en fechas_adicionales (NULL, vacío, malformado o
// con elementos escalares) no rompen la exportación: se conserva solo la
// fecha base y la respuesta sigue siendo HTTP 200. Se insertan por SQL para
// eludir la normalización de GuardarFila.
func TestExportarRecobrosJSONLegadoCorruptoSoloFechaBase(t *testing.T) {
	casos := []struct {
		name   string
		fechas interface{}
		want   string
	}{
		{"NULL", nil, "2026-01-01"},
		{"cadena vacía", "", "2026-01-01"},
		{"array vacío", "[]", "2026-01-01"},
		{"malformado", "{malformado", "2026-01-01"},
		{"escalar sin comillas", "[periodo]", "2026-01-01"},
		{"array de escalares", `["periodo"]`, "2026-01-01 / "},
	}
	for _, tt := range casos {
		t.Run(tt.name, func(t *testing.T) {
			app := testApp(t)
			if _, err := app.db.Exec(`INSERT INTO recobros (asunto, fecha_inicio, fechas_adicionales, id_estatus) VALUES ('LEGADO', '2026-01-01', ?, 1)`, tt.fechas); err != nil {
				t.Fatalf("insertar recobro legado: %v", err)
			}
			filas := exportarRecobrosXLSX(t, app, "fecha_inicio,fecha_final")
			if len(filas) != 2 {
				t.Fatalf("filas exportadas = %d: %#v", len(filas), filas)
			}
			if filas[1][0] != tt.want {
				t.Fatalf("inicio = %q, want %q", filas[1][0], tt.want)
			}
		})
	}
}

// Fixture v19 antiguo: sin fechas_adicionales en ninguna tabla. La guardia de
// la 020 añade la columna a recobros e hist_recobros, elimina los triggers de
// costo forzado de la 006 y conserva los datos con su costo manual intacto.
func TestMigration020DesdeV19AntiguoSinFechasAdicionales(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recobros-v19-antiguo.db")
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	for i := 1; i <= 18; i++ {
		content, err := os.ReadFile(fmt.Sprintf("data/sql/migrations/%03d.sql", i))
		if err != nil {
			t.Fatalf("leer migración %03d: %v", i, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("ejecutar migración %03d: %v", i, err)
		}
	}
	if _, err := db.Exec(`PRAGMA user_version = 19`); err != nil {
		t.Fatal(err)
	}
	for _, tabla := range []string{"recobros", "hist_recobros"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info(?) WHERE name = 'fechas_adicionales'`, tabla).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("en el fixture v19 antiguo %s ya tenía fechas_adicionales", tabla)
		}
	}
	// Con el costo canónico el trigger de costo de la 006 acepta el insert.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, fecha_inicio, fecha_final, id_estatus)
		VALUES ('V19ANTIGUO', 10, 5, 2, 13, '2026-01-01', '2026-01-31', 1)`); err != nil {
		t.Fatalf("insertar recobro v19 antiguo: %v", err)
	}

	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations desde v19 antiguo: %v", err)
	}

	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}
	for _, tabla := range []string{"recobros", "hist_recobros"} {
		var typeName string
		if err := db.QueryRow(`SELECT type FROM pragma_table_info(?) WHERE name = 'fechas_adicionales'`, tabla).Scan(&typeName); err != nil {
			t.Fatalf("%s no tiene fechas_adicionales tras la 020: %v", tabla, err)
		}
		if typeName != "TEXT" {
			t.Fatalf("%s.fechas_adicionales affinity = %q, want TEXT", tabla, typeName)
		}
	}
	for _, trigger := range []string{"trg_rec_validar_costo_insert", "trg_rec_validar_costo_update",
		"trg_hist_rec_validar_costo_insert", "trg_hist_rec_validar_costo_update"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("trigger %s sigue existiendo tras la 020", trigger)
		}
	}
	for _, trigger := range []string{"trg_rec_inicial", "trg_rec_auditoria"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'trigger' AND name = ?`, trigger).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("trigger %s ausente tras la 020", trigger)
		}
	}

	// El costo manual y las fechas base se preservan sin recalcular.
	var costo float64
	var inicio, final string
	if err := db.QueryRow(`SELECT costo_servicio_usd, strftime('%Y-%m-%d', fecha_inicio), strftime('%Y-%m-%d', fecha_final) FROM recobros WHERE asunto = 'V19ANTIGUO'`).Scan(&costo, &inicio, &final); err != nil {
		t.Fatal(err)
	}
	if costo != 13 || inicio != "2026-01-01" || final != "2026-01-31" {
		t.Fatalf("recobro migrado = costo %v inicio %q final %q, want 13 2026-01-01 2026-01-31", costo, inicio, final)
	}
	var costoVista float64
	var fechasVista sql.NullString
	if err := db.QueryRow(`SELECT costo_servicio_usd, fechas_adicionales FROM vw_reporte_recobros WHERE asunto = 'V19ANTIGUO'`).Scan(&costoVista, &fechasVista); err != nil {
		t.Fatalf("vista tras la 020: %v", err)
	}
	if costoVista != 13 {
		t.Fatalf("vista costo = %v, want 13", costoVista)
	}
	// Tras la 020 ya se aceptan costos manuales y fechas adicionales.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, fechas_adicionales, id_estatus)
		VALUES ('V20ANTIGUO', 10, 5, 2, 777, '[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-15"}]', 1)`); err != nil {
		t.Fatalf("insertar recobro tras migrar: %v", err)
	}
}

// Fixture v19 reciente: recobros ya tiene fechas_adicionales, pero
// hist_recobros no. La guardia de la 020 añade la columna solo a hist_recobros
// y completa la migración (vista y triggers usan NEW.fechas_adicionales).
func TestMigration020DesdeV19RecienteColumnaSoloEnRecobros(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recobros-v19-reciente.db")
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	for i := 1; i <= 18; i++ {
		content, err := os.ReadFile(fmt.Sprintf("data/sql/migrations/%03d.sql", i))
		if err != nil {
			t.Fatalf("leer migración %03d: %v", i, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("ejecutar migración %03d: %v", i, err)
		}
	}
	if _, err := db.Exec(`ALTER TABLE recobros ADD COLUMN fechas_adicionales TEXT`); err != nil {
		t.Fatalf("ALTER TABLE recobros: %v", err)
	}
	if _, err := db.Exec(`PRAGMA user_version = 19`); err != nil {
		t.Fatal(err)
	}
	var enRecobros, enHist int
	if err := db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info('recobros') WHERE name = 'fechas_adicionales'`).Scan(&enRecobros); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info('hist_recobros') WHERE name = 'fechas_adicionales'`).Scan(&enHist); err != nil {
		t.Fatal(err)
	}
	if enRecobros != 1 || enHist != 0 {
		t.Fatalf("fixture v19 reciente: recobros=%d hist_recobros=%d, want 1 y 0", enRecobros, enHist)
	}
	// Pre-migración el costo debe ser canónico (trigger de la 006 activo).
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, fecha_inicio, fecha_final, fechas_adicionales, id_estatus)
		VALUES ('V19RECIENTE', 10, 5, 2, 13, '2026-01-01', '2026-01-31', '[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]', 1)`); err != nil {
		t.Fatalf("insertar recobro v19 reciente: %v", err)
	}

	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations desde v19 reciente: %v", err)
	}
	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}
	for _, tabla := range []string{"recobros", "hist_recobros"} {
		var count int
		if err := db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info(?) WHERE name = 'fechas_adicionales'`, tabla).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 1 {
			t.Fatalf("%s sin fechas_adicionales tras la 020", tabla)
		}
	}
	// La vista expone las fechas del registro pre-migración.
	var fechas string
	if err := db.QueryRow(`SELECT fechas_adicionales FROM vw_reporte_recobros WHERE asunto = 'V19RECIENTE'`).Scan(&fechas); err != nil {
		t.Fatalf("vista tras la 020: %v", err)
	}
	if fechas != `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]` {
		t.Fatalf("vista fechas = %q", fechas)
	}
	// Los triggers de la 020 usan NEW.fechas_adicionales sin error.
	if _, err := db.Exec(`
		INSERT INTO recobros (asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd, fechas_adicionales, id_estatus)
		VALUES ('V20RECIENTE', 10, 5, 2, 777, '[{"fecha_inicio":"2026-03-01","fecha_final":"2026-03-15"}]', 1)`); err != nil {
		t.Fatalf("insertar recobro con fechas tras migrar: %v", err)
	}
	if _, err := db.Exec(`UPDATE recobros SET fechas_adicionales = '[{"fecha_inicio":"2026-04-01"}]' WHERE asunto = 'V20RECIENTE'`); err != nil {
		t.Fatalf("actualizar fechas tras migrar: %v", err)
	}
	var fechasHist string
	if err := db.QueryRow(`SELECT fechas_adicionales FROM hist_recobros WHERE id_recobro = (SELECT id_recobro FROM recobros WHERE asunto = 'V20RECIENTE') ORDER BY id_movimiento DESC LIMIT 1`).Scan(&fechasHist); err != nil {
		t.Fatalf("historial con fechas tras migrar: %v", err)
	}
	if fechasHist != `[{"fecha_inicio":"2026-04-01","fecha_final":""}]` && fechasHist != `[{"fecha_inicio":"2026-04-01"}]` {
		t.Fatalf("historial fechas = %q", fechasHist)
	}
}

// Cambiar únicamente fechas_adicionales dispara el trigger de auditoría (su
// WHEN incluye la columna) y añade una fila nueva a hist_recobros.
func TestGuardarRecobroSoloFechasAdicionalesGeneraHistorial(t *testing.T) {
	app := testApp(t)
	extraA := `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]`
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "HIST SOLO FECHAS",
		"fecha_inicio":       "2026-01-01",
		"fechas_adicionales": extraA,
		"costo_servicio_usd": 55,
		"id_estatus":         1,
	})
	if err != nil {
		t.Fatalf("crear recobro: %v", err)
	}
	var antes int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM hist_recobros WHERE id_recobro = ?`, id).Scan(&antes); err != nil {
		t.Fatal(err)
	}
	if antes != 1 {
		t.Fatalf("historial tras crear = %d, want 1", antes)
	}

	extraB := `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-03-31"}]`
	if _, err := app.GuardarFila("recobros", map[string]interface{}{
		"id_recobro":         id,
		"asunto":             "HIST SOLO FECHAS",
		"fecha_inicio":       "2026-01-01",
		"fechas_adicionales": extraB,
		"costo_servicio_usd": 55,
		"id_estatus":         1,
	}); err != nil {
		t.Fatalf("editar solo fechas_adicionales: %v", err)
	}
	var despues int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM hist_recobros WHERE id_recobro = ?`, id).Scan(&despues); err != nil {
		t.Fatal(err)
	}
	if despues != antes+1 {
		t.Fatalf("historial tras editar fechas = %d, want %d", despues, antes+1)
	}
	var fechasHist string
	if err := app.db.QueryRow(`SELECT fechas_adicionales FROM hist_recobros WHERE id_recobro = ? ORDER BY id_movimiento DESC LIMIT 1`, id).Scan(&fechasHist); err != nil {
		t.Fatal(err)
	}
	if fechasHist != extraB {
		t.Fatalf("historial fechas = %q, want %q", fechasHist, extraB)
	}
	var fechasRow string
	if err := app.db.QueryRow(`SELECT fechas_adicionales FROM recobros WHERE id_recobro = ?`, id).Scan(&fechasRow); err != nil {
		t.Fatal(err)
	}
	if fechasRow != extraB {
		t.Fatalf("recobros fechas = %q, want %q", fechasRow, extraB)
	}
}

// Ciclo completo de Papelera para recobros: eliminar → listar → restaurar →
// reabrir (fechas, costo y documentos_texto intactos) → eliminar de nuevo →
// borrar definitivamente → intentar restaurar falla.
func TestPapeleraRecobrosCicloCompleto(t *testing.T) {
	app := testApp(t)
	extra := `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]`
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "PAPELERA RECOBRO",
		"fecha_inicio":       "2026-01-01",
		"fecha_final":        "2026-01-31",
		"fechas_adicionales": extra,
		"costo_servicio_usd": -123.45,
		"documentos_texto":   "ACTA DE REUNION",
		"id_estatus":         1,
	})
	if err != nil {
		t.Fatalf("crear recobro: %v", err)
	}

	if err := app.EliminarFila("recobros", id); err != nil {
		t.Fatalf("eliminar recobro: %v", err)
	}
	items, err := app.PapeleraListar()
	if err != nil || len(items) != 1 {
		t.Fatalf("papelera = %#v, err=%v", items, err)
	}
	if items[0].Identificador != "PAPELERA RECOBRO" {
		t.Fatalf("identificador = %q, want asunto", items[0].Identificador)
	}

	if err := app.PapeleraRestaurar(items[0].ID); err != nil {
		t.Fatalf("restaurar recobro: %v", err)
	}
	fila, err := app.ObtenerFilaPorId("recobros", int(id))
	if err != nil {
		t.Fatalf("reabrir recobro: %v", err)
	}
	if rowGetStr(fila, "fecha_inicio") != "2026-01-01" || rowGetStr(fila, "fecha_final") != "2026-01-31" {
		t.Fatalf("fechas base tras restaurar: inicio=%q final=%q", rowGetStr(fila, "fecha_inicio"), rowGetStr(fila, "fecha_final"))
	}
	if rowGetStr(fila, "fechas_adicionales") != extra {
		t.Fatalf("fechas_adicionales tras restaurar = %q, want %q", rowGetStr(fila, "fechas_adicionales"), extra)
	}
	if rowGetStr(fila, "costo_servicio_usd") != "-123.45" {
		t.Fatalf("costo tras restaurar = %q, want -123.45", rowGetStr(fila, "costo_servicio_usd"))
	}
	if rowGetStr(fila, "documentos_texto") != "ACTA DE REUNION" {
		t.Fatalf("documentos_texto tras restaurar = %q", rowGetStr(fila, "documentos_texto"))
	}

	if err := app.EliminarFila("recobros", id); err != nil {
		t.Fatalf("segunda eliminación: %v", err)
	}
	items, err = app.PapeleraListar()
	if err != nil || len(items) != 1 {
		t.Fatalf("papelera tras segunda eliminación = %#v, err=%v", items, err)
	}
	if err := app.PapeleraBorrar(items[0].ID); err != nil {
		t.Fatalf("borrar definitivamente: %v", err)
	}
	if err := app.PapeleraRestaurar(items[0].ID); err == nil {
		t.Fatal("restaurar tras borrado definitivo debía fallar")
	}
}

// Undo/Redo de recobros restaura también fechas_adicionales y el costo manual
// negativo, no solo los campos de la matriz CRUD base.
func TestUndoRedoRecobroRestauraFechasAdicionalesYCosto(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":             "UNDO FECHAS",
		"fecha_inicio":       "2026-01-01",
		"fechas_adicionales": `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]`,
		"costo_servicio_usd": -5,
		"id_estatus":         1,
	})
	if err != nil {
		t.Fatalf("crear recobro: %v", err)
	}
	if _, err := app.GuardarFila("recobros", map[string]interface{}{
		"id_recobro":         id,
		"asunto":             "UNDO FECHAS EDITADO",
		"fecha_inicio":       "2026-03-01",
		"fechas_adicionales": `[{"fecha_inicio":"2026-03-15","fecha_final":"2026-03-31"},{"fecha_inicio":"2026-04-01"}]`,
		"costo_servicio_usd": -9.5,
		"id_estatus":         1,
	}); err != nil {
		t.Fatalf("editar recobro: %v", err)
	}
	if _, err := app.UndoModulo("recobros"); err != nil {
		t.Fatalf("undo recobro: %v", err)
	}
	assertRecobroFechasYCosto(t, app, id, "2026-01-01", `[{"fecha_inicio":"2026-02-01","fecha_final":"2026-02-28"}]`, -5)
	if _, err := app.RedoModulo("recobros"); err != nil {
		t.Fatalf("redo recobro: %v", err)
	}
	assertRecobroFechasYCosto(t, app, id, "2026-03-01",
		`[{"fecha_inicio":"2026-03-15","fecha_final":"2026-03-31"},{"fecha_inicio":"2026-04-01","fecha_final":""}]`, -9.5)
}

func assertRecobroFechasYCosto(t *testing.T, app *App, id int64, wantInicio, wantExtra string, wantCosto float64) {
	t.Helper()
	var inicio, extra string
	var costo float64
	if err := app.db.QueryRow(`SELECT strftime('%Y-%m-%d', fecha_inicio), fechas_adicionales, costo_servicio_usd FROM recobros WHERE id_recobro = ?`, id).Scan(&inicio, &extra, &costo); err != nil {
		t.Fatalf("leer recobro %d: %v", id, err)
	}
	if inicio != wantInicio || extra != wantExtra || costo != wantCosto {
		t.Fatalf("recobro = inicio %q fechas %q costo %v, want %q %q %v", inicio, extra, costo, wantInicio, wantExtra, wantCosto)
	}
}
