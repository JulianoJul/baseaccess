package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// testAppPendientesModulo abre una BD aplicando el esquema base y TODAS las
// migraciones, con un expediente pendiente y una vacación pendiente, ambas
// en la hoja activa 1.
func testAppPendientesModulo(t *testing.T) *App {
	t.Helper()
	path := t.TempDir() + "/pendientes.db"
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations: %v", err)
	}
	app := &App{db: db}
	if _, err := app.db.Exec(`INSERT OR IGNORE INTO cat_estatus_detalle (id, nombre) VALUES (900, 'EN TRAMITE')`); err != nil {
		t.Fatalf("insertar estatus no-FIRMADO: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO expedientes (solped, id_estatus, id_hoja) VALUES ('EXP-PEND-1', 1, 1)`); err != nil {
		t.Fatalf("insertar expediente pendiente: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO vacaciones (anio, id_estatus, id_hoja) VALUES (2026, 900, 1)`); err != nil {
		t.Fatalf("insertar vacación pendiente: %v", err)
	}
	return app
}

func pendientesPorModulo(filas []Row) map[string]int {
	counts := make(map[string]int)
	for _, fila := range filas {
		counts[rowGetStr(fila, "modulo")]++
	}
	return counts
}

func TestObtenerDocumentosPendientesTodosLosModulos(t *testing.T) {
	app := testAppPendientesModulo(t)

	filas, err := app.ObtenerDocumentosPendientes("")
	if err != nil {
		t.Fatalf("ObtenerDocumentosPendientes(\"\"): %v", err)
	}
	counts := pendientesPorModulo(filas)
	if counts["expedientes"] != 1 || counts["vacaciones"] != 1 {
		t.Fatalf("pendientes por módulo = %v, want expedientes 1 y vacaciones 1", counts)
	}
}

func TestObtenerDocumentosPendientesPorModulo(t *testing.T) {
	app := testAppPendientesModulo(t)

	filas, err := app.ObtenerDocumentosPendientes("expedientes")
	if err != nil {
		t.Fatalf("ObtenerDocumentosPendientes(\"expedientes\"): %v", err)
	}
	if len(filas) != 1 || rowGetStr(filas[0], "modulo") != "expedientes" || rowGetStr(filas[0], "solped_equiv") != "EXP-PEND-1" {
		t.Fatalf("expedientes devolvió %v, want solo el expediente EXP-PEND-1", filas)
	}

	filas, err = app.ObtenerDocumentosPendientes("vacaciones")
	if err != nil {
		t.Fatalf("ObtenerDocumentosPendientes(\"vacaciones\"): %v", err)
	}
	if len(filas) != 1 || rowGetStr(filas[0], "modulo") != "vacaciones" {
		t.Fatalf("vacaciones devolvió %v, want solo la vacación", filas)
	}
}

func TestObtenerDocumentosPendientesModuloInvalido(t *testing.T) {
	app := testAppPendientesModulo(t)

	if _, err := app.ObtenerDocumentosPendientes("noexiste"); err == nil || err.Error() != "modulo invalido" {
		t.Fatalf("ObtenerDocumentosPendientes(\"noexiste\") err = %v, want 'modulo invalido'", err)
	}
}

func TestPendientesEndpointFiltraPorModulo(t *testing.T) {
	app := testAppPendientesModulo(t)
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/pendientes?modulo=expedientes", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/pendientes?modulo=expedientes status = %d, body = %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, "EXP-PEND-1") || strings.Contains(body, "EN TRAMITE") {
		t.Fatalf("GET /api/pendientes?modulo=expedientes body = %s, want solo el expediente", body)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/pendientes", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/pendientes status = %d, body = %s", w.Code, w.Body.String())
	}
	body = w.Body.String()
	if !strings.Contains(body, "EXP-PEND-1") || !strings.Contains(body, "EN TRAMITE") {
		t.Fatalf("GET /api/pendientes body = %s, want expediente y vacación", body)
	}

	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/pendientes?modulo=noexiste", nil))
	if w.Code != http.StatusBadRequest {
		t.Fatalf("GET /api/pendientes?modulo=noexiste status = %d, body = %s", w.Code, w.Body.String())
	}
}
