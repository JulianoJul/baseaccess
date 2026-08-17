package main

import (
	"bytes"
	"database/sql"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeUploadFile implementa multipart.File sobre un buffer en memoria.
type fakeUploadFile struct {
	data   []byte
	offset int
}

func (f *fakeUploadFile) Read(p []byte) (int, error) {
	if f.offset >= len(f.data) {
		return 0, io.EOF
	}
	n := copy(p, f.data[f.offset:])
	f.offset += n
	return n, nil
}

func (f *fakeUploadFile) ReadAt(p []byte, off int64) (int, error) {
	if off >= int64(len(f.data)) {
		return 0, io.EOF
	}
	n := copy(p, f.data[off:])
	return n, nil
}

func (f *fakeUploadFile) Seek(offset int64, whence int) (int64, error) {
	var base int64
	switch whence {
	case io.SeekStart:
		base = 0
	case io.SeekCurrent:
		base = int64(f.offset)
	case io.SeekEnd:
		base = int64(len(f.data))
	default:
		return 0, errors.New("origen de seek inválido")
	}
	next := base + offset
	if next < 0 {
		return 0, errors.New("posición de seek negativa")
	}
	f.offset = int(next)
	return int64(f.offset), nil
}

func (f *fakeUploadFile) Close() error { return nil }

func contenidoSQLite() []byte {
	return append(append([]byte(nil), sqliteHeader...), bytes.Repeat([]byte{'x'}, 64)...)
}

// TestSaveUploadedDatabaseSinExtensionPermitida: un archivo SQLite real cuyo
// NOMBRE no tiene extensión debe aceptarse (la cabecera decide).
func TestSaveUploadedDatabaseSinExtensionPermitida(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := saveUploadedDatabase(&fakeUploadFile{data: contenidoSQLite()}, "respaldo-sin-extension", 1<<20)
	if err != nil {
		t.Fatalf("saveUploadedDatabase sin extensión: %v", err)
	}
	defer os.Remove(path)
	if filepath.Ext(path) != "" {
		t.Fatalf("el archivo activado tiene extensión %q, want sin extensión", filepath.Ext(path))
	}
	if err := validateSQLiteFile(path, 0, true, true); err != nil {
		t.Fatalf("el archivo activado no es una BD SQLite válida: %v", err)
	}
}

// TestSaveUploadedDatabaseRechazaExtensionInvalida: un nombre con extensión
// distinta a .db/.sqlite se rechaza de inmediato, sin dejar temporales.
func TestSaveUploadedDatabaseRechazaExtensionInvalida(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	_, err := saveUploadedDatabase(&fakeUploadFile{data: contenidoSQLite()}, "datos.txt", 1<<20)
	if err == nil || !strings.Contains(err.Error(), "solo se permiten archivos .db o .sqlite") {
		t.Fatalf("error con extensión .txt = %v", err)
	}
	dir, err := uploadDataDir()
	if err != nil {
		t.Fatalf("uploadDataDir: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("leer dir de uploads: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("quedaron archivos temporales tras el rechazo: %v", entries)
	}
}

// TestSaveUploadedDatabaseNombreConExtensionDB: un nombre .db válido se
// acepta y el archivo activado conserva la extensión .db.
func TestSaveUploadedDatabaseNombreConExtensionDB(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path, err := saveUploadedDatabase(&fakeUploadFile{data: contenidoSQLite()}, "ok.db", 1<<20)
	if err != nil {
		t.Fatalf("saveUploadedDatabase con .db: %v", err)
	}
	defer os.Remove(path)
	if filepath.Ext(path) != ".db" {
		t.Fatalf("extensión activada = %q, want .db", filepath.Ext(path))
	}
	if err := validateSQLiteFile(path, 0, true, true); err != nil {
		t.Fatalf("el archivo activado no es una BD SQLite válida: %v", err)
	}
}

// TestValidateSQLiteFileSinExtensionDependeDeLaCabecera: con el chequeo de
// extensión activado, una ruta sin extensión se acepta si la cabecera es
// válida y falla por cabecera (no por extensión) si no lo es.
func TestValidateSQLiteFileSinExtensionDependeDeLaCabecera(t *testing.T) {
	dir := t.TempDir()
	sinExt := filepath.Join(dir, "archivo")
	if err := os.WriteFile(sinExt, sqliteHeader, 0o600); err != nil {
		t.Fatalf("escribir archivo sin extensión: %v", err)
	}
	if err := validateSQLiteFile(sinExt, 0, false, true); err != nil {
		t.Fatalf("sin extensión con cabecera válida: %v", err)
	}
	if err := os.WriteFile(sinExt, []byte("no es sqlite"), 0o600); err != nil {
		t.Fatalf("reescribir archivo sin extensión: %v", err)
	}
	if err := validateSQLiteFile(sinExt, 0, false, true); err == nil || !strings.Contains(err.Error(), "cabecera SQLite") {
		t.Fatalf("sin extensión con cabecera inválida: error = %v, want 'cabecera SQLite'", err)
	}
}

// TestAbrirBDMultipartValidoRespondeSuccess: un multipart con un sqlite
// real y nombre sin extensión (caso del drag&drop en WebView2, que puede
// entregar File.name vacío o sin extensión) debe responder success.
func TestAbrirBDMultipartValidoRespondeSuccess(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	// Una BD SQLite real (no solo la cabecera): AbrirBaseDatos la abre y le
	// aplica el esquema, por eso el contenido debe ser un archivo válido.
	realDB := filepath.Join(t.TempDir(), "real.db")
	con, err := sql.Open("sqlite3", realDB)
	if err != nil {
		t.Fatalf("crear BD real: %v", err)
	}
	if _, err := con.Exec(`CREATE TABLE t (id INTEGER)`); err != nil {
		t.Fatalf("crear tabla en BD real: %v", err)
	}
	if err := con.Close(); err != nil {
		t.Fatalf("cerrar BD real: %v", err)
	}
	data, err := os.ReadFile(realDB)
	if err != nil {
		t.Fatalf("leer BD real: %v", err)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("dbfile", "cargada-sin-extension")
	if err != nil {
		t.Fatalf("CreateFormFile: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("escribir multipart: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("cerrar multipart: %v", err)
	}

	h := &TemplateHandler{app: NewApp()}
	r := httptest.NewRequest(http.MethodPost, "/api/abrir-bd", &body)
	r.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"success":true`) {
		t.Fatalf("status = %d, body = %s (el flujo multipart no debe fallar por extensión)", w.Code, w.Body.String())
	}
}
