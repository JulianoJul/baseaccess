package main

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	defaultMaxUploadBytes int64 = 512 << 20
	uploadOverheadBytes   int64 = 1 << 20
	maxUploadEnv                = "BASEACCESS_MAX_UPLOAD_BYTES"
)

var sqliteHeader = []byte("SQLite format 3\x00")

func maxUploadBytes() int64 {
	// Deployments may override the 512 MiB default with an exact byte limit.
	if raw := strings.TrimSpace(os.Getenv(maxUploadEnv)); raw != "" {
		if size, err := strconv.ParseInt(raw, 10, 64); err == nil && size >= int64(len(sqliteHeader)) {
			return size
		}
	}
	return defaultMaxUploadBytes
}

func removeDatabaseFiles(path string) {
	for _, suffix := range []string{"", "-wal", "-shm"} {
		_ = os.Remove(path + suffix)
	}
}

func uploadDataDir() (string, error) {
	root, err := os.UserConfigDir()
	if err != nil || root == "" {
		root, err = os.UserCacheDir()
	}
	if err != nil || root == "" {
		root = os.TempDir()
	}
	dir := filepath.Join(root, "baseaccess", "uploads")
	// Uploaded databases are mutable application data, so keep them private and outside cwd.
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return "", err
	}
	return dir, nil
}

// validDatabaseExtension acepta .db y .sqlite; un nombre o ruta SIN
// extensión también es válido y la decisión la toma la cabecera SQLite.
func validDatabaseExtension(name string) bool {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(name)))
	return ext == "" || ext == ".db" || ext == ".sqlite"
}

// validateSQLiteFile valida la extensión (solo si checkExtension es true),
// el tamaño y la cabecera SQLite del archivo en path.
func validateSQLiteFile(path string, maxSize int64, requireWritable bool, checkExtension bool) error {
	if checkExtension && !validDatabaseExtension(path) {
		return errors.New("solo se permiten archivos .db o .sqlite")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("no se pudo acceder a la BD: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("la ruta de BD no es un archivo regular")
	}
	if maxSize > 0 && info.Size() > maxSize {
		return fmt.Errorf("la BD supera el límite de %d bytes", maxSize)
	}
	flags := os.O_RDONLY
	if requireWritable {
		flags = os.O_RDWR
	}
	f, err := os.OpenFile(path, flags, 0)
	if err != nil {
		return fmt.Errorf("no se pudo abrir la BD: %w", err)
	}
	defer f.Close()
	header := make([]byte, len(sqliteHeader))
	if _, err := io.ReadFull(f, header); err != nil || !stringSlicesEqual(header, sqliteHeader) {
		return errors.New("el archivo no tiene una cabecera SQLite válida")
	}
	return nil
}

func stringSlicesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func requestIsLocal(r *http.Request) bool {
	if desktopMode {
		return true
	}
	// In-process desktop requests have no peer address; network requests always do.
	if strings.TrimSpace(r.RemoteAddr) == "" {
		return true
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

func saveUploadedDatabase(file multipart.File, filename string, maxSize int64) (path string, err error) {
	// El chequeo de extensión se aplica al NOMBRE ORIGINAL del archivo: si
	// tiene extensión debe ser .db o .sqlite; si no tiene extensión se
	// permite y la cabecera decide. El temporal termina en ".partial" y no
	// debe participar del chequeo.
	if !validDatabaseExtension(filename) {
		return "", errors.New("solo se permiten archivos .db o .sqlite")
	}
	dir, err := uploadDataDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo crear el directorio de carga: %w", err)
	}
	ext := strings.ToLower(filepath.Ext(filename))
	tmp, err := os.CreateTemp(dir, "database-*"+ext+".partial")
	if err != nil {
		return "", fmt.Errorf("no se pudo preparar la BD cargada: %w", err)
	}
	tmpPath := tmp.Name()
	defer func() {
		_ = tmp.Close()
		if err != nil {
			_ = os.Remove(tmpPath)
			if path != "" {
				_ = os.Remove(path)
			}
		}
	}()

	written, copyErr := io.Copy(tmp, io.LimitReader(file, maxSize+1))
	if copyErr != nil {
		return "", fmt.Errorf("no se pudo guardar la BD: %w", copyErr)
	}
	if written > maxSize {
		return "", fmt.Errorf("la BD supera el límite de %d bytes", maxSize)
	}
	if err = tmp.Sync(); err != nil {
		return "", fmt.Errorf("no se pudo sincronizar la BD: %w", err)
	}
	if err = tmp.Close(); err != nil {
		return "", fmt.Errorf("no se pudo cerrar la BD: %w", err)
	}
	if err = validateSQLiteFile(tmpPath, maxSize, true, false); err != nil {
		return "", err
	}

	path = strings.TrimSuffix(tmpPath, ".partial")
	if err = os.Rename(tmpPath, path); err != nil {
		return "", fmt.Errorf("no se pudo activar la BD cargada: %w", err)
	}
	return path, nil
}

func (h *TemplateHandler) handleAbrirBD(w http.ResponseWriter, r *http.Request) {
	limit := maxUploadBytes()
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType == "multipart/form-data" {
		r.Body = http.MaxBytesReader(w, r.Body, limit+uploadOverheadBytes)
	}
	var parseErr error
	if mediaType == "multipart/form-data" {
		parseErr = r.ParseMultipartForm(1 << 20)
	} else {
		parseErr = r.ParseForm()
	}
	if parseErr != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(parseErr, &tooLarge) {
			writeJSONError(w, "la solicitud supera el límite de carga", http.StatusRequestEntityTooLarge)
			return
		}
		writeJSONError(w, "solicitud de carga inválida", http.StatusBadRequest)
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	path := strings.TrimSpace(r.FormValue("path"))
	uploaded := false
	if path != "" {
		// Server paths are only meaningful and safe for a client on the same host.
		if !requestIsLocal(r) {
			writeJSONError(w, "las rutas del servidor solo se aceptan desde una conexión local", http.StatusForbidden)
			return
		}
		path = filepath.Clean(path)
		if err := validateSQLiteFile(path, 0, true, true); err != nil {
			writeJSONError(w, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		file, header, err := r.FormFile("dbfile")
		if err != nil {
			writeJSONError(w, "falta el archivo de base de datos", http.StatusBadRequest)
			return
		}
		defer file.Close()
		path, err = saveUploadedDatabase(file, header.Filename, limit)
		if err != nil {
			status := http.StatusBadRequest
			if strings.Contains(err.Error(), "directorio") || strings.Contains(err.Error(), "preparar") || strings.Contains(err.Error(), "sincronizar") {
				status = http.StatusInternalServerError
			}
			writeJSONError(w, err.Error(), status)
			return
		}
		uploaded = true
	}

	if err := h.app.AbrirBaseDatos(path); err != nil {
		// Never retain an upload that failed schema initialization or activation.
		if uploaded {
			removeDatabaseFiles(path)
		}
		writeJSONError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, map[string]interface{}{
		"success": true,
		"path":    path,
		"message": "Base de datos abierta correctamente",
	})
}
