package main

import (
	"testing"
)

// TestObtenerCatalogosIncluyeValoresLegacySinPertenencia verifica que un
// valor de catálogo insertado sin fila en cat_hojas (legacy/importado por
// importar_datos.py) aparece en ObtenerCatalogos junto a los de la hoja
// activa, y que un valor que solo pertenece a OTRA hoja queda oculto.
func TestObtenerCatalogosIncluyeValoresLegacySinPertenencia(t *testing.T) {
	app := testAppHojas(t)

	res, err := app.db.Exec(`INSERT INTO cat_responsables (nombre) VALUES ('LEGACY IMPORTADO')`)
	if err != nil {
		t.Fatalf("insertar valor legacy: %v", err)
	}
	legacyID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId legacy: %v", err)
	}
	var pertenencia int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM cat_hojas WHERE tabla = 'cat_responsables' AND id_valor = ?`, legacyID).Scan(&pertenencia); err != nil {
		t.Fatalf("contar pertenencia legacy: %v", err)
	}
	if pertenencia != 0 {
		t.Fatalf("el valor legacy no debe tener pertenencia en cat_hojas, tiene %d", pertenencia)
	}

	// valor vinculado a la hoja activa (1, sembrada por la migración 009)
	res, err = app.db.Exec(`INSERT INTO cat_responsables (nombre) VALUES ('HOJA ACTIVA')`)
	if err != nil {
		t.Fatalf("insertar valor de hoja activa: %v", err)
	}
	activaID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId hoja activa: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO cat_hojas (tabla, id_valor, id_hoja) VALUES ('cat_responsables', ?, 1)`, activaID); err != nil {
		t.Fatalf("vincular valor a la hoja activa: %v", err)
	}

	// 2ª hoja creada directo en bd_hojas (no activa)
	res, err = app.db.Exec(`INSERT INTO bd_hojas (anio, activo) VALUES (2027, 0)`)
	if err != nil {
		t.Fatalf("insertar 2ª hoja: %v", err)
	}
	hoja2ID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId 2ª hoja: %v", err)
	}
	res, err = app.db.Exec(`INSERT INTO cat_responsables (nombre) VALUES ('OTRA HOJA')`)
	if err != nil {
		t.Fatalf("insertar valor de otra hoja: %v", err)
	}
	otraID, err := res.LastInsertId()
	if err != nil {
		t.Fatalf("LastInsertId otra hoja: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO cat_hojas (tabla, id_valor, id_hoja) VALUES ('cat_responsables', ?, ?)`, otraID, hoja2ID); err != nil {
		t.Fatalf("vincular valor a la otra hoja: %v", err)
	}

	// la hoja 1 sigue siendo la activa
	var activa int64
	if err := app.db.QueryRow(`SELECT id FROM bd_hojas WHERE activo = 1`).Scan(&activa); err != nil {
		t.Fatalf("leer hoja activa: %v", err)
	}
	if activa != 1 {
		t.Fatalf("hoja activa = %d, want 1", activa)
	}

	catalogs, err := app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos: %v", err)
	}
	tiene := func(nombre string) bool {
		for _, item := range catalogs["responsables"] {
			if item.Nombre == nombre {
				return true
			}
		}
		return false
	}
	if !tiene("LEGACY IMPORTADO") {
		t.Fatalf("el valor legacy sin pertenencia no aparece: %v", catalogs["responsables"])
	}
	if !tiene("HOJA ACTIVA") {
		t.Fatalf("el valor de la hoja activa no aparece: %v", catalogs["responsables"])
	}
	if tiene("OTRA HOJA") {
		t.Fatalf("el valor de la otra hoja no debe aparecer: %v", catalogs["responsables"])
	}
}

// TestObtenerCatalogosLegacyEnOtrasTablasConservaColsExtra verifica que la
// rama con hojas del LEFT JOIN respeta las columnas extra (id_gerencia,
// modulo) de cat_superintendencia y cat_documento para valores legacy.
func TestObtenerCatalogosLegacyConservaColsExtra(t *testing.T) {
	app := testAppHojas(t)

	// valores legacy sin pertenencia en cat_hojas
	if _, err := app.db.Exec(`INSERT INTO cat_superintendencia (nombre, id_gerencia) VALUES ('SUPER LEGACY', 1)`); err != nil {
		t.Fatalf("insertar superintendencia legacy: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO cat_documento (nombre, modulo) VALUES ('DOC LEGACY', 'global')`); err != nil {
		t.Fatalf("insertar documento legacy: %v", err)
	}

	catalogs, err := app.ObtenerCatalogos()
	if err != nil {
		t.Fatalf("ObtenerCatalogos: %v", err)
	}
	var superEncontrada, docEncontrado bool
	for _, item := range catalogs["superintendencia"] {
		if item.Nombre == "SUPER LEGACY" {
			superEncontrada = true
		}
	}
	for _, item := range catalogs["documento"] {
		if item.Nombre == "DOC LEGACY" {
			docEncontrado = true
		}
	}
	if !superEncontrada {
		t.Fatalf("superintendencia legacy no aparece: %v", catalogs["superintendencia"])
	}
	if !docEncontrado {
		t.Fatalf("documento legacy no aparece: %v", catalogs["documento"])
	}
}
