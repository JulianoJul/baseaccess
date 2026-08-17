package main

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestPaginationClampsRenderedCurrentPage(t *testing.T) {
	app := testApp(t)
	for i := 0; i < 11; i++ {
		if _, err := app.db.Exec(`INSERT INTO expedientes DEFAULT VALUES`); err != nil {
			t.Fatalf("seed pagination row: %v", err)
		}
	}
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}
	r := httptest.NewRequest(http.MethodGet, "/api/cambiar-modulo?modulo=expedientes&pagina=999", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !regexp.MustCompile(`id="pagina-actual-val"[^>]*value="2"`).MatchString(w.Body.String()) {
		t.Fatalf("rendered pagination did not clamp to page 2")
	}
}

func TestNativePathValidationIgnoresUploadSizeLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "native.db")
	content := append(append([]byte(nil), sqliteHeader...), bytes.Repeat([]byte{'x'}, 32)...)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write database: %v", err)
	}
	if err := validateSQLiteFile(path, 0, true, true); err != nil {
		t.Fatalf("unlimited native validation: %v", err)
	}
	if err := validateSQLiteFile(path, int64(len(sqliteHeader)), true, true); err == nil || !strings.Contains(err.Error(), "supera el límite") {
		t.Fatalf("limited upload validation error = %v", err)
	}
}

func TestAbrirBDMultipartEnforcesUploadSizeLimit(t *testing.T) {
	t.Setenv(maxUploadEnv, "16")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("dbfile", "large.db")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(append(append([]byte(nil), sqliteHeader...), 'x')); err != nil {
		t.Fatalf("write multipart file: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	h := &TemplateHandler{app: NewApp()}
	r := httptest.NewRequest(http.MethodPost, "/api/abrir-bd", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "supera el límite") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
}

func TestValidateSQLiteFileRejectsInvalidExtensionAndHeader(t *testing.T) {
	dir := t.TempDir()
	wrongExtension := filepath.Join(dir, "database.txt")
	if err := os.WriteFile(wrongExtension, sqliteHeader, 0o600); err != nil {
		t.Fatalf("write wrong-extension file: %v", err)
	}
	if err := validateSQLiteFile(wrongExtension, 0, false, true); err == nil || !strings.Contains(err.Error(), ".db o .sqlite") {
		t.Fatalf("invalid extension error = %v", err)
	}

	wrongHeader := filepath.Join(dir, "database.db")
	if err := os.WriteFile(wrongHeader, []byte("not a sqlite file"), 0o600); err != nil {
		t.Fatalf("write wrong-header file: %v", err)
	}
	if err := validateSQLiteFile(wrongHeader, 0, false, true); err == nil || !strings.Contains(err.Error(), "cabecera SQLite") {
		t.Fatalf("invalid header error = %v", err)
	}
}

func TestCatalogUpdateDeleteRoutes(t *testing.T) {
	app := testApp(t)
	h := &TemplateHandler{app: app}
	id, err := app.GuardarNuevoCatalogo("cat_empresas", "ORIGINAL", map[string]interface{}{"scope": "expedientes"})
	if err != nil {
		t.Fatalf("create catalog value: %v", err)
	}

	request := func(path string, values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	invalid := request("/api/actualizar-catalogo", url.Values{
		"tabla": {"cat_empresas"}, "id": {"1"}, "nombre": {"X"}, "modulo": {"invalido"},
	})
	if invalid.Code != http.StatusBadRequest {
		t.Fatalf("invalid module status = %d, body = %s", invalid.Code, invalid.Body.String())
	}

	updated := request("/api/actualizar-catalogo", url.Values{
		"tabla": {"cat_empresas"}, "id": {strconv.FormatInt(id, 10)}, "nombre": {"ACTUALIZADO"}, "modulo": {"memorandums"},
	})
	if updated.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", updated.Code, updated.Body.String())
	}
	var name string
	if err := app.db.QueryRow(`SELECT nombre FROM cat_empresas WHERE id = ?`, id).Scan(&name); err != nil || name != "ACTUALIZADO" {
		t.Fatalf("updated name = %q, err = %v", name, err)
	}
	var scope string
	if err := app.db.QueryRow(`SELECT scope FROM app_undo_entries ORDER BY id DESC LIMIT 1`).Scan(&scope); err != nil || scope != "module:memorandums" {
		t.Fatalf("update scope = %q, err = %v", scope, err)
	}

	deleted := request("/api/eliminar-catalogo", url.Values{
		"tabla": {"cat_empresas"}, "id": {strconv.FormatInt(id, 10)}, "modulo": {"memorandums"},
	})
	if deleted.Code != http.StatusOK {
		t.Fatalf("delete status = %d, body = %s", deleted.Code, deleted.Body.String())
	}
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, id).Scan(&count); err != nil || count != 0 {
		t.Fatalf("catalog count after delete = %d, err = %v", count, err)
	}
}

func TestDocumentCatalogRoutesEnforceModuleOwnership(t *testing.T) {
	app := testApp(t)
	h := &TemplateHandler{app: app}
	result, err := app.db.Exec(`INSERT INTO cat_documento(nombre, modulo) VALUES ('DOCUMENTO MEMORANDUM', 'memorandums')`)
	if err != nil {
		t.Fatalf("seed foreign document: %v", err)
	}
	foreignID, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("foreign document ID: %v", err)
	}

	request := func(path string, values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(values.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	assertRejected := func(operation string, w *httptest.ResponseRecorder) {
		t.Helper()
		if w.Code < http.StatusBadRequest || !strings.Contains(w.Body.String(), "modulo") {
			t.Fatalf("%s status = %d, body = %s", operation, w.Code, w.Body.String())
		}
	}

	created := request("/api/guardar-catalogo", url.Values{
		"tabla":     {"cat_documento"},
		"nombre":    {"DOCUMENTO AJENO"},
		"extra_col": {"modulo"},
		"extra_val": {"memorandums"},
		"modulo":    {"expedientes"},
	})
	assertRejected("cross-module create", created)
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_documento WHERE nombre = 'DOCUMENTO AJENO'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("cross-module create count = %d, err = %v", count, err)
	}

	updated := request("/api/actualizar-catalogo", url.Values{
		"tabla":  {"cat_documento"},
		"id":     {strconv.FormatInt(foreignID, 10)},
		"nombre": {"DOCUMENTO RENOMBRADO"},
		"modulo": {"expedientes"},
	})
	assertRejected("cross-module update", updated)
	var name string
	if err := app.db.QueryRow(`SELECT nombre FROM cat_documento WHERE id = ?`, foreignID).Scan(&name); err != nil || name != "DOCUMENTO MEMORANDUM" {
		t.Fatalf("foreign document name = %q, err = %v", name, err)
	}

	deleted := request("/api/eliminar-catalogo", url.Values{
		"tabla":  {"cat_documento"},
		"id":     {strconv.FormatInt(foreignID, 10)},
		"modulo": {"expedientes"},
	})
	assertRejected("cross-module delete", deleted)
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_documento WHERE id = ?`, foreignID).Scan(&count); err != nil || count != 1 {
		t.Fatalf("foreign document count after delete = %d, err = %v", count, err)
	}
}

func TestCatalogosRouteReturnsCatalogJSON(t *testing.T) {
	app := testApp(t)
	h := &TemplateHandler{app: app}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/catalogos", nil))

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	var catalogs map[string][]CatalogoItem
	if err := json.Unmarshal(w.Body.Bytes(), &catalogs); err != nil {
		t.Fatalf("decode catalogs: %v", err)
	}
	if len(catalogs) == 0 || len(catalogs["gerencia"]) == 0 {
		t.Fatalf("catalog JSON is empty: %v", catalogs)
	}
}

func TestApplicationAndFormRenderCatalogManagerControls(t *testing.T) {
	app := testApp(t)
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}

	request := func(path string) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, body = %s", path, w.Code, w.Body.String())
		}
		return w.Body.String()
	}
	application := request("/")
	for _, marker := range []string{`id="catalogos-modal"`, `cerrarGestionCatalogos()`, `id="form-modal"`} {
		if !strings.Contains(application, marker) {
			t.Fatalf("application missing catalog/form marker %q", marker)
		}
	}
	if !strings.Contains(application, `@mousedown="if ($event.target === $event.currentTarget) cerrarFormularioSeguro()"`) ||
		!strings.Contains(application, `@click="cerrarFormularioSeguro()"`) {
		t.Fatal("form modal is missing safe close wiring")
	}

	form := request("/api/cargar-expediente?modulo=expedientes")
	if !strings.Contains(form, "Gestionar validaciones") || !strings.Contains(form, "abrirGestionCatalogos()") {
		t.Fatal("form is missing catalog manager control")
	}
	if strings.Contains(form, ">Cancelar</button>") {
		t.Fatal("form unexpectedly renders a Cancelar button")
	}
}

func TestRutaProcesosHTTPUndoRedoStateAndView(t *testing.T) {
	app := testApp(t)
	if _, err := app.db.Exec(`INSERT INTO ruta_procesos_hoja(nombre) VALUES ('BASE')`); err != nil {
		t.Fatalf("seed route sheet: %v", err)
	}
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}

	request := func(method, path string, values url.Values) *httptest.ResponseRecorder {
		t.Helper()
		var body *strings.Reader
		if values == nil {
			body = strings.NewReader("")
		} else {
			body = strings.NewReader(values.Encode())
		}
		r := httptest.NewRequest(method, path, body)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	state := func(w *httptest.ResponseRecorder, wantUndo, wantRedo bool) {
		t.Helper()
		if w.Code != http.StatusOK {
			t.Fatalf("state status = %d, body = %s", w.Code, w.Body.String())
		}
		var got struct {
			CanUndo bool `json:"canUndo"`
			CanRedo bool `json:"canRedo"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode state: %v", err)
		}
		if got.CanUndo != wantUndo || got.CanRedo != wantRedo {
			t.Fatalf("state = (%v, %v), want (%v, %v)", got.CanUndo, got.CanRedo, wantUndo, wantRedo)
		}
	}

	state(request(http.MethodGet, "/api/ruta-procesos-history-status", nil), false, false)
	initialView := request(http.MethodGet, "/api/ruta-procesos", nil)
	initialUndo := regexp.MustCompile(`(?s)<button[^>]*id="btn-ruta-undo"[^>]*>`).FindString(initialView.Body.String())
	initialRedo := regexp.MustCompile(`(?s)<button[^>]*id="btn-ruta-redo"[^>]*>`).FindString(initialView.Body.String())
	if initialView.Code != http.StatusOK || !strings.Contains(initialUndo, "disabled") || !strings.Contains(initialRedo, "disabled") {
		t.Fatalf("initial route controls were not disabled: status = %d", initialView.Code)
	}
	if !strings.Contains(initialUndo, `aria-label="Deshacer última acción de Ruta"`) || !strings.Contains(initialView.Body.String(), `fa-rotate-left`) || !strings.Contains(initialView.Body.String(), `> Deshacer</button>`) {
		t.Fatal("route Undo control is not rendered in Spanish with its icon and accessible label")
	}
	created := request(http.MethodPost, "/api/ruta-procesos-hoja-crear", url.Values{"nombre": {"HTTP UNDO"}})
	if created.Code != http.StatusOK {
		t.Fatalf("create status = %d, body = %s", created.Code, created.Body.String())
	}
	var creation struct {
		ID int `json:"id"`
	}
	if err := json.Unmarshal(created.Body.Bytes(), &creation); err != nil {
		t.Fatalf("decode creation: %v", err)
	}
	state(request(http.MethodGet, "/api/ruta-procesos-history-status", nil), true, false)

	view := request(http.MethodGet, "/api/ruta-procesos?hoja="+strconv.Itoa(creation.ID), nil)
	undoButton := regexp.MustCompile(`(?s)<button[^>]*id="btn-ruta-undo"[^>]*>`).FindString(view.Body.String())
	if view.Code != http.StatusOK || undoButton == "" || strings.Contains(undoButton, "disabled") {
		t.Fatalf("route view did not render enabled Undo: status = %d", view.Code)
	}

	undone := request(http.MethodPost, "/api/ruta-procesos-undo", nil)
	if undone.Code != http.StatusOK {
		t.Fatalf("undo status = %d, body = %s", undone.Code, undone.Body.String())
	}
	state(request(http.MethodGet, "/api/ruta-procesos-history-status", nil), false, true)
	view = request(http.MethodGet, "/api/ruta-procesos?hoja="+strconv.Itoa(creation.ID), nil)
	redoButton := regexp.MustCompile(`(?s)<button[^>]*id="btn-ruta-redo"[^>]*>`).FindString(view.Body.String())
	if view.Code != http.StatusOK || redoButton == "" || strings.Contains(redoButton, "disabled") || !strings.Contains(view.Body.String(), `>BASE</option>`) {
		t.Fatalf("route view did not stay renderable with enabled Redo: status = %d", view.Code)
	}

	redone := request(http.MethodPost, "/api/ruta-procesos-redo", nil)
	if redone.Code != http.StatusOK {
		t.Fatalf("redo status = %d, body = %s", redone.Code, redone.Body.String())
	}
	state(request(http.MethodGet, "/api/ruta-procesos-history-status", nil), true, false)
}

func TestUndoRedoFrontendContextsAreSeparated(t *testing.T) {
	js, err := os.ReadFile("web/static/vendor/alpine-app.js")
	if err != nil {
		t.Fatalf("read Alpine app: %v", err)
	}
	source := string(js)
	for _, marker := range []string{
		"modals.tiene('modal-ruta')",
		"window.undoFormularioActivo(redo)",
		"window.undoModuloActivo(redo)",
		`input, textarea, select, [contenteditable]:not([contenteditable="false"])`,
	} {
		if !strings.Contains(source, marker) {
			t.Fatalf("missing shortcut context marker %q", marker)
		}
	}

	index, err := os.ReadFile("web/templates/index.html")
	if err != nil {
		t.Fatalf("read index template: %v", err)
	}
	html := string(index)
	formStart := strings.Index(html, `id="form-modal"`)
	formEnd := strings.Index(html, `id="historial-modal"`)
	if formStart < 0 || formEnd <= formStart {
		t.Fatal("form modal boundaries not found")
	}
	formHTML := html[formStart:formEnd]
	for _, marker := range []string{
		`id="btn-form-undo" @click="undoFormularioActivo(false)"`,
		`id="btn-form-redo" @click="undoFormularioActivo(true)"`,
		`fa-rotate-left`, `fa-rotate-right`, `<span>Deshacer</span>`, `<span>Rehacer</span>`,
	} {
		if !strings.Contains(formHTML, marker) {
			t.Fatalf("missing form history control marker %q", marker)
		}
	}
	if strings.Contains(formHTML, `id="btn-module-undo"`) || strings.Contains(formHTML, `id="btn-module-redo"`) {
		t.Fatal("form header still exposes persistent module history controls")
	}
	for _, marker := range []string{`id="btn-module-undo"`, `id="btn-module-redo"`} {
		if !strings.Contains(html[:formStart], marker) {
			t.Fatalf("missing main-menu history control %q", marker)
		}
	}
}

func TestExportRejectsInvalidColumns(t *testing.T) {
	app := testApp(t)
	h := &TemplateHandler{app: app}
	r := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo=expedientes&columnas=id_expediente,columna_inexistente", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)

	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "columna de exportación inválida") {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
}

func TestExportResponseContract(t *testing.T) {
	app := testApp(t)
	if _, err := app.db.Exec(`INSERT INTO expedientes DEFAULT VALUES`); err != nil {
		t.Fatalf("seed export row: %v", err)
	}
	h := &TemplateHandler{app: app}
	r := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo=expedientes&columnas=id_expediente", nil)
	w := httptest.NewRecorder()

	h.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet" {
		t.Fatalf("Content-Type = %q", got)
	}
	if got := w.Header().Get("Content-Disposition"); !strings.HasPrefix(got, `attachment; filename="Control Docs. Presidencia_`) || !strings.HasSuffix(got, `.xlsx"`) {
		t.Fatalf("Content-Disposition = %q", got)
	}
	book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatalf("open exported workbook: %v", err)
	}
	defer book.Close()
	rows, err := book.GetRows("Control Docs. Presidencia")
	if err != nil {
		t.Fatalf("read exported sheet: %v", err)
	}
	if len(rows) < 2 || len(rows[0]) != 1 || rows[0][0] != "N°" {
		t.Fatalf("unexpected workbook rows: %v", rows)
	}
}
