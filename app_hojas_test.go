package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testAppHojas abre una BD nueva aplicando el esquema base y TODAS las
// migraciones (001-009), de modo que el mecanismo de hojas exista.
func testAppHojas(t *testing.T) *App {
	t.Helper()
	path := t.TempDir() + "/hojas.db"
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("applySchemaMigrations: %v", err)
	}
	return &App{db: db}
}

func TestMigracion009_CreaHojasYCatalogos(t *testing.T) {
	app := testAppHojas(t)

	var version int
	if err := app.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("leer user_version: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}

	// bd_hojas: una sola hoja, activa, con el año actual
	var total, activos int
	if err := app.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(activo), 0) FROM bd_hojas`).Scan(&total, &activos); err != nil {
		t.Fatalf("contar bd_hojas: %v", err)
	}
	if total != 1 || activos != 1 {
		t.Fatalf("bd_hojas = %d hojas, %d activas; want 1/1", total, activos)
	}
	var anio int
	if err := app.db.QueryRow(`SELECT anio FROM bd_hojas WHERE activo = 1`).Scan(&anio); err != nil {
		t.Fatalf("leer anio hoja activa: %v", err)
	}
	if anio != time.Now().Year() {
		t.Fatalf("anio hoja activa = %d, want %d", anio, time.Now().Year())
	}

	// cat_hojas: todo catálogo con valores queda vinculado a la hoja activa
	for _, table := range catalogosValidos {
		var pertenencia, totalValores int
		if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE tabla = ?`, table).Scan(&pertenencia); err != nil {
			t.Fatalf("contar pertenencia %s: %v", table, err)
		}
		if err := app.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&totalValores); err != nil {
			t.Fatalf("contar %s: %v", table, err)
		}
		if pertenencia != totalValores {
			t.Fatalf("cat_hojas[%s] = %d, want %d (todos los valores vinculados)", table, pertenencia, totalValores)
		}
	}

	// tablas de módulo: id_hoja y documentos_texto
	for modulo, cfg := range Modulos {
		if modulo == "recobros" {
			continue
		}
		tieneHoja, err := columnaExiste(app.db, cfg.Tabla, "id_hoja")
		if err != nil {
			t.Fatalf("columnaExiste %s id_hoja: %v", cfg.Tabla, err)
		}
		if !tieneHoja {
			t.Errorf("%s no tiene columna id_hoja", cfg.Tabla)
		}
		tieneTexto, err := columnaExiste(app.db, cfg.Tabla, "documentos_texto")
		if err != nil {
			t.Fatalf("columnaExiste %s documentos_texto: %v", cfg.Tabla, err)
		}
		if !tieneTexto {
			t.Errorf("%s no tiene columna documentos_texto", cfg.Tabla)
		}
	}

	// papelera: columna id_hoja
	tieneHojaPapelera, err := columnaExiste(app.db, "papelera", "id_hoja")
	if err != nil {
		t.Fatalf("columnaExiste papelera: %v", err)
	}
	if !tieneHojaPapelera {
		t.Error("papelera no tiene columna id_hoja")
	}

	// las vistas incluyen id_hoja
	for _, cfg := range Modulos {
		tieneHoja, err := columnaExiste(app.db, cfg.Vista, "id_hoja")
		if err != nil {
			t.Fatalf("columnaExiste %s: %v", cfg.Vista, err)
		}
		if !tieneHoja {
			t.Errorf("vista %s no tiene columna id_hoja", cfg.Vista)
		}
	}
}

func TestCrearHoja_CopiaPertenenciaYActiva(t *testing.T) {
	app := testAppHojas(t)

	hoja, err := app.CrearHoja("2030", 1)
	if err != nil {
		t.Fatalf("CrearHoja: %v", err)
	}
	if hoja.Anio != 2030 || !hoja.Activo || hoja.ID <= 1 {
		t.Fatalf("hoja = %+v, want anio 2030 activa con id > 1", hoja)
	}

	var activoViejo, activoNuevo int
	if err := app.db.QueryRow(`SELECT activo FROM bd_hojas WHERE id = 1`).Scan(&activoViejo); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT activo FROM bd_hojas WHERE id = ?`, hoja.ID).Scan(&activoNuevo); err != nil {
		t.Fatal(err)
	}
	if activoViejo != 0 || activoNuevo != 1 {
		t.Fatalf("activo = vieja %d / nueva %d; want 0/1", activoViejo, activoNuevo)
	}

	// la pertenencia de catálogos se copió íntegra
	var copiados, origen int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE id_hoja = ?`, hoja.ID).Scan(&copiados); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE id_hoja = 1`).Scan(&origen); err != nil {
		t.Fatal(err)
	}
	if copiados == 0 || copiados != origen {
		t.Fatalf("pertenencia copiada = %d, origen = %d; want iguales y > 0", copiados, origen)
	}

	// año duplicado
	if _, err := app.CrearHoja("2030", 0); err == nil || !strings.Contains(err.Error(), "ya existe una hoja para el año 2030") {
		t.Fatalf("CrearHoja duplicada err = %v, want 'ya existe una hoja para el año 2030'", err)
	}

	// nombre con texto: se acepta y queda el rótulo en nombre
	texto, err := app.CrearHoja("Q1 2026", 0)
	if err != nil {
		t.Fatalf("CrearHoja texto: %v", err)
	}
	if texto.Nombre != "Q1 2026" || texto.Activo != true {
		t.Fatalf("hoja texto = %+v, want nombre 'Q1 2026' activa", texto)
	}
	// nombre vacío
	if _, err := app.CrearHoja("   ", 0); err == nil || !strings.Contains(err.Error(), "obligatorio") {
		t.Fatalf("CrearHoja vacío err = %v, want 'obligatorio'", err)
	}
	// nombre duplicado
	if _, err := app.CrearHoja("Q1 2026", 0); err == nil || !strings.Contains(err.Error(), "ya existe una hoja con el nombre") {
		t.Fatalf("CrearHoja nombre duplicado err = %v, want 'ya existe una hoja con el nombre'", err)
	}
}

func TestActivarHoja(t *testing.T) {
	app := testAppHojas(t)

	hoja, err := app.CrearHoja("2031", 0)
	if err != nil {
		t.Fatalf("CrearHoja: %v", err)
	}
	if err := app.ActivarHoja(1); err != nil {
		t.Fatalf("ActivarHoja(1): %v", err)
	}
	var activoViejo, activoNuevo int
	if err := app.db.QueryRow(`SELECT activo FROM bd_hojas WHERE id = 1`).Scan(&activoViejo); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT activo FROM bd_hojas WHERE id = ?`, hoja.ID).Scan(&activoNuevo); err != nil {
		t.Fatal(err)
	}
	if activoViejo != 1 || activoNuevo != 0 {
		t.Fatalf("activo = vieja %d / nueva %d; want 1/0", activoViejo, activoNuevo)
	}
	if err := app.ActivarHoja(9999); err == nil || !strings.Contains(err.Error(), "no existe") {
		t.Fatalf("ActivarHoja inexistente err = %v, want 'no existe'", err)
	}
}

func TestFiltradoPorHojaActiva(t *testing.T) {
	app := testAppHojas(t)

	// hoja 2 existe en bd_hojas y se deja activa la hoja 1
	hoja2, err := app.CrearHoja("2035", 0)
	if err != nil {
		t.Fatalf("CrearHoja(2035): %v", err)
	}
	if err := app.ActivarHoja(1); err != nil {
		t.Fatalf("ActivarHoja(1): %v", err)
	}

	if _, err := app.db.Exec(`INSERT INTO expedientes (solped, id_estatus, id_hoja) VALUES ('EXP-HOJA-1', 1, 1)`); err != nil {
		t.Fatalf("insertar expediente hoja 1: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO expedientes (solped, id_estatus, id_hoja) VALUES ('EXP-HOJA-2', 1, ?)`, hoja2.ID); err != nil {
		t.Fatalf("insertar expediente hoja 2: %v", err)
	}

	// hoja activa 1: solo el registro de la hoja 1
	filas, _, err := app.ObtenerFilasPaginado("expedientes", "estatus DESC", 1, 10)
	if err != nil {
		t.Fatalf("ObtenerFilasPaginado hoja 1: %v", err)
	}
	if len(filas) != 1 || rowGetStr(filas[0], "solped") != "EXP-HOJA-1" {
		t.Fatalf("hoja activa 1 devolvió %d filas: %v", len(filas), filas)
	}

	// activar hoja 2: solo el registro de la hoja 2
	if err := app.ActivarHoja(hoja2.ID); err != nil {
		t.Fatalf("ActivarHoja(2): %v", err)
	}
	filas, _, err = app.ObtenerFilasPaginado("expedientes", "estatus DESC", 1, 10)
	if err != nil {
		t.Fatalf("ObtenerFilasPaginado hoja 2: %v", err)
	}
	if len(filas) != 1 || rowGetStr(filas[0], "solped") != "EXP-HOJA-2" {
		t.Fatalf("hoja activa 2 devolvió %d filas: %v", len(filas), filas)
	}

	// la vista expone id_hoja y permite filtrar por ella
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM vw_reporte_excel_contrataciones WHERE id_hoja = ?`, hoja2.ID).Scan(&count); err != nil {
		t.Fatalf("consulta vista con id_hoja: %v", err)
	}
	if count != 1 {
		t.Fatalf("vw_reporte_excel_contrataciones con id_hoja = %d devolvió %d, want 1", hoja2.ID, count)
	}

	// pendientes también se filtran por hoja
	if err := app.ActivarHoja(1); err != nil {
		t.Fatalf("ActivarHoja(1): %v", err)
	}
	pendientes, err := app.ObtenerDocumentosPendientesTodos()
	if err != nil {
		t.Fatalf("ObtenerDocumentosPendientesTodos: %v", err)
	}
	for _, pend := range pendientes {
		if rowGetStr(pend, "modulo") == "expedientes" && rowGetStr(pend, "id_registro") != "1" {
			t.Fatalf("pendientes con hoja 1 activa incluyen el registro de la hoja 2: %v", pendientes)
		}
	}
}

func TestCatalogosScopedPorHoja(t *testing.T) {
	app := testAppHojas(t)

	id, err := app.GuardarNuevoCatalogo("cat_empresas", "EMPRESA SC", map[string]interface{}{"scope": "expedientes"})
	if err != nil {
		t.Fatalf("GuardarNuevoCatalogo: %v", err)
	}
	enCatalogo := func(empresas []CatalogoItem) bool {
		for _, item := range empresas {
			if item.ID == int(id) {
				return true
			}
		}
		return false
	}

	catalogs, err := app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos hoja 1: %v", err)
	}
	if !enCatalogo(catalogs["empresas"]) {
		t.Fatal("valor creado no aparece en ObtenerCatalogos de la hoja activa")
	}

	// nueva hoja copiando desde la 1: el valor sigue visible
	if _, err := app.CrearHoja("2032", 1); err != nil {
		t.Fatalf("CrearHoja: %v", err)
	}
	catalogs, err = app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos hoja 2: %v", err)
	}
	if !enCatalogo(catalogs["empresas"]) {
		t.Fatal("valor copiado no aparece en ObtenerCatalogos de la hoja 2")
	}

	// eliminar en hoja 2: solo se quita la pertenencia, la fila física sigue
	if err := app.EliminarCatalogo("cat_empresas", id, "expedientes"); err != nil {
		t.Fatalf("EliminarCatalogo hoja 2: %v", err)
	}
	catalogs, err = app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos tras eliminar en hoja 2: %v", err)
	}
	if enCatalogo(catalogs["empresas"]) {
		t.Fatal("valor eliminado de hoja 2 sigue apareciendo en ObtenerCatalogos")
	}
	var filaFisica int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, id).Scan(&filaFisica); err != nil {
		t.Fatal(err)
	}
	if filaFisica != 1 {
		t.Fatalf("fila física = %d, want 1 (pertenece a otra hoja)", filaFisica)
	}

	// en hoja 1 el valor sigue presente
	if err := app.ActivarHoja(1); err != nil {
		t.Fatalf("ActivarHoja(1): %v", err)
	}
	catalogs, err = app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos hoja 1: %v", err)
	}
	if !enCatalogo(catalogs["empresas"]) {
		t.Fatal("valor de hoja 1 desapareció tras eliminar su pertenencia en hoja 2")
	}

	// eliminar en hoja 1 (única hoja restante): borrado físico
	if err := app.EliminarCatalogo("cat_empresas", id, "expedientes"); err != nil {
		t.Fatalf("EliminarCatalogo hoja 1: %v", err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, id).Scan(&filaFisica); err != nil {
		t.Fatal(err)
	}
	if filaFisica != 0 {
		t.Fatalf("fila física = %d, want 0 (ya no pertenece a ninguna hoja)", filaFisica)
	}
}

func TestGuardarFila_DocumentosTextoYHoja(t *testing.T) {
	app := testAppHojas(t)

	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":           "TEXTO-LIBRE-01",
		"id_gerencia":      1,
		"id_estatus":       1,
		"documentos_texto": "MEMO INTERNO 001",
	}, []int64{1})
	if err != nil {
		t.Fatalf("GuardarFila con documentos_texto: %v", err)
	}
	if id <= 0 {
		t.Fatalf("id = %d", id)
	}

	var texto sql.NullString
	if err := app.db.QueryRow(`SELECT documentos_texto FROM expedientes WHERE id_expediente = ?`, id).Scan(&texto); err != nil {
		t.Fatalf("leer documentos_texto: %v", err)
	}
	if !texto.Valid || texto.String != "MEMO INTERNO 001" {
		t.Fatalf("documentos_texto = %v, want 'MEMO INTERNO 001'", texto)
	}

	var idHoja int
	if err := app.db.QueryRow(`SELECT id_hoja FROM expedientes WHERE id_expediente = ?`, id).Scan(&idHoja); err != nil {
		t.Fatalf("leer id_hoja: %v", err)
	}
	if idHoja != 1 {
		t.Fatalf("id_hoja = %d, want 1 (hoja activa)", idHoja)
	}

	// la vista concatena el documento relacionado con la entrada libre
	var docs string
	if err := app.db.QueryRow(`SELECT documentos FROM vw_reporte_excel_contrataciones WHERE id_expediente = ?`, id).Scan(&docs); err != nil {
		t.Fatalf("leer documentos de la vista: %v", err)
	}
	if !strings.Contains(docs, "MEMO INTERNO 001") || !strings.Contains(docs, "ACTA DE INICIO SOLICITUD") {
		t.Fatalf("documentos de la vista = %q, want 'ACTA DE INICIO SOLICITUD / MEMO INTERNO 001'", docs)
	}

	// un INSERT directo sin id_hoja queda en la hoja activa por defecto
	if _, err := app.db.Exec(`INSERT INTO expedientes (solped, id_estatus) VALUES ('SIN-HOJA', 1)`); err != nil {
		t.Fatalf("insert directo: %v", err)
	}
	var idHojaDefault int
	if err := app.db.QueryRow(`SELECT id_hoja FROM expedientes WHERE solped = 'SIN-HOJA'`).Scan(&idHojaDefault); err != nil {
		t.Fatal(err)
	}
	if idHojaDefault != 1 {
		t.Fatalf("id_hoja por defecto = %d, want 1", idHojaDefault)
	}
}

func TestMigracion009_UpgradeDesdeV8(t *testing.T) {
	// Simula una BD real en v8 con datos: la migración 009 vincula los valores
	// existentes a la hoja 1 y los registros quedan con id_hoja por defecto.
	path := filepath.Join(t.TempDir(), "v8.db")
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	for i := 1; i <= 8; i++ {
		content, err := os.ReadFile(fmt.Sprintf("data/sql/migrations/%03d.sql", i))
		if err != nil {
			t.Fatalf("leer migración %03d: %v", i, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("ejecutar migración %03d: %v", i, err)
		}
	}
	if _, err := db.Exec(`PRAGMA user_version = 8`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO expedientes (solped, id_estatus) VALUES ('EXISTENTE-V8', 1)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO cat_empresas (id, nombre) VALUES (99, 'EMPRESA ANTIGUA')`); err != nil {
		t.Fatal(err)
	}

	if err := applySchemaMigrations(db); err != nil {
		t.Fatalf("migración 009: %v", err)
	}

	var version int
	if err := db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("user_version = %d, want %d", version, currentSchemaVersion)
	}
	var idHoja int
	if err := db.QueryRow(`SELECT id_hoja FROM expedientes WHERE solped = 'EXISTENTE-V8'`).Scan(&idHoja); err != nil {
		t.Fatal(err)
	}
	if idHoja != 1 {
		t.Fatalf("id_hoja del registro existente = %d, want 1", idHoja)
	}
	var pertenencia int
	if err := db.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE tabla = 'cat_empresas' AND id_valor = 99 AND id_hoja = 1`).Scan(&pertenencia); err != nil {
		t.Fatal(err)
	}
	if pertenencia != 1 {
		t.Fatalf("cat_empresas 99 no quedó vinculado a la hoja 1")
	}
}

func TestExportFiltraPorHojaActiva(t *testing.T) {
	app := testAppHojas(t)
	req := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo=expedientes", nil)
	exp, err := prepareExport(req, app.db)
	if err != nil {
		t.Fatalf("prepareExport: %v", err)
	}
	if !strings.Contains(exp.where, `"id_hoja" = ?`) || len(exp.args) == 0 {
		t.Fatalf("export where = %q, args = %v; want filtro por hoja activa", exp.where, exp.args)
	}
	ultimo := exp.args[len(exp.args)-1]
	if fmt.Sprint(ultimo) != "1" {
		t.Fatalf("último argumento del export = %v, want hoja activa 1", ultimo)
	}
}

func TestHojasEndpoints(t *testing.T) {
	app := testAppHojas(t)
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}

	// GET /api/hojas
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/hojas", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/hojas status = %d, body = %s", w.Code, w.Body.String())
	}
	var respuesta struct {
		Success bool   `json:"success"`
		Hojas   []Hoja `json:"hojas"`
		Activa  int64  `json:"activa"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &respuesta); err != nil {
		t.Fatalf("parsear /api/hojas: %v", err)
	}
	if !respuesta.Success || len(respuesta.Hojas) != 1 || respuesta.Activa != respuesta.Hojas[0].ID || !respuesta.Hojas[0].Activo {
		t.Fatalf("GET /api/hojas = %+v", respuesta)
	}

	// POST /api/hojas/crear
	w = httptest.NewRecorder()
	body := url.Values{"nombre": {"2033"}, "copiar_desde": {"1"}}
	req := httptest.NewRequest(http.MethodPost, "/api/hojas/crear", strings.NewReader(body.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/hojas/crear status = %d, body = %s", w.Code, w.Body.String())
	}
	var creada struct {
		Success bool  `json:"success"`
		ID      int64 `json:"id"`
		Anio    int   `json:"anio"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &creada); err != nil {
		t.Fatalf("parsear /api/hojas/crear: %v", err)
	}
	if !creada.Success || creada.ID <= 1 || creada.Anio != 2033 {
		t.Fatalf("POST /api/hojas/crear = %+v", creada)
	}

	// año duplicado → 400
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/crear", strings.NewReader(url.Values{"nombre": {"2033"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/hojas/crear duplicado status = %d, body = %s", w.Code, w.Body.String())
	}

	// POST /api/hojas/eliminar: eliminar hoja con nombre de texto
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/crear", strings.NewReader(url.Values{"nombre": {"Q1 2026"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/hojas/crear texto status = %d, body = %s", w.Code, w.Body.String())
	}
	var hojaTexto struct {
		Success bool   `json:"success"`
		ID      int64  `json:"id"`
		Nombre  string `json:"nombre"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &hojaTexto); err != nil {
		t.Fatalf("parsear /api/hojas/crear texto: %v", err)
	}
	if !hojaTexto.Success || hojaTexto.Nombre != "Q1 2026" {
		t.Fatalf("POST /api/hojas/crear texto = %+v", hojaTexto)
	}
	// eliminar la hoja activa → 400
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/eliminar", strings.NewReader(url.Values{"id": {strconv.FormatInt(hojaTexto.ID, 10)}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/hojas/eliminar activa status = %d, body = %s", w.Code, w.Body.String())
	}
	// activar la hoja 1 y eliminar la de texto → 200
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/activar", strings.NewReader(url.Values{"id": {"1"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/hojas/activar status = %d, body = %s", w.Code, w.Body.String())
	}
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/eliminar", strings.NewReader(url.Values{"id": {strconv.FormatInt(hojaTexto.ID, 10)}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("POST /api/hojas/eliminar status = %d, body = %s", w.Code, w.Body.String())
	}

	// POST /api/hojas/activar
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/activar", strings.NewReader(url.Values{"id": {"1"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"success":true`) {
		t.Fatalf("POST /api/hojas/activar status = %d, body = %s", w.Code, w.Body.String())
	}
	var activa int
	if err := app.db.QueryRow(`SELECT activo FROM bd_hojas WHERE id = 1`).Scan(&activa); err != nil {
		t.Fatal(err)
	}
	if activa != 1 {
		t.Fatalf("hoja 1 activa = %d, want 1", activa)
	}

	// id inexistente → 400
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/hojas/activar", strings.NewReader(url.Values{"id": {"9999"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	h.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/hojas/activar inexistente status = %d, body = %s", w.Code, w.Body.String())
	}
}

func TestMigracion010LimpiaEnterosConFormato(t *testing.T) {
	app := testAppHojas(t)

	seed := func(query string) {
		t.Helper()
		if _, err := app.db.Exec(query); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seed(`INSERT INTO vacaciones (id_gerencia, anio, cantidad_dias) VALUES (1, '2.026', '15,00')`)
	seed(`INSERT INTO reposos_medicos (id_gerencia, dias_periodo) VALUES (1, '30,00')`)
	seed(`INSERT INTO expedientes (cantidad_frentes) VALUES ('2.5')`)
	seed(`INSERT INTO aprobacion_jd (cantidad_frentes) VALUES ('4,0')`)
	content, err := migrationFS.ReadFile("data/sql/migrations/010.sql")
	if err != nil {
		t.Fatalf("leer migración 010: %v", err)
	}
	if _, err := app.db.Exec(string(content)); err != nil {
		t.Fatalf("ejecutar migración 010: %v", err)
	}

	var anio, dias int
	if err := app.db.QueryRow(`SELECT anio, cantidad_dias FROM vacaciones`).Scan(&anio, &dias); err != nil {
		t.Fatal(err)
	}
	if anio != 2026 || dias != 15 {
		t.Fatalf("vacaciones = %d / %d, want 2026 / 15", anio, dias)
	}
	var periodo int
	if err := app.db.QueryRow(`SELECT dias_periodo FROM reposos_medicos`).Scan(&periodo); err != nil {
		t.Fatal(err)
	}
	if periodo != 30 {
		t.Fatalf("dias_periodo = %d, want 30", periodo)
	}
	var frentes int
	if err := app.db.QueryRow(`SELECT cantidad_frentes FROM expedientes`).Scan(&frentes); err != nil {
		t.Fatal(err)
	}
	if frentes != 2 {
		t.Fatalf("cantidad_frentes (expedientes) = %d, want 2", frentes)
	}
	if err := app.db.QueryRow(`SELECT cantidad_frentes FROM aprobacion_jd`).Scan(&frentes); err != nil {
		t.Fatal(err)
	}
	if frentes != 4 {
		t.Fatalf("cantidad_frentes (aprobacion_jd) = %d, want 4", frentes)
	}

	// Idempotencia: repetir no altera los valores ya limpios
	if _, err := app.db.Exec(string(content)); err != nil {
		t.Fatalf("re-ejecutar migración 010: %v", err)
	}
	if err := app.db.QueryRow(`SELECT anio, cantidad_dias FROM vacaciones`).Scan(&anio, &dias); err != nil {
		t.Fatal(err)
	}
	if anio != 2026 || dias != 15 {
		t.Fatalf("tras re-ejecutar: vacaciones = %d / %d, want 2026 / 15", anio, dias)
	}
}

func TestRenombrarHojaEndpoint(t *testing.T) {
	app := testAppHojas(t)
	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}

	crear := func(nombre string) int64 {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hojas/crear", strings.NewReader(url.Values{"nombre": {nombre}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("POST /api/hojas/crear %q status = %d, body = %s", nombre, w.Code, w.Body.String())
		}
		var creada struct {
			Success bool  `json:"success"`
			ID      int64 `json:"id"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &creada); err != nil {
			t.Fatalf("parsear /api/hojas/crear: %v", err)
		}
		return creada.ID
	}

	renombrar := func(id int64, nombre string) int {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/hojas/renombrar", strings.NewReader(url.Values{"id": {strconv.FormatInt(id, 10)}, "nombre": {nombre}}.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		h.ServeHTTP(w, req)
		return w.Code
	}

	nombreExiste := func(id int64) string {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/hojas", nil))
		var respuesta struct {
			Hojas []Hoja `json:"hojas"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &respuesta); err != nil {
			t.Fatalf("parsear /api/hojas: %v", err)
		}
		for _, hoja := range respuesta.Hojas {
			if hoja.ID == id {
				return hoja.Nombre
			}
		}
		return ""
	}

	id := crear("2033")
	// nombre vacío → 400
	if code := renombrar(id, "  "); code != http.StatusBadRequest {
		t.Fatalf("renombrar vacío status = %d, want 400", code)
	}
	// id inexistente → 400
	if code := renombrar(9999, "2034"); code != http.StatusBadRequest {
		t.Fatalf("renombrar inexistente status = %d, want 400", code)
	}
	// renombrar ok
	if code := renombrar(id, "Q1 2033"); code != http.StatusOK {
		t.Fatalf("renombrar ok status = %d, want 200", code)
	}
	if got := nombreExiste(id); got != "Q1 2033" {
		t.Fatalf("nombre tras renombrar = %q, want «Q1 2033»", got)
	}
	// duplicado (case-insensitive) → 400
	otra := crear("2034")
	if code := renombrar(otra, "q1 2033"); code != http.StatusBadRequest {
		t.Fatalf("renombrar duplicado status = %d, want 400", code)
	}
}
