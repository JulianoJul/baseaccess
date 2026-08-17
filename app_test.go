package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestSanitizarOrden(t *testing.T) {
	columnasValidas := []string{"col_a", "col_b", "fecha_creacion"}
	def := "fecha_creacion"

	tests := []struct {
		name     string
		orden    string
		expected string
	}{
		{"default empty", "", "fecha_creacion DESC"},
		{"valid column asc", "col_a ASC", "col_a ASC"},
		{"valid column desc", "col_b DESC", "col_b DESC"},
		{"valid column default dir", "col_a", "col_a DESC"},
		{"invalid column", "hacked; DROP TABLE", "fecha_creacion DESC"},
		{"case insensitive dir", "col_a asc", "col_a ASC"},
		{"extra words ignored", "col_b ASC EXTRA", "col_b ASC"},
		{"default column explicit", "fecha_creacion ASC", "fecha_creacion ASC"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizarOrden(tt.orden, def, columnasValidas)
			if got != tt.expected {
				t.Errorf("got %q, want %q", got, tt.expected)
			}
		})
	}
}

func TestSanitizarOrden_ColumnasOrdenValidas(t *testing.T) {
	columnasOrdenValidas["extra_col"] = true
	defer func() { delete(columnasOrdenValidas, "extra_col") }()

	got := sanitizarOrden("extra_col", "col_a", []string{"col_a"})
	if got != "extra_col DESC" {
		t.Errorf("expected extra_col DESC, got %q", got)
	}
}

// --- Integration tests (SQLite) ---

func openSQLiteWithSQL(t *testing.T, path string, files ...string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite3", path+dsnParams)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("ReadFile %s: %v", f, err)
		}
		if _, err := db.Exec(string(content)); err != nil {
			t.Fatalf("exec %s: %v", f, err)
		}
	}
	return db
}

func testApp(t *testing.T) *App {
	path := t.TempDir() + "/test.db"
	db := openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
		"data/sql/migrations/003.sql",
		"data/sql/migrations/004.sql",
		"data/sql/migrations/006.sql",
		"data/sql/migrations/008.sql",
		"data/sql/migrations/009.sql",
		"data/sql/migrations/016.sql",
	)
	// Llevar el esquema al día (017-020): incluye la 020 que deja el costo de
	// recobros manual y elimina los triggers de la 006.
	if _, err := db.Exec(`PRAGMA user_version = 16`); err != nil {
		t.Fatal(err)
	}
	if err := applySchemaMigrations(db); err != nil {
		t.Fatal(err)
	}
	return &App{db: db}
}

func TestUndoRedoModulo_RestauraRegistro(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":      "UNDO-CRUD",
		"id_gerencia": 1,
		"id_estatus":  1,
	})
	if err != nil {
		t.Fatalf("guardar registro: %v", err)
	}
	var historyCount int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM app_undo_entries").Scan(&historyCount); err != nil {
		t.Fatalf("contar historial CRUD: %v", err)
	}
	if historyCount != 1 {
		t.Fatalf("expected one CRUD history entry, got %d", historyCount)
	}
	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatalf("undo registro: %v", err)
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM expedientes WHERE id_expediente = ?", id).Scan(&count); err != nil {
		t.Fatalf("contar después de undo: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected record removed after undo, got %d", count)
	}
	if _, err := app.RedoModulo("expedientes"); err != nil {
		t.Fatalf("redo registro: %v", err)
	}
	if err := app.db.QueryRow("SELECT COUNT(*) FROM expedientes WHERE id_expediente = ?", id).Scan(&count); err != nil {
		t.Fatalf("contar después de redo: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected record restored after redo, got %d", count)
	}
}

func TestGuardarFilaRecobrosConservaCostoManual(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":              "COSTO",
		"servicios":           "10,50",
		"beneficios":          "2.25",
		"nota_debito_reverso": "1,50",
		"costo_servicio_usd":  999,
		"id_estatus":          1,
	})
	if err != nil {
		t.Fatalf("guardar recobro: %v", err)
	}
	var servicios, beneficios, notaDebitoReverso, costo float64
	if err := app.db.QueryRow(`SELECT servicios, beneficios, nota_debito_reverso, costo_servicio_usd FROM recobros WHERE id_recobro = ?`, id).Scan(&servicios, &beneficios, &notaDebitoReverso, &costo); err != nil {
		t.Fatalf("leer recobro: %v", err)
	}
	if servicios != 10.5 || beneficios != 2.25 || notaDebitoReverso != 1.5 || costo != 999 {
		t.Fatalf("manual recobro cost not preserved: servicio %v + beneficio %v - nota %v; costo guardado %v, want 999", servicios, beneficios, notaDebitoReverso, costo)
	}
}

func TestGuardarFilaRecobrosSinCostoQuedaNulo(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":              "SIN COSTO",
		"servicios":           "59247.23",
		"beneficios":          "10664.50",
		"nota_debito_reverso": nil,
		"id_estatus":          1,
	})
	if err != nil {
		t.Fatalf("guardar recobro: %v", err)
	}
	var servicios, beneficios float64
	var costo *float64
	if err := app.db.QueryRow(`SELECT servicios, beneficios, costo_servicio_usd FROM recobros WHERE id_recobro = ?`, id).Scan(&servicios, &beneficios, &costo); err != nil {
		t.Fatalf("leer recobro: %v", err)
	}
	if servicios != 59247.23 || beneficios != 10664.5 || costo != nil {
		t.Fatalf("costo should stay NULL, got servicios %v beneficios %v costo %v", servicios, beneficios, costo)
	}

	// Un costo manual con decimales largos se guarda tal cual (sin redondeo).
	if _, err := app.db.Exec(`UPDATE recobros SET costo_servicio_usd = 69911.73000000001 WHERE id_recobro = ?`, id); err != nil {
		t.Fatalf("migration rejects a manual recobro cost: %v", err)
	}
	assertRecobroCosto(t, app, id, 59247.23, 10664.5, 0, 69911.73000000001)
}

func TestGuardarFilaRecobrosConservaCostoConNullYUndoRedo(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("recobros", map[string]interface{}{
		"asunto":              "UNDO COSTO",
		"servicios":           nil,
		"beneficios":          "7,50",
		"nota_debito_reverso": "2,25",
		"id_estatus":          1,
	})
	if err != nil {
		t.Fatalf("crear recobro: %v", err)
	}
	assertRecobroCosto(t, app, id, 0, 7.5, 2.25, 0)

	if _, err := app.GuardarFila("recobros", map[string]interface{}{
		"id_recobro":          id,
		"asunto":              "UNDO COSTO EDITADO",
		"servicios":           "20",
		"beneficios":          nil,
		"nota_debito_reverso": "3",
		"costo_servicio_usd":  -100,
		"id_estatus":          1,
	}); err != nil {
		t.Fatalf("editar recobro: %v", err)
	}
	assertRecobroCosto(t, app, id, 20, 0, 3, -100)

	if _, err := app.UndoModulo("recobros"); err != nil {
		t.Fatalf("undo recobro: %v", err)
	}
	assertRecobroCosto(t, app, id, 0, 7.5, 2.25, 0)
	if _, err := app.RedoModulo("recobros"); err != nil {
		t.Fatalf("redo recobro: %v", err)
	}
	assertRecobroCosto(t, app, id, 20, 0, 3, -100)
}

func assertRecobroCosto(t *testing.T, app *App, id int64, wantServicios, wantBeneficios, wantNota, wantCosto float64) {
	t.Helper()
	var servicios, beneficios, nota, costo float64
	if err := app.db.QueryRow(`SELECT COALESCE(servicios, 0), COALESCE(beneficios, 0), COALESCE(nota_debito_reverso, 0), COALESCE(costo_servicio_usd, 0) FROM recobros WHERE id_recobro = ?`, id).Scan(&servicios, &beneficios, &nota, &costo); err != nil {
		t.Fatalf("leer costo de recobro: %v", err)
	}
	if servicios != wantServicios || beneficios != wantBeneficios || nota != wantNota || costo != wantCosto {
		t.Fatalf("recobro = %v + %v - %v = %v; want %v + %v - %v = %v", servicios, beneficios, nota, costo, wantServicios, wantBeneficios, wantNota, wantCosto)
	}
}

func TestReordenarRutaProcesosProceso(t *testing.T) {
	app := testApp(t)
	hojaID, err := app.CrearRutaProcesosHoja("ORDEN")
	if err != nil {
		t.Fatal(err)
	}
	juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "0", "2026-01-01", "ORDEN")
	if err != nil {
		t.Fatal(err)
	}
	firstID, err := app.AgregarRutaProcesosProceso(int(juntaID), 1, "PRIMERO")
	if err != nil {
		t.Fatal(err)
	}
	secondID, err := app.AgregarRutaProcesosProceso(int(juntaID), 2, "SEGUNDO")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ReordenarRutaProcesosProceso(int(juntaID), int(secondID), -1); err != nil {
		t.Fatalf("reordenar proceso: %v", err)
	}
	var firstNum, secondNum int
	_ = app.db.QueryRow(`SELECT numero FROM ruta_procesos_junta_proceso WHERE id = ?`, firstID).Scan(&firstNum)
	_ = app.db.QueryRow(`SELECT numero FROM ruta_procesos_junta_proceso WHERE id = ?`, secondID).Scan(&secondNum)
	if firstNum != 2 || secondNum != 1 {
		t.Fatalf("unexpected order: first=%d second=%d", firstNum, secondNum)
	}
}

func TestUndoRedoModulo_Catalogo(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarNuevoCatalogo("cat_empresas", "EMPRESA UNDO", map[string]interface{}{"scope": "expedientes"})
	if err != nil {
		t.Fatalf("crear catálogo: %v", err)
	}
	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatalf("undo catálogo: %v", err)
	}
	var count int
	_ = app.db.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, id).Scan(&count)
	if count != 0 {
		t.Fatalf("expected catalog removed after undo, got %d", count)
	}
	if _, err := app.RedoModulo("expedientes"); err != nil {
		t.Fatalf("redo catálogo: %v", err)
	}
	_ = app.db.QueryRow(`SELECT COUNT(*) FROM cat_empresas WHERE id = ?`, id).Scan(&count)
	if count != 1 {
		t.Fatalf("expected catalog restored after redo, got %d", count)
	}
}

func TestAbrirBaseDatosVersionaEsquemaUnaVez(t *testing.T) {
	path := t.TempDir() + "/versioned.db"
	app := NewApp()
	if err := app.AbrirBaseDatos(path); err != nil {
		t.Fatalf("abrir base nueva: %v", err)
	}
	var version int
	if err := app.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("leer versión inicial: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("expected schema version %d, got %d", currentSchemaVersion, version)
	}
	app.CerrarBaseDatos()
	if err := app.AbrirBaseDatos(path); err != nil {
		t.Fatalf("reabrir base: %v", err)
	}
	if err := app.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		t.Fatalf("leer versión tras reapertura: %v", err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("expected schema version %d after reopen, got %d", currentSchemaVersion, version)
	}
}

func TestGuardarFila_InsertAndUpdate(t *testing.T) {
	app := testApp(t)
	m := app

	// cat_responsables ya no tiene seed; crea el responsable referenciado.
	if _, err := app.db.Exec("INSERT OR IGNORE INTO cat_responsables (id, nombre) VALUES (1, 'TEST RESPONSABLE')"); err != nil {
		t.Fatalf("insertar responsable de prueba: %v", err)
	}

	data := map[string]interface{}{
		"solped":              "TEST-SOLPED-01",
		"id_gerencia":         1,
		"id_superintendencia": 1,
		"id_emisor":           1,
		"id_documento":        1,
		"id_plan":             1,
		"id_modalidad":        1,
		"id_art":              1,
		"id_tipo_contrato":    1,
		"id_estatus":          1,
		"observaciones":       "test obs",
	}

	id, err := m.GuardarFila("expedientes", data)
	if err != nil {
		t.Fatalf("GuardarFila insert: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected id > 0, got %d", id)
	}

	fila, err := m.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("ObtenerFilaPorId: %v", err)
	}
	if got := rowGetStr(fila, "solped"); got != "TEST-SOLPED-01" {
		t.Errorf("solped = %q", got)
	}

	data["solped"] = "UPDATED-SOLPED"
	data["id_expediente"] = id
	_, err = m.GuardarFila("expedientes", data)
	if err != nil {
		t.Fatalf("GuardarFila update: %v", err)
	}

	fila, err = m.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("ObtenerFilaPorId after update: %v", err)
	}
	if got := rowGetStr(fila, "solped"); got != "UPDATED-SOLPED" {
		t.Errorf("solped after update = %q, want UPDATED-SOLPED", got)
	}
}

func TestGuardarFila_MultipleDocumentos(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":      "MULTI-DOC-01",
		"id_gerencia": 1,
		"id_estatus":  1,
	}, []int64{1, 2, 2})
	if err != nil {
		t.Fatalf("insert with multiple documents: %v", err)
	}
	row, err := app.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("read with multiple documents: %v", err)
	}
	docs, ok := row["documentos"].([]Row)
	if !ok || len(docs) != 2 {
		t.Fatalf("documents = %#v, want two associated documents", row["documentos"])
	}

	_, err = app.GuardarFila("expedientes", map[string]interface{}{
		"id_expediente": id,
		"solped":        "MULTI-DOC-01",
		"id_gerencia":   1,
		"id_estatus":    1,
	}, []int64{2, 3})
	if err != nil {
		t.Fatalf("replace documents: %v", err)
	}
	row, err = app.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("read after replacement: %v", err)
	}
	docs, ok = row["documentos"].([]Row)
	if !ok || len(docs) != 2 || rowGetStr(docs[0], "id") == "1" || rowGetStr(docs[1], "id") == "1" {
		t.Fatalf("documents after replacement = %#v", row["documentos"])
	}
}

func TestGuardarFila_SnapshotDocumentosConsolidado(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{"solped": "SNAP-01", "id_estatus": 1}, []int64{1, 2})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	var count int
	var docs string
	if err := app.db.QueryRow("SELECT COUNT(*), MAX(documentos) FROM historial_movimientos WHERE id_expediente = ?", id).Scan(&count, &docs); err != nil {
		t.Fatalf("snapshot insert: %v", err)
	}
	if count != 1 || docs == "" {
		t.Fatalf("unexpected initial snapshot count=%d docs=%q", count, docs)
	}
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{"id_expediente": id, "solped": "SNAP-01", "id_estatus": 1}, []int64{3, 4}); err != nil {
		t.Fatalf("replace: %v", err)
	}
	if err := app.db.QueryRow("SELECT COUNT(*), MAX(documentos) FROM historial_movimientos WHERE id_expediente = ?", id).Scan(&count, &docs); err != nil {
		t.Fatalf("snapshot replacement: %v", err)
	}
	if count != 2 || docs == "" {
		t.Fatalf("unexpected replacement snapshot count=%d docs=%q", count, docs)
	}
}

func TestGuardarFila_ClearFields(t *testing.T) {
	app := testApp(t)
	m := app

	id, err := m.GuardarFila("expedientes", map[string]interface{}{
		"solped":        "CLEAR-TEST",
		"id_gerencia":   1,
		"id_estatus":    1,
		"observaciones": "should be cleared",
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	_, err = m.GuardarFila("expedientes", map[string]interface{}{
		"id_expediente": id,
		"solped":        "CLEAR-TEST",
		"id_gerencia":   1,
		"id_estatus":    1,
		"observaciones": nil,
	})
	if err != nil {
		t.Fatalf("update with nil observaciones: %v", err)
	}

	fila, err := m.ObtenerFilaPorId("expedientes", int(id))
	if err != nil {
		t.Fatalf("ObtenerFilaPorId: %v", err)
	}
	if got := rowGetStr(fila, "observaciones"); got != "" {
		t.Errorf("observaciones should be cleared, got %q", got)
	}
}

func TestEliminarFila(t *testing.T) {
	app := testApp(t)
	m := app

	id, err := m.GuardarFila("expedientes", map[string]interface{}{
		"solped":      "DELETE-TEST",
		"id_gerencia": 1,
		"id_estatus":  1,
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}

	err = m.EliminarFila("expedientes", id)
	if err != nil {
		t.Fatalf("EliminarFila: %v", err)
	}

	_, err = m.ObtenerFilaPorId("expedientes", int(id))
	if err == nil {
		t.Error("expected error after delete, got nil")
	}
}

func TestUndoRedoRutaProcesos_Hoja(t *testing.T) {
	app := testApp(t)
	id, err := app.CrearRutaProcesosHoja("HOJA TEST")
	if err != nil {
		t.Fatalf("crear hoja: %v", err)
	}
	if id <= 0 {
		t.Fatalf("invalid id %d", id)
	}
	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("undo hoja: %v", err)
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_hoja WHERE nombre = ?", "HOJA TEST").Scan(&count); err != nil {
		t.Fatalf("query count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected hoja deleted after undo, got %d", count)
	}
	if err := app.RedoRutaProcesos(); err != nil {
		t.Fatalf("redo hoja: %v", err)
	}
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_hoja WHERE nombre = ?", "HOJA TEST").Scan(&count); err != nil {
		t.Fatalf("query count redo: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected hoja restored after redo, got %d", count)
	}
}

func TestUndoRedoRutaProcesos_Junta(t *testing.T) {
	app := testApp(t)
	hojaID, err := app.CrearRutaProcesosHoja("HOJA SEED")
	if err != nil {
		t.Fatalf("crear hoja seed: %v", err)
	}
	jid, err := app.CrearRutaProcesosJunta(int(hojaID), 0, "99", "2026-01-01", "JUNTA PRUEBA")
	if err != nil {
		t.Fatalf("crear junta: %v", err)
	}
	if jid <= 0 {
		t.Fatalf("invalid junta id %d", jid)
	}
	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("undo junta: %v", err)
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_junta WHERE numero = '99' AND nombre = ?", "JUNTA PRUEBA").Scan(&count); err != nil {
		t.Fatalf("query junta count: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected junta deleted after undo, got %d", count)
	}
	if err := app.RedoRutaProcesos(); err != nil {
		t.Fatalf("redo junta: %v", err)
	}
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_junta WHERE numero = '99' AND nombre = ?", "JUNTA PRUEBA").Scan(&count); err != nil {
		t.Fatalf("query junta count redo: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected junta restored after redo, got %d", count)
	}
}

func TestUndoRedoRutaProcesos_TruncaRedoYLimitaHistorial(t *testing.T) {
	app := testApp(t)
	for i := 0; i < 3; i++ {
		if _, err := app.CrearRutaProcesosHoja(fmt.Sprintf("HIST-%d", i)); err != nil {
			t.Fatalf("crear hoja %d: %v", i, err)
		}
	}
	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("undo rama: %v", err)
	}
	if _, err := app.CrearRutaProcesosHoja("HIST-NUEVA"); err != nil {
		t.Fatalf("crear nueva rama: %v", err)
	}
	if err := app.RedoRutaProcesos(); err == nil {
		t.Fatal("redo should be unavailable after a divergent action")
	}

	for i := 0; i < maxRutaProcesosHistory+5; i++ {
		if _, err := app.CrearRutaProcesosHoja(fmt.Sprintf("LIMITE-%d", i)); err != nil {
			t.Fatalf("crear hoja limite %d: %v", i, err)
		}
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_historico").Scan(&count); err != nil {
		t.Fatalf("contar historial: %v", err)
	}
	if count != maxRutaProcesosHistory {
		t.Fatalf("expected %d history entries, got %d", maxRutaProcesosHistory, count)
	}
}

func TestUndoRedo_LimitaHistorialGlobalPorBase(t *testing.T) {
	app := testApp(t)
	for i := 0; i < maxRutaProcesosHistory+10; i++ {
		tx, err := app.db.Begin()
		if err != nil {
			t.Fatalf("begin historial %d: %v", i, err)
		}
		scope := fmt.Sprintf("scope-%d", i%3)
		if err := recordUndoEntryTx(tx, scope, "crear", "prueba", int64(i), "", `{}`); err != nil {
			tx.Rollback()
			t.Fatalf("registrar historial %d: %v", i, err)
		}
		if err := tx.Commit(); err != nil {
			t.Fatalf("commit historial %d: %v", i, err)
		}
	}

	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM app_undo_entries`).Scan(&count); err != nil {
		t.Fatalf("contar historial global: %v", err)
	}
	if count != maxRutaProcesosHistory {
		t.Fatalf("expected %d global history entries, got %d", maxRutaProcesosHistory, count)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM app_undo_cursors AS cursor
		WHERE cursor.entry_id <> 0 AND NOT EXISTS (
			SELECT 1 FROM app_undo_entries AS entry WHERE entry.id = cursor.entry_id AND entry.scope = cursor.scope
		)`).Scan(&count); err != nil {
		t.Fatalf("contar cursores invalidos: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected valid history cursors, got %d invalid", count)
	}
}

func TestObtenerFilas(t *testing.T) {
	app := testApp(t)
	m := app

	for i := 0; i < 3; i++ {
		_, err := m.GuardarFila("expedientes", map[string]interface{}{
			"solped":      "FILAS-TEST",
			"id_gerencia": 1,
			"id_estatus":  1,
		})
		if err != nil {
			t.Fatalf("insert %d: %v", i, err)
		}
	}

	filas, err := m.ObtenerFilas("expedientes", "id_expediente DESC")
	if err != nil {
		t.Fatalf("ObtenerFilas: %v", err)
	}
	if len(filas) < 3 {
		t.Errorf("expected >= 3 rows, got %d", len(filas))
	}
}

func TestObtenerCatalogos(t *testing.T) {
	app := testApp(t)
	m := app

	cats, err := m.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos: %v", err)
	}
	if cats["gerencia"] == nil {
		t.Error("gerencia catalog should exist")
	}
	if cats["superintendencia"] == nil {
		t.Error("superintendencia catalog should exist")
	}
	if len(cats["gerencia"]) == 0 {
		t.Error("gerencia catalog should not be empty")
	}
}

func TestGuardarNuevoCatalogo(t *testing.T) {
	app := testApp(t)
	m := app

	id, err := m.GuardarNuevoCatalogo("cat_gerencia", "TEST-GERENCIA", nil)
	if err != nil {
		t.Fatalf("GuardarNuevoCatalogo: %v", err)
	}
	if id <= 0 {
		t.Errorf("expected new id > 0, got %d", id)
	}

	_, err = m.GuardarNuevoCatalogo("cat_gerencia", "TEST-GERENCIA", nil)
	if err == nil {
		t.Error("duplicate insert should fail")
	}
}

func TestAbrirBaseDatos_MigraRutaProcesosLegacy(t *testing.T) {
	path := t.TempDir() + "/legacy.db"
	db := openSQLiteWithSQL(t, path)
	if _, err := db.Exec(`
		CREATE TABLE ruta_procesos_hoja (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			nombre TEXT NOT NULL
		);
		CREATE TABLE ruta_procesos_junta (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			id_hoja INTEGER NOT NULL,
			numero INTEGER NOT NULL,
			consecutiva INTEGER NOT NULL,
			fecha TEXT NOT NULL,
			UNIQUE(id_hoja, numero)
		);
	`); err != nil {
		t.Fatalf("create legacy schema: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO ruta_procesos_hoja (nombre) VALUES ('HOJA LEGACY')`); err != nil {
		t.Fatalf("insert hoja: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO ruta_procesos_junta (id_hoja, numero, consecutiva, fecha) VALUES (1, 7, 1, '2026-01-01')`); err != nil {
		t.Fatalf("insert junta legacy: %v", err)
	}
	db.Close()

	app := NewApp()
	if err := app.AbrirBaseDatos(path); err != nil {
		t.Fatalf("AbrirBaseDatos legacy: %v", err)
	}
	defer app.CerrarBaseDatos()

	var count int
	if err := app.db.QueryRow(`SELECT COUNT(1) FROM pragma_table_info('ruta_procesos_junta') WHERE name = 'nombre'`).Scan(&count); err != nil {
		t.Fatalf("pragma table_info: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected nombre column after migration, got %d", count)
	}
	if err := app.db.QueryRow(`SELECT nombre FROM ruta_procesos_junta WHERE numero = 7`).Scan(new(string)); err != nil {
		t.Fatalf("read migrated junta: %v", err)
	}

	if err := app.AbrirBaseDatos(path); err != nil {
		t.Fatalf("AbrirBaseDatos legacy idempotent: %v", err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(1) FROM ruta_procesos_junta WHERE numero = 7`).Scan(&count); err != nil {
		t.Fatalf("count junta after reopen: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one junta after reopen, got %d", count)
	}
}

func TestAbrirBaseDatos_RutaProcesosActual(t *testing.T) {
	path := t.TempDir() + "/actual.db"
	openSQLiteWithSQL(t, path,
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	).Close()

	app := NewApp()
	if err := app.AbrirBaseDatos(path); err != nil {
		t.Fatalf("AbrirBaseDatos actual: %v", err)
	}
	defer app.CerrarBaseDatos()
}

func TestObtenerRutaProcesosData(t *testing.T) {
	app := testApp(t)
	m := app

	hojaID, err := m.CrearRutaProcesosHoja("Test")
	if err != nil {
		t.Fatalf("CrearRutaProcesosHoja: %v", err)
	}

	data, err := m.ObtenerRutaProcesosData(int(hojaID), 0)
	if err != nil {
		t.Fatalf("ObtenerRutaProcesosData: %v", err)
	}
	if len(data.Legend) == 0 {
		t.Error("legend should not be empty")
	}
	if data.Juntas == nil {
		t.Error("juntas should not be nil")
	}
	if data.Procesos == nil {
		t.Error("procesos should not be nil")
	}
	if len(data.Legend) < 6 {
		t.Errorf("expected at least 6 legend entries, got %d", len(data.Legend))
	}
}

func TestActualizarRutaProcesosLeyenda(t *testing.T) {
	app := testApp(t)
	m := app

	legID, err := m.CrearRutaProcesosLeyenda("TEST", "#123456", "global", nil, nil)
	if err != nil {
		t.Fatalf("CrearRutaProcesosLeyenda: %v", err)
	}

	err = m.ActualizarRutaProcesosLeyenda(int(legID), "TEST-UPDATED", "#654321")
	if err != nil {
		t.Fatalf("ActualizarRutaProcesosLeyenda: %v", err)
	}

	hojaID, err := m.CrearRutaProcesosHoja("Test")
	if err != nil {
		t.Fatalf("CrearRutaProcesosHoja: %v", err)
	}

	data, err := m.ObtenerRutaProcesosData(int(hojaID), 0)
	if err != nil {
		t.Fatalf("ObtenerRutaProcesosData: %v", err)
	}

	var found bool
	for _, leg := range data.Legend {
		if leg.ID == int(legID) {
			found = true
			if leg.Nombre != "TEST-UPDATED" {
				t.Errorf("expected nombre TEST-UPDATED, got %s", leg.Nombre)
			}
			if leg.Color != "#654321" {
				t.Errorf("expected color #654321, got %s", leg.Color)
			}
			break
		}
	}
	if !found {
		t.Error("updated legend not found in ObtenerRutaProcesosData")
	}
}

func TestUndoRutaProcesos_RestauraLeyendasGlobales(t *testing.T) {
	app := testApp(t)
	id, err := app.CrearRutaProcesosLeyenda("GLOBAL TEMPORAL", "#123456", "global", nil, nil)
	if err != nil {
		t.Fatalf("crear leyenda global: %v", err)
	}
	if id == 0 {
		t.Fatal("expected generated legend id")
	}
	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("undo leyenda global: %v", err)
	}
	var count int
	if err := app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE nombre = ?", "GLOBAL TEMPORAL").Scan(&count); err != nil {
		t.Fatalf("contar leyenda global: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected global legend removed after undo, got %d", count)
	}
}

func TestCrearJunta(t *testing.T) {
	app := testApp(t)
	m := app

	hojaID, err := m.CrearRutaProcesosHoja("Test Junta")
	if err != nil {
		t.Fatalf("CrearRutaProcesosHoja: %v", err)
	}

	juntaID, err := m.CrearRutaProcesosJunta(int(hojaID), 1, "100", "2026-01-15", "JUNTA TEST")
	if err != nil {
		t.Fatalf("CrearRutaProcesosJunta: %v", err)
	}

	data, err := m.ObtenerRutaProcesosData(int(hojaID), int(juntaID))
	if err != nil {
		t.Fatalf("ObtenerRutaProcesosData: %v", err)
	}
	if data.CurrentJunta == nil {
		t.Fatal("CurrentJunta should not be nil")
	}
	if data.CurrentJunta.Numero != "100" {
		t.Errorf("expected numero 100, got %s", data.CurrentJunta.Numero)
	}
	if data.CurrentJunta.Fecha != "2026-01-15" {
		t.Errorf("expected fecha 2026-01-15, got %s", data.CurrentJunta.Fecha)
	}
	if data.CurrentJunta.Nombre != "JUNTA TEST" {
		t.Errorf("expected nombre JUNTA TEST, got %s", data.CurrentJunta.Nombre)
	}
}

func TestCrearBackup(t *testing.T) {
	app := testApp(t)
	m := app

	tmpDir := t.TempDir()
	m.dbPath = tmpDir + "/test.db"

	db2, err := sql.Open("sqlite3", m.dbPath+"?_journal_mode=WAL")
	if err != nil {
		t.Fatalf("create disk db: %v", err)
	}
	db2.Exec("CREATE TABLE IF NOT EXISTS t(x)")
	db2.Close()

	err = m.crearBackup()
	if err != nil {
		t.Fatalf("crearBackup: %v", err)
	}

	entries, _ := os.ReadDir(tmpDir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "test.db.bak") {
			return
		}
	}
	t.Error("no backup file found in temp dir")
}

func TestObtenerDocumentosPendientesTodos(t *testing.T) {
	app := testApp(t)
	filas, err := app.ObtenerDocumentosPendientesTodos()
	if err != nil {
		t.Fatalf("ObtenerDocumentosPendientesTodos failed: %v", err)
	}
	t.Logf("Got %d pendientes", len(filas))
}

func TestUndoJuntaFechaSequence(t *testing.T) {
	app := testApp(t)

	// 1. Crear Hoja
	hojaID, err := app.CrearRutaProcesosHoja("Junio 2026")
	if err != nil {
		t.Fatalf("crear hoja: %v", err)
	}

	// 2. Crear Junta
	juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "0", "2026-08-01", "JUNTA DIRECTIVA")
	if err != nil {
		t.Fatalf("crear junta: %v", err)
	}

	// 3. Crear Proceso
	procID, err := app.AgregarRutaProcesosProceso(int(juntaID), 1, "Proceso 1")
	if err != nil {
		t.Fatalf("crear proceso: %v", err)
	}

	// Imprimir historial antes de cambiar fecha
	rows, _ := app.db.Query("SELECT id, action FROM ruta_procesos_historico ORDER BY id ASC")
	for rows.Next() {
		var id int
		var action string
		rows.Scan(&id, &action)
		t.Logf("History Entry before date change: id=%d, action=%s", id, action)
	}
	rows.Close()

	// 4. Cambiar fecha de junta
	err = app.ActualizarRutaProcesosJunta(int(juntaID), 1, "0", "2026-08-05", "JUNTA DIRECTIVA")
	if err != nil {
		t.Fatalf("actualizar junta: %v", err)
	}

	// Imprimir historial después de cambiar fecha
	rows, _ = app.db.Query("SELECT id, action FROM ruta_procesos_historico ORDER BY id ASC")
	for rows.Next() {
		var id int
		var action string
		rows.Scan(&id, &action)
		t.Logf("History Entry after date change: id=%d, action=%s", id, action)
	}
	rows.Close()

	var pos int
	app.db.QueryRow("SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1").Scan(&pos)
	t.Logf("Cursor position before Undo: %d", pos)

	// 5. Undo 1
	err = app.UndoRutaProcesos()
	if err != nil {
		t.Fatalf("undo 1: %v", err)
	}

	app.db.QueryRow("SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1").Scan(&pos)
	t.Logf("Cursor position after Undo 1: %d", pos)

	// Verificar si el proceso existe
	var procCount int
	app.db.QueryRow("SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?", procID).Scan(&procCount)
	t.Logf("Process count after Undo 1: %d", procCount)

	// Verificar la fecha de la junta
	var fechaJunta string
	app.db.QueryRow("SELECT fecha FROM ruta_procesos_junta WHERE id = ?", juntaID).Scan(&fechaJunta)
	t.Logf("Junta fecha after Undo 1: %s", fechaJunta)
}
