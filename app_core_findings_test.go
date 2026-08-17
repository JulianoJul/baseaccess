package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericMutationRollsBackWhenUndoHistoryFails(t *testing.T) {
	app := testApp(t)
	if _, err := app.db.Exec(`CREATE TRIGGER fail_app_undo BEFORE INSERT ON app_undo_entries BEGIN SELECT RAISE(ABORT, 'history failed'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{"solped": "ATOMIC", "id_estatus": 1}); err == nil {
		t.Fatal("expected Undo history failure")
	}
	for _, table := range []string{"expedientes", "historial_movimientos", "app_undo_entries"} {
		var count int
		if err := app.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&count); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("%s has %d committed rows after history failure", table, count)
		}
	}
}

func TestGenericUnknownUpdateReturnsControlledError(t *testing.T) {
	app := testApp(t)
	_, err := app.GuardarFila("expedientes", map[string]interface{}{
		"id_expediente": int64(987654321),
		"solped":        "MISSING",
	})
	if err == nil || !strings.Contains(err.Error(), "no encontrado") {
		t.Fatalf("expected controlled not-found error, got %v", err)
	}
}

func TestDeleteUndoRedoPreservesAuditHistoryAndDocuments(t *testing.T) {
	app := testApp(t)
	const documentID = int64(9901)
	if _, err := app.db.Exec(`INSERT INTO cat_documento(id,nombre,modulo) VALUES (?, 'AUDIT DOC', 'expedientes')`, documentID); err != nil {
		t.Fatal(err)
	}
	id, err := app.GuardarFila("expedientes", map[string]interface{}{"solped": "AUDIT-1", "id_estatus": 1}, []int64{documentID})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{"id_expediente": id, "solped": "AUDIT-2", "id_estatus": 1}, []int64{documentID}); err != nil {
		t.Fatal(err)
	}
	want := auditJSON(t, app.db, id)
	if err := app.EliminarFila("expedientes", id); err != nil {
		t.Fatal(err)
	}
	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatal(err)
	}
	if got := auditJSON(t, app.db, id); got != want {
		t.Fatalf("audit history changed after undo delete\nwant %s\ngot  %s", want, got)
	}
	var documentCount int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM expediente_documentos WHERE id_expediente = ? AND id_documento = ?`, id, documentID).Scan(&documentCount); err != nil {
		t.Fatal(err)
	}
	if documentCount != 1 {
		t.Fatalf("restored document count = %d", documentCount)
	}
	if _, err := app.RedoModulo("expedientes"); err != nil {
		t.Fatal(err)
	}
	var auditCount int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM historial_movimientos WHERE id_expediente = ?`, id).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 0 {
		t.Fatalf("redo delete left %d audit rows", auditCount)
	}
}

func auditJSON(t *testing.T, db *sql.DB, id int64) string {
	t.Helper()
	rows, err := queryRowsWith(db, `SELECT * FROM historial_movimientos WHERE id_expediente = ? ORDER BY id_movimiento`, id)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestForcedBackupFailureAbortsProtectedOperations(t *testing.T) {
	app := testApp(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{"solped": "KEEP", "id_estatus": 1})
	if err != nil {
		t.Fatal(err)
	}
	app.dbPath = filepath.Join(t.TempDir(), "missing", "database.db")
	if err := app.EliminarFila("expedientes", id); err == nil {
		t.Fatal("delete succeeded without a forced backup")
	}
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM expedientes WHERE id_expediente = ?`, id).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatal("delete changed data after backup failure")
	}
	if err := app.OptimizarBD(); err == nil {
		t.Fatal("optimization succeeded without a forced backup")
	}
	oldDB := app.db
	if err := app.AbrirBaseDatos(filepath.Join(t.TempDir(), "new.db")); err == nil {
		t.Fatal("database switch succeeded without a forced backup")
	}
	if app.db != oldDB {
		t.Fatal("database switch replaced the active database after backup failure")
	}
}

func TestSchemaVersionNewerThanSupportedIsRejected(t *testing.T) {
	path := filepath.Join(t.TempDir(), "future.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TABLE future_data(id INTEGER); INSERT INTO future_data VALUES (1); PRAGMA user_version = 999`); err != nil {
		t.Fatal(err)
	}
	db.Close()

	app := NewApp()
	if err := app.AbrirBaseDatos(path); err == nil || !strings.Contains(err.Error(), "no soportada") {
		t.Fatalf("expected unsupported-version error, got %v", err)
	}
	if app.db != nil {
		t.Fatal("future database remained open")
	}
	check, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var version, count int
	if err := check.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if err := check.QueryRow(`SELECT COUNT(*) FROM future_data`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if version != 999 || count != 1 {
		t.Fatalf("future database was modified: version=%d rows=%d", version, count)
	}
}

func TestMigration005ConvertsLegacyRecobroNumbers(t *testing.T) {
	db := openSQLiteWithSQL(t, filepath.Join(t.TempDir(), "legacy.db"),
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	if _, err := db.Exec(`PRAGMA user_version = 4;
		INSERT INTO recobros(asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd)
		VALUES ('LEGACY', '1.234,50', '10,25', 4.75, 999);
		INSERT INTO recobros(asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd)
		VALUES ('NULLS', NULL, NULL, NULL, 999);
		INSERT INTO recobros(asunto, servicios, beneficios, nota_debito_reverso, costo_servicio_usd)
		VALUES ('ROUNDING', '59.247,23', '10.664,50', NULL, 69911.73000000001)`); err != nil {
		t.Fatal(err)
	}
	if err := applySchemaMigrations(db); err != nil {
		t.Fatal(err)
	}
	var servicios, beneficios, notaDebitoReverso, costo, costoVista, costoHistorial float64
	var serviciosType, beneficiosType string
	if err := db.QueryRow(`SELECT servicios, beneficios, typeof(servicios), typeof(beneficios) FROM recobros WHERE asunto = 'LEGACY'`).Scan(&servicios, &beneficios, &serviciosType, &beneficiosType); err != nil {
		t.Fatal(err)
	}
	if servicios != 1234.5 || beneficios != 10.25 || serviciosType != "real" || beneficiosType != "real" {
		t.Fatalf("converted values = %v (%s), %v (%s)", servicios, serviciosType, beneficios, beneficiosType)
	}
	if err := db.QueryRow(`SELECT nota_debito_reverso, costo_servicio_usd FROM recobros WHERE asunto = 'LEGACY'`).Scan(&notaDebitoReverso, &costo); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM vw_reporte_recobros WHERE asunto = 'LEGACY'`).Scan(&costoVista); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM hist_recobros WHERE id_recobro = (SELECT id_recobro FROM recobros WHERE asunto = 'LEGACY')`).Scan(&costoHistorial); err != nil {
		t.Fatal(err)
	}
	if notaDebitoReverso != 4.75 || costo != 1240 || costoVista != 1240 || costoHistorial != 1240 {
		t.Fatalf("canonical migrated cost = %v + %v - %v = %v (view %v, history %v)", servicios, beneficios, notaDebitoReverso, costo, costoVista, costoHistorial)
	}
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM recobros WHERE asunto = 'NULLS'`).Scan(&costo); err != nil {
		t.Fatal(err)
	}
	if costo != 0 {
		t.Fatalf("canonical cost with NULL operands = %v, want 0", costo)
	}
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM recobros WHERE asunto = 'ROUNDING'`).Scan(&costo); err != nil {
		t.Fatal(err)
	}
	if costo != 69911.73 {
		t.Fatalf("rounded migrated cost = %.17g, want 69911.73", costo)
	}
	// Desde la migración 020 el costo es manual: un valor no derivado de la
	// fórmula debe poder guardarse tal cual.
	if _, err := db.Exec(`UPDATE recobros SET costo_servicio_usd = 999 WHERE asunto = 'LEGACY'`); err != nil {
		t.Fatalf("migration rejects a manual recobro cost: %v", err)
	}
	if err := db.QueryRow(`SELECT costo_servicio_usd FROM recobros WHERE asunto = 'LEGACY'`).Scan(&costo); err != nil {
		t.Fatal(err)
	}
	if costo != 999 {
		t.Fatalf("manual recobro cost = %v, want 999", costo)
	}
	for _, table := range []string{"recobros", "hist_recobros"} {
		for _, column := range []string{"servicios", "beneficios"} {
			var affinity string
			if err := db.QueryRow(`SELECT type FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&affinity); err != nil {
				t.Fatal(err)
			}
			if affinity != "REAL" {
				t.Fatalf("%s.%s affinity = %q", table, column, affinity)
			}
		}
	}
	var foreignKeyErrors int
	rows, err := db.Query(`PRAGMA foreign_key_check`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		foreignKeyErrors++
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatal(err)
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if foreignKeyErrors != 0 {
		t.Fatalf("migration left %d foreign-key errors", foreignKeyErrors)
	}
}

func TestMigration007AddsLegendReverseIndexes(t *testing.T) {
	// El esquema base (v0) incluye los módulos; la migración 009 (hojas/años)
	// opera sobre las tablas de módulos y catálogos.
	db := openSQLiteWithSQL(t, filepath.Join(t.TempDir(), "route-v6.db"),
		"data/sql/01_master_control_docs_presidencia.sql",
		"data/sql/02_modulos_adicionales.sql",
		"data/sql/03_ruta_procesos.sql",
	)
	if _, err := db.Exec(`PRAGMA user_version = 6`); err != nil {
		t.Fatal(err)
	}
	if err := applySchemaMigrations(db); err != nil {
		t.Fatal(err)
	}

	var version int
	if err := db.QueryRow(`PRAGMA user_version`).Scan(&version); err != nil {
		t.Fatal(err)
	}
	if version != currentSchemaVersion {
		t.Fatalf("schema version = %d, want %d", version, currentSchemaVersion)
	}

	tests := []struct {
		table string
		index string
	}{
		{"ruta_procesos_cronograma", "idx_ruta_cronograma_leyenda"},
		{"ruta_procesos_junta_leyenda", "idx_ruta_junta_leyenda_leyenda"},
	}
	for _, test := range tests {
		t.Run(test.index, func(t *testing.T) {
			var column string
			if err := db.QueryRow(`SELECT name FROM pragma_index_info(?)`, test.index).Scan(&column); err != nil {
				t.Fatal(err)
			}
			if column != "id_leyenda" {
				t.Fatalf("indexed column = %q, want id_leyenda", column)
			}

			var detail string
			query := fmt.Sprintf(`EXPLAIN QUERY PLAN SELECT id FROM %s WHERE id_leyenda = ?`, test.table)
			if err := db.QueryRow(query, 1).Scan(new(int), new(int), new(int), &detail); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(detail, test.index) {
				t.Fatalf("query plan %q does not use %s", detail, test.index)
			}
		})
	}
}
