package main

import (
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func testAppWithPapelera(t *testing.T) *App {
	t.Helper()
	path := t.TempDir() + "/test_papelera.db"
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
	return &App{db: db, dbPath: path}
}

func TestPapeleraRestaurarYBorrar(t *testing.T) {
	app := testAppWithPapelera(t)

	// 1. Insert a record in "expedientes"
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":      "PAPELERA-TEST",
		"id_gerencia": 1,
		"id_estatus":  1,
	})
	if err != nil {
		t.Fatalf("guardar registro: %v", err)
	}

	// 2. Delete the record (which moves it to the papelera)
	err = app.EliminarFilas("expedientes", []int64{id})
	if err != nil {
		t.Fatalf("eliminar registro: %v", err)
	}

	// 3. Verify it is in the papelera
	items, err := app.PapeleraListar()
	if err != nil {
		t.Fatalf("listar papelera: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("se esperaba 1 registro en la papelera, se obtuvieron %d", len(items))
	}
	if items[0].Identificador != "PAPELERA-TEST" {
		t.Errorf("identificador esperado PAPELERA-TEST, obtenido %q", items[0].Identificador)
	}

	papeleraID := items[0].ID

	// 4. Restore the record
	err = app.PapeleraRestaurar(papeleraID)
	if err != nil {
		t.Fatalf("restaurar registro: %v", err)
	}

	// 5. Verify the record is back in "expedientes"
	var count int
	err = app.db.QueryRow("SELECT COUNT(*) FROM expedientes WHERE id_expediente = ?", id).Scan(&count)
	if err != nil {
		t.Fatalf("consultar expedientes: %v", err)
	}
	if count != 1 {
		t.Errorf("se esperaba que el registro estuviera restaurado en la tabla, count=%d", count)
	}

	// 6. Verify the record is NO LONGER in the papelera
	items, err = app.PapeleraListar()
	if err != nil {
		t.Fatalf("listar papelera post-restaurar: %v", err)
	}
	if len(items) != 0 {
		t.Errorf("se esperaba que la papelera estuviera vacía, pero contiene %d elementos: %+v", len(items), items)
	}
}
