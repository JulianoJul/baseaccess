package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// escribirSQLiteTemp crea un archivo con cabecera SQLite válida en dir; la
// lista de recientes solo conserva paths que siguen existiendo en disco.
func escribirSQLiteTemp(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	content := append(append([]byte(nil), sqliteHeader...), bytes.Repeat([]byte{'x'}, 32)...)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("escribir BD temp: %v", err)
	}
	return path
}

// TestQuitarBDRecientePersiste elimina un path de la lista de recientes y
// verifica que el cambio queda persistido en el archivo de configuración.
func TestQuitarBDRecientePersiste(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	p1 := escribirSQLiteTemp(t, dir, "uno.db")
	p2 := escribirSQLiteTemp(t, dir, "dos.db")

	app := NewApp()
	if err := app.registrarBDReciente(p1); err != nil {
		t.Fatalf("registrarBDReciente(p1): %v", err)
	}
	if err := app.registrarBDReciente(p2); err != nil {
		t.Fatalf("registrarBDReciente(p2): %v", err)
	}

	recientes, err := app.listarBDRecientes()
	if err != nil {
		t.Fatalf("listarBDRecientes: %v", err)
	}
	if len(recientes) != 2 {
		t.Fatalf("recientes = %v, want 2", recientes)
	}

	if err := app.QuitarBDReciente(p1); err != nil {
		t.Fatalf("QuitarBDReciente(p1): %v", err)
	}
	recientes, err = app.listarBDRecientes()
	if err != nil {
		t.Fatalf("listarBDRecientes tras quitar: %v", err)
	}
	if len(recientes) != 1 || recientes[0] != p2 {
		t.Fatalf("recientes tras quitar = %v, want [%s]", recientes, p2)
	}

	// quitar un path que ya no está (o que nunca existió) no es error
	if err := app.QuitarBDReciente(p1); err != nil {
		t.Fatalf("QuitarBDReciente repetido: %v", err)
	}
	if err := app.QuitarBDReciente(filepath.Join(dir, "nunca-existio.db")); err != nil {
		t.Fatalf("QuitarBDReciente de path inexistente: %v", err)
	}

	// el archivo JSON quedó persistido con solo el path restante
	data, err := os.ReadFile(bdRecientesStatePath())
	if err != nil {
		t.Fatalf("leer estado de recientes: %v", err)
	}
	var guardado []string
	if err := json.Unmarshal(data, &guardado); err != nil {
		t.Fatalf("parsear estado de recientes: %v", err)
	}
	if len(guardado) != 1 || guardado[0] != p2 {
		t.Fatalf("estado persistido = %v, want [%s]", guardado, p2)
	}
}

// TestBDRecientesEliminarEndpointHTTP cubre la ruta
// POST /api/bd-recientes/eliminar: elimina con path válido y responde
// 400 con path vacío.
func TestBDRecientesEliminarEndpointHTTP(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	p1 := escribirSQLiteTemp(t, dir, "uno.db")
	p2 := escribirSQLiteTemp(t, dir, "dos.db")

	app := NewApp()
	if err := app.registrarBDReciente(p1); err != nil {
		t.Fatalf("registrarBDReciente(p1): %v", err)
	}
	if err := app.registrarBDReciente(p2); err != nil {
		t.Fatalf("registrarBDReciente(p2): %v", err)
	}
	h := &TemplateHandler{app: app}

	eliminar := func(path string) *httptest.ResponseRecorder {
		form := url.Values{"path": {path}}
		r := httptest.NewRequest(http.MethodPost, "/api/bd-recientes/eliminar", strings.NewReader(form.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	w := eliminar(p2)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"success":true`) {
		t.Fatalf("eliminar p2: status = %d, body = %s", w.Code, w.Body.String())
	}
	recientes, err := app.listarBDRecientes()
	if err != nil {
		t.Fatalf("listarBDRecientes: %v", err)
	}
	if len(recientes) != 1 || recientes[0] != p1 {
		t.Fatalf("recientes tras endpoint = %v, want [%s]", recientes, p1)
	}

	w = eliminar("")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("path vacío: status = %d, want 400 (body = %s)", w.Code, w.Body.String())
	}
}
