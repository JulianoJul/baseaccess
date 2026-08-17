package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/xuri/excelize/v2"
)

func testAppExpedienteFrentes(t *testing.T) *App {
	t.Helper()
	path := t.TempDir() + "/expediente-frentes.db"
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	for version := 1; version <= currentSchemaVersion; version++ {
		content, err := migrationFS.ReadFile(fmt.Sprintf("data/sql/migrations/%03d.sql", version))
		if err != nil {
			t.Fatalf("leer migración %d: %v", version, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("ejecutar migración %d: %v", version, err)
		}
	}
	return &App{db: db, dbPath: path}
}

func expedienteFrentesJSON(empresaB, empresaC int64, bsB, bsC, usdB, usdC float64) string {
	return fmt.Sprintf(`[
		{"orden":2,"id_empresa":%d,"monto_adjudicado_bs":%g,"monto_adjudicado_usd":%g},
		{"orden":3,"id_empresa":%d,"monto_adjudicado_bs":%g,"monto_adjudicado_usd":%g}
	]`, empresaB, bsB, usdB, empresaC, bsC, usdC)
}

func assertExpedienteFrentes(t *testing.T, app *App, id int64, want map[int][]interface{}) {
	t.Helper()
	rows, err := queryRowsWith(app.db, `SELECT orden, id_empresa, monto_adjudicado_bs, monto_adjudicado_usd
		FROM expediente_frentes_adicionales WHERE id_expediente = ? ORDER BY orden`, id)
	if err != nil {
		t.Fatalf("leer frentes adicionales: %v", err)
	}
	if len(rows) != len(want) {
		t.Fatalf("cantidad de frentes = %d, want %d: %v", len(rows), len(want), rows)
	}
	for _, row := range rows {
		orden := undoInt(row["orden"])
		values, ok := want[orden]
		if !ok {
			t.Fatalf("orden inesperado %d: %v", orden, rows)
		}
		if got := undoInt(row["id_empresa"]); got != undoInt(values[0]) {
			t.Errorf("frente %d empresa = %d, want %d", orden, got, undoInt(values[0]))
		}
		gotBs, _ := localizedNumber(row["monto_adjudicado_bs"])
		wantBs, _ := localizedNumber(values[1])
		if gotBs != wantBs {
			t.Errorf("frente %d monto Bs = %v, want %v", orden, gotBs, wantBs)
		}
		gotUsd, _ := localizedNumber(row["monto_adjudicado_usd"])
		wantUsd, _ := localizedNumber(values[2])
		if gotUsd != wantUsd {
			t.Errorf("frente %d monto USD = %v, want %v", orden, gotUsd, wantUsd)
		}
	}
}

func TestExpedienteFrentesCrearActualizarUndoPapelera(t *testing.T) {
	app := testAppExpedienteFrentes(t)

	initialJSON := expedienteFrentesJSON(2, 3, 345, 567, 45, 67)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":                   "FRENTES-01",
		"id_estatus":               1,
		"id_empresa":               1,
		"monto_adjudicado_bs":      123,
		"monto_adjudicado_usd":     12,
		expedienteFrentesJSONField: initialJSON,
	})
	if err != nil {
		t.Fatalf("crear expediente: %v", err)
	}
	assertExpedienteFrentes(t, app, id, map[int][]interface{}{
		2: {int64(2), 345.0, 45.0},
		3: {int64(3), 567.0, 67.0},
	})

	loaded, err := app.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("cargar expediente: %v", err)
	}
	loadedFrentes, ok := loaded["frentes_adicionales"].([]Row)
	if !ok || len(loadedFrentes) != 2 || undoInt(loadedFrentes[0]["orden"]) != 2 || undoInt(loadedFrentes[1]["orden"]) != 3 {
		t.Fatalf("frentes cargados inesperados: %#v", loaded["frentes_adicionales"])
	}

	updatedJSON := expedienteFrentesJSON(3, 2, 999, 888, 111, 222)
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{
		"id_expediente":            id,
		"solped":                   "FRENTES-01-ACTUALIZADO",
		"id_estatus":               1,
		"id_empresa":               1,
		"monto_adjudicado_bs":      123,
		"monto_adjudicado_usd":     12,
		expedienteFrentesJSONField: updatedJSON,
	}); err != nil {
		t.Fatalf("actualizar expediente: %v", err)
	}
	assertExpedienteFrentes(t, app, id, map[int][]interface{}{
		2: {int64(3), 999.0, 111.0},
		3: {int64(2), 888.0, 222.0},
	})

	history, err := app.ObtenerHistorialFila("expedientes", int(id))
	if err != nil {
		t.Fatalf("leer historial: %v", err)
	}
	if len(history) == 0 || rowGetStr(history[len(history)-1], "frentes_adicionales") == "" {
		t.Fatalf("el historial no contiene snapshot de frentes: %#v", history)
	}

	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatalf("deshacer actualización: %v", err)
	}
	assertExpedienteFrentes(t, app, id, map[int][]interface{}{
		2: {int64(2), 345.0, 45.0},
		3: {int64(3), 567.0, 67.0},
	})
	if _, err := app.RedoModulo("expedientes"); err != nil {
		t.Fatalf("rehacer actualización: %v", err)
	}
	assertExpedienteFrentes(t, app, id, map[int][]interface{}{
		2: {int64(3), 999.0, 111.0},
		3: {int64(2), 888.0, 222.0},
	})

	if err := app.EliminarFila("expedientes", id); err != nil {
		t.Fatalf("eliminar expediente: %v", err)
	}
	items, err := app.PapeleraListar()
	if err != nil || len(items) != 1 {
		t.Fatalf("papelera = %#v, err=%v", items, err)
	}
	if err := app.PapeleraRestaurar(items[0].ID); err != nil {
		t.Fatalf("restaurar expediente desde papelera: %v", err)
	}
	assertExpedienteFrentes(t, app, id, map[int][]interface{}{
		2: {int64(3), 999.0, 111.0},
		3: {int64(2), 888.0, 222.0},
	})
}

func TestExpedienteFrentesExportaColumnasExistentes(t *testing.T) {
	app := testAppExpedienteFrentes(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":                   "EXPORT-FRENTES",
		"id_estatus":               1,
		"id_empresa":               1,
		"monto_adjudicado_bs":      123,
		"monto_adjudicado_usd":     45,
		expedienteFrentesJSONField: `[ {"orden":2,"id_empresa":2,"monto_adjudicado_bs":345,"monto_adjudicado_usd":67} ]`,
	})
	if err != nil {
		t.Fatalf("crear expediente para exportación: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id de expediente inválido: %d", id)
	}

	h := &TemplateHandler{app: app}
	r := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo=expedientes&columnas=empresa_adjudicada,monto_adjudicado_bs,monto_adjudicado_usd", nil)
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
	rows, err := book.GetRows("Control Docs. Presidencia")
	if err != nil {
		t.Fatalf("leer filas exportadas: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("filas exportadas = %d: %#v", len(rows), rows)
	}
	want := []string{
		"Empresa Adjudicada",
		"Monto Adjudicado Bs",
		"Monto Adjudicado Usd",
	}
	for i := range want {
		if rows[0][i] != want[i] {
			t.Fatalf("encabezado %d = %q, want %q", i, rows[0][i], want[i])
		}
	}
	if rows[1][0] != "Frente A: CORPORACIÓN ALFA INDUSTRIAL, C.A. / Frente B: TRANSPORTE Y LOGÍSTICA BETA, C.A." {
		t.Errorf("empresa exportada = %q", rows[1][0])
	}
	if rows[1][1] != "Frente A: 123 / Frente B: 345" || rows[1][2] != "Frente A: 45 / Frente B: 67" {
		t.Errorf("montos exportados = %#v", rows[1][1:])
	}
}

func TestExpedienteFrentesValidaJSONYEmpresas(t *testing.T) {
	app := testAppExpedienteFrentes(t)
	for name, raw := range map[string]string{
		"orden duplicado": `[{"orden":2},{"orden":2}]`,
		"monto negativo":  `[{"orden":2,"monto_adjudicado_bs":-1}]`,
		"monto texto":     `[{"orden":2,"monto_adjudicado_bs":"1"}]`,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := app.GuardarFila("expedientes", map[string]interface{}{
				"solped":                   "INVALIDO-" + name,
				"id_estatus":               1,
				expedienteFrentesJSONField: raw,
			}); err == nil {
				t.Fatal("se esperaba rechazo de frentes inválidos")
			}
		})
	}
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":                   "EMPRESA-INVALIDA",
		"id_estatus":               1,
		expedienteFrentesJSONField: `[{"orden":2,"id_empresa":999999}]`,
	}); err == nil {
		t.Fatal("se esperaba rechazo de empresa inexistente")
	}
}

func TestExpedienteFrentesJSONDeUndoEsReconstruible(t *testing.T) {
	app := testAppExpedienteFrentes(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":                   "JSON-UNDO",
		"id_estatus":               1,
		expedienteFrentesJSONField: expedienteFrentesJSON(2, 3, 10, 20, 1, 2),
	})
	if err != nil {
		t.Fatalf("crear: %v", err)
	}
	var after string
	if err := app.db.QueryRow(`SELECT after_state FROM app_undo_entries WHERE entity_id = ?`, strconv.FormatInt(id, 10)).Scan(&after); err != nil {
		t.Fatalf("leer estado Undo: %v", err)
	}
	var state appUndoState
	if err := json.Unmarshal([]byte(after), &state); err != nil {
		t.Fatalf("decodificar estado Undo: %v", err)
	}
	if len(state.FrentesAdicionales) != 2 {
		t.Fatalf("frentes en estado Undo = %#v", state.FrentesAdicionales)
	}
}
