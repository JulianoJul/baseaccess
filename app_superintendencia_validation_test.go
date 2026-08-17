package main

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
)

func TestGuardarFilaValidaSuperintendenciaEnCreacion(t *testing.T) {
	tests := []struct {
		name      string
		gerencia  interface{}
		super     interface{}
		wantError string
	}{
		{
			name:      "sin gerencia",
			gerencia:  nil,
			super:     1,
			wantError: "debe indicar una gerencia al seleccionar una superintendencia",
		},
		{
			name:      "gerencia no coincide",
			gerencia:  2,
			super:     1,
			wantError: "la superintendencia 1 no pertenece a la gerencia 2",
		},
		{
			name:      "superintendencia inexistente",
			gerencia:  1,
			super:     999999,
			wantError: "la superintendencia 999999 no existe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := testApp(t)
			_, err := app.GuardarFila("expedientes", map[string]interface{}{
				"solped":              "NO-DEBE-GUARDARSE",
				"id_gerencia":         tt.gerencia,
				"id_superintendencia": tt.super,
				"id_estatus":          1,
			})
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, se esperaba %q", err, tt.wantError)
			}
			assertGuardarFilaSinMutaciones(t, app, 0, 0, 0)
		})
	}
}

func TestGuardarFilaValidaSuperintendenciaEnActualizacionSinMutar(t *testing.T) {
	tests := []struct {
		name      string
		gerencia  interface{}
		super     interface{}
		wantError string
	}{
		{
			name:      "sin gerencia",
			gerencia:  nil,
			super:     "1",
			wantError: "debe indicar una gerencia al seleccionar una superintendencia",
		},
		{
			name:      "gerencia no coincide",
			gerencia:  "2",
			super:     "1",
			wantError: "la superintendencia 1 no pertenece a la gerencia 2",
		},
		{
			name:      "superintendencia inexistente",
			gerencia:  int64(1),
			super:     int64(999999),
			wantError: "la superintendencia 999999 no existe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := testApp(t)
			id, err := app.GuardarFila("expedientes", map[string]interface{}{
				"solped":              "ORIGINAL",
				"id_gerencia":         1,
				"id_superintendencia": 1,
				"id_estatus":          1,
			})
			if err != nil {
				t.Fatalf("crear fila inicial: %v", err)
			}
			assertGuardarFilaSinMutaciones(t, app, 1, 1, 1)

			_, err = app.GuardarFila("expedientes", map[string]interface{}{
				"id_expediente":       id,
				"solped":              "ALTERADO",
				"id_gerencia":         tt.gerencia,
				"id_superintendencia": tt.super,
				"id_estatus":          1,
			})
			if err == nil || !strings.Contains(err.Error(), tt.wantError) {
				t.Fatalf("error = %v, se esperaba %q", err, tt.wantError)
			}

			var solped string
			var gerencia, superintendencia int64
			if err := app.db.QueryRow(`SELECT solped, id_gerencia, id_superintendencia FROM expedientes WHERE id_expediente = ?`, id).Scan(&solped, &gerencia, &superintendencia); err != nil {
				t.Fatalf("leer fila después del rechazo: %v", err)
			}
			if solped != "ORIGINAL" || gerencia != 1 || superintendencia != 1 {
				t.Fatalf("fila modificada tras rechazo: solped=%q gerencia=%d superintendencia=%d", solped, gerencia, superintendencia)
			}
			assertGuardarFilaSinMutaciones(t, app, 1, 1, 1)
		})
	}
}

func TestGuardarFilaAceptaParejaValidaEnTodosLosModulos(t *testing.T) {
	validatedModules := 0
	for modulo, cfg := range Modulos {
		if !containsString(cfg.Columnas, "id_gerencia") || !containsString(cfg.Columnas, "id_superintendencia") {
			continue
		}
		validatedModules++
		t.Run(modulo, func(t *testing.T) {
			app := testApp(t)
			_, err := app.GuardarFila(modulo, map[string]interface{}{
				"id_gerencia":         "2",
				"id_superintendencia": "1",
			})
			if err == nil || !strings.Contains(err.Error(), "la superintendencia 1 no pertenece a la gerencia 2") {
				t.Fatalf("error de pareja inválida = %v", err)
			}
			assertValidationCount(t, app.db, `SELECT COUNT(*) FROM `+cfg.Tabla, 0, "filas")
			assertValidationCount(t, app.db, `SELECT COUNT(*) FROM `+cfg.HistorialTabla, 0, "historial de filas")
			assertValidationCount(t, app.db, `SELECT COUNT(*) FROM app_undo_entries`, 0, "historial undo")

			id, err := app.GuardarFila(modulo, map[string]interface{}{
				"id_gerencia":         "1",
				"id_superintendencia": "1",
			})
			if err != nil {
				t.Fatalf("guardar pareja válida: %v", err)
			}
			var gerencia, superintendencia int64
			query := `SELECT id_gerencia, id_superintendencia FROM ` + cfg.Tabla + ` WHERE ` + cfg.IDColumna + ` = ?`
			if err := app.db.QueryRow(query, id).Scan(&gerencia, &superintendencia); err != nil {
				t.Fatalf("leer pareja guardada: %v", err)
			}
			if gerencia != 1 || superintendencia != 1 {
				t.Fatalf("pareja guardada = (%d, %d), se esperaba (1, 1)", gerencia, superintendencia)
			}
			var undoCount int
			if err := app.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries`).Scan(&undoCount); err != nil {
				t.Fatalf("contar historial undo: %v", err)
			}
			if undoCount != 1 {
				t.Fatalf("entradas undo = %d, se esperaba 1", undoCount)
			}
		})
	}
	if validatedModules == 0 {
		t.Fatal("no hay módulos con gerencia y superintendencia")
	}
}

func TestGuardarFilaConservaValidacionDocumental(t *testing.T) {
	app := testApp(t)
	result, err := app.db.Exec(`INSERT INTO cat_documento(nombre, modulo) VALUES ('DOCUMENTO AJENO SUPERINTENDENCIA', 'memorandums')`)
	if err != nil {
		t.Fatalf("crear documento ajeno: %v", err)
	}
	documentoID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("obtener id del documento ajeno: %v", err)
	}

	_, err = app.GuardarFila("expedientes", map[string]interface{}{
		"solped":              "DOCUMENTO-INVALIDO",
		"id_gerencia":         2,
		"id_superintendencia": 1,
	}, []int64{documentoID})
	if err == nil || !strings.Contains(err.Error(), "no pertenece al módulo expedientes") {
		t.Fatalf("error = %v, se esperaba rechazo documental", err)
	}
	assertGuardarFilaSinMutaciones(t, app, 0, 0, 0)
}

func TestGuardarFilaHTTPValidaSuperintendencia(t *testing.T) {
	tests := []struct {
		name      string
		values    url.Values
		wantError string
	}{
		{
			name: "sin gerencia",
			values: url.Values{
				"solped":              {"HTTP-SIN-GERENCIA"},
				"id_superintendencia": {"1"},
			},
			wantError: "debe indicar una gerencia al seleccionar una superintendencia",
		},
		{
			name: "gerencia no coincide",
			values: url.Values{
				"solped":              {"HTTP-NO-COINCIDE"},
				"id_gerencia":         {"2"},
				"id_superintendencia": {"1"},
			},
			wantError: "la superintendencia 1 no pertenece a la gerencia 2",
		},
		{
			name: "superintendencia inexistente",
			values: url.Values{
				"solped":              {"HTTP-INEXISTENTE"},
				"id_gerencia":         {"1"},
				"id_superintendencia": {"999999"},
			},
			wantError: "la superintendencia 999999 no existe",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := testApp(t)
			handler := &TemplateHandler{app: app}
			response := guardarFilaHTTPRequest(handler, tt.values)
			if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), tt.wantError) {
				t.Fatalf("status=%d body=%s, se esperaba %q", response.Code, response.Body.String(), tt.wantError)
			}
			assertGuardarFilaSinMutaciones(t, app, 0, 0, 0)
		})
	}
}

func TestGuardarFilaHTTPAceptaParejaValidaYNoMutaAlRechazarActualizacion(t *testing.T) {
	app := testApp(t)
	handler := &TemplateHandler{app: app}
	created := guardarFilaHTTPRequest(handler, url.Values{
		"solped":              {"HTTP-ORIGINAL"},
		"id_gerencia":         {"1"},
		"id_superintendencia": {"1"},
		"id_documento":        {"1"},
		"id_estatus":          {"1"},
	})
	if created.Code != http.StatusOK {
		t.Fatalf("crear pareja válida: status=%d body=%s", created.Code, created.Body.String())
	}

	var id int64
	if err := app.db.QueryRow(`SELECT id_expediente FROM expedientes WHERE solped = 'HTTP-ORIGINAL'`).Scan(&id); err != nil {
		t.Fatalf("leer fila creada por HTTP: %v", err)
	}
	var documentCount int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM expediente_documentos WHERE id_expediente = ? AND id_documento = 1`, id).Scan(&documentCount); err != nil {
		t.Fatalf("leer documentos de la fila: %v", err)
	}
	if documentCount != 1 {
		t.Fatalf("documentos asociados = %d, se esperaba 1", documentCount)
	}
	assertGuardarFilaSinMutaciones(t, app, 1, 1, 1)

	rejected := guardarFilaHTTPRequest(handler, url.Values{
		"id_expediente":       {strconv.FormatInt(id, 10)},
		"solped":              {"HTTP-ALTERADO"},
		"id_gerencia":         {"2"},
		"id_superintendencia": {"1"},
		"id_estatus":          {"1"},
	})
	if rejected.Code != http.StatusInternalServerError || !strings.Contains(rejected.Body.String(), "no pertenece a la gerencia 2") {
		t.Fatalf("actualización inválida: status=%d body=%s", rejected.Code, rejected.Body.String())
	}

	var solped string
	var gerencia, superintendencia int64
	if err := app.db.QueryRow(`SELECT solped, id_gerencia, id_superintendencia FROM expedientes WHERE id_expediente = ?`, id).Scan(&solped, &gerencia, &superintendencia); err != nil {
		t.Fatalf("leer fila después del rechazo HTTP: %v", err)
	}
	if solped != "HTTP-ORIGINAL" || gerencia != 1 || superintendencia != 1 {
		t.Fatalf("fila modificada tras rechazo HTTP: solped=%q gerencia=%d superintendencia=%d", solped, gerencia, superintendencia)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM expediente_documentos WHERE id_expediente = ? AND id_documento = 1`, id).Scan(&documentCount); err != nil {
		t.Fatalf("leer documentos después del rechazo HTTP: %v", err)
	}
	if documentCount != 1 {
		t.Fatalf("documentos asociados tras rechazo = %d, se esperaba 1", documentCount)
	}
	assertGuardarFilaSinMutaciones(t, app, 1, 1, 1)
}

func guardarFilaHTTPRequest(handler http.Handler, values url.Values) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/guardar-expediente", strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertGuardarFilaSinMutaciones(t *testing.T, app *App, wantRows, wantHistory, wantUndo int) {
	t.Helper()
	assertValidationCount(t, app.db, `SELECT COUNT(*) FROM expedientes`, wantRows, "filas")
	assertValidationCount(t, app.db, `SELECT COUNT(*) FROM historial_movimientos`, wantHistory, "historial de filas")
	assertValidationCount(t, app.db, `SELECT COUNT(*) FROM app_undo_entries`, wantUndo, "historial undo")
}

func assertValidationCount(t *testing.T, db *sql.DB, query string, want int, label string) {
	t.Helper()
	var got int
	if err := db.QueryRow(query).Scan(&got); err != nil {
		t.Fatalf("contar %s: %v", label, err)
	}
	if got != want {
		t.Fatalf("%s = %d, se esperaba %d", label, got, want)
	}
}
