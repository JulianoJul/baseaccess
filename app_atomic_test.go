package main

import "testing"

func TestRutaProcesosMutationRollsBackWhenHistoryFails(t *testing.T) {
	app := testApp(t)
	if _, err := app.db.Exec(`CREATE TRIGGER fail_ruta_history BEFORE INSERT ON ruta_procesos_historico BEGIN SELECT RAISE(ABORT, 'history failed'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := app.CrearRutaProcesosHoja("ATOMIC"); err == nil {
		t.Fatal("expected history failure")
	}
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM ruta_procesos_hoja WHERE nombre = 'ATOMIC'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("mutation committed without history: %d rows", count)
	}
}

func TestRutaProcesosDeltaUpdatePreservesChildren(t *testing.T) {
	app := testApp(t)
	hojaID, err := app.CrearRutaProcesosHoja("DELTA")
	if err != nil {
		t.Fatal(err)
	}
	juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "1", "2026-01-01", "ANTES")
	if err != nil {
		t.Fatal(err)
	}
	procesoID, err := app.AgregarRutaProcesosProceso(int(juntaID), 1, "HIJO")
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ActualizarRutaProcesosJunta(int(juntaID), 1, "1", "2026-01-02", "DESPUES"); err != nil {
		t.Fatal(err)
	}
	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatal(err)
	}
	var nombre string
	var childCount int
	if err := app.db.QueryRow(`SELECT nombre FROM ruta_procesos_junta WHERE id = ?`, juntaID).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`, procesoID).Scan(&childCount); err != nil {
		t.Fatal(err)
	}
	if nombre != "ANTES" || childCount != 1 {
		t.Fatalf("undo result nombre=%q children=%d", nombre, childCount)
	}
}

func TestCatalogCacheCopiesAndMutationInvalidation(t *testing.T) {
	app := testApp(t)
	catalogs, err := app.ObtenerCatalogos()
	if err != nil {
		t.Fatal(err)
	}
	original := catalogs["gerencia"][0].Nombre
	catalogs["gerencia"][0].Nombre = "MUTATED BY CALLER"
	again, err := app.ObtenerCatalogos()
	if err != nil {
		t.Fatal(err)
	}
	if again["gerencia"][0].Nombre != original {
		t.Fatal("caller mutated the catalog cache")
	}

	id, err := app.GuardarNuevoCatalogo("cat_empresas", "CACHE CREATE", map[string]interface{}{"scope": "expedientes"})
	if err != nil {
		t.Fatal(err)
	}
	if err := app.ActualizarCatalogo("cat_empresas", id, "CACHE UPDATE", map[string]interface{}{"scope": "expedientes"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatal(err)
	}
	var nombre string
	if err := app.db.QueryRow(`SELECT nombre FROM cat_empresas WHERE id = ?`, id).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	if nombre != "CACHE CREATE" {
		t.Fatalf("undo update restored %q", nombre)
	}
	if err := app.EliminarCatalogo("cat_empresas", id, "expedientes"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.UndoModulo("expedientes"); err != nil {
		t.Fatal(err)
	}
	if err := app.db.QueryRow(`SELECT nombre FROM cat_empresas WHERE id = ?`, id).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	if nombre != "CACHE CREATE" {
		t.Fatalf("undo delete restored %q", nombre)
	}
}
