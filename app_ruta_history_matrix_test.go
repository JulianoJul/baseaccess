package main

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

type rutaHistoryFixture struct {
	hojaID       int64
	otherHojaID  int64
	juntaID      int64
	otherJuntaID int64
	week1ID      int64
	week2ID      int64
	week3ID      int64
	process1ID   int64
	process2ID   int64
	legend1ID    int64
	legend2ID    int64
	hojaLegendID int64
	cronogramaID int64
	createdID    int64
}

func TestRutaHistoryMutationMatrix(t *testing.T) {
	tests := []struct {
		name        string
		action      string
		mutate      func(*testing.T, *App, *rutaHistoryFixture)
		assertAfter func(*testing.T, *App, *rutaHistoryFixture)
	}{
		{
			name:   "hoja create",
			action: "hoja-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.CrearRutaProcesosHoja("HISTORY CREATED HOJA")
				if err != nil {
					t.Fatalf("CrearRutaProcesosHoja: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ? AND nombre = ?`, fixture.createdID, "HISTORY CREATED HOJA")
			},
		},
		{
			name:   "hoja delete",
			action: "hoja-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarRutaProcesosHoja(int(fixture.hojaID)); err != nil {
					t.Fatalf("EliminarRutaProcesosHoja: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ?`, fixture.hojaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id_hoja = ?`, fixture.hojaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, fixture.cronogramaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`, fixture.hojaLegendID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ?`, fixture.otherHojaID)
				assertRutaHistoryCount(t, app, 2, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id IN (?, ?)`, fixture.legend1ID, fixture.legend2ID)
			},
		},
		{
			name:   "junta create",
			action: "junta-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.CrearRutaProcesosJunta(int(fixture.hojaID), 2, "22", "2026-04-02", "HISTORY CREATED JUNTA")
				if err != nil {
					t.Fatalf("CrearRutaProcesosJunta: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id = ? AND id_hoja = ? AND numero = '22' AND consecutiva = 2 AND fecha = '2026-04-02' AND nombre = 'HISTORY CREATED JUNTA'`, fixture.createdID, fixture.hojaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM (
					SELECT id FROM ruta_procesos_leyenda WHERE ambito = 'global' OR (ambito = 'hoja' AND id_hoja = ?)
					EXCEPT
					SELECT id_leyenda FROM ruta_procesos_junta_leyenda WHERE id_junta = ?
				)`, fixture.hojaID, fixture.createdID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ? AND id_leyenda NOT IN (
					SELECT id FROM ruta_procesos_leyenda WHERE ambito = 'global' OR (ambito = 'hoja' AND id_hoja = ?)
				)`, fixture.createdID, fixture.hojaID)
			},
		},
		{
			name:   "junta update",
			action: "junta-update",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.ActualizarRutaProcesosJunta(int(fixture.juntaID), 7, "70", "2026-07-07", "HISTORY UPDATED JUNTA"); err != nil {
					t.Fatalf("ActualizarRutaProcesosJunta: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id = ? AND numero = '70' AND consecutiva = 7 AND fecha = '2026-07-07' AND nombre = 'HISTORY UPDATED JUNTA'`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 3, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 2, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, fixture.cronogramaID)
				assertRutaHistoryCount(t, app, 3, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ?`, fixture.juntaID)
			},
		},
		{
			name:   "junta delete",
			action: "junta-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarRutaProcesosJunta(int(fixture.juntaID)); err != nil {
					t.Fatalf("EliminarRutaProcesosJunta: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, fixture.cronogramaID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ?`, fixture.juntaID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id = ?`, fixture.otherJuntaID)
				assertRutaHistoryCount(t, app, 3, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id IN (?, ?, ?)`, fixture.legend1ID, fixture.legend2ID, fixture.hojaLegendID)
			},
		},
		{
			name:   "week add",
			action: "semana-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.AgregarRutaProcesosSemana(int(fixture.juntaID), 4, "2026-01-19", "2026-01-23")
				if err != nil {
					t.Fatalf("AgregarRutaProcesosSemana: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id = ? AND id_junta = ? AND numero = 4 AND fecha_inicio = '2026-01-19' AND fecha_fin = '2026-01-23'`, fixture.createdID, fixture.juntaID)
			},
		},
		{
			name:   "week delete",
			action: "semana-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarRutaProcesosSemanas(int(fixture.juntaID), []int{2}); err != nil {
					t.Fatalf("EliminarRutaProcesosSemanas: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id = ?`, fixture.week2ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id = ? AND numero = 1`, fixture.week1ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_semana WHERE id = ? AND numero = 2`, fixture.week3ID)
			},
		},
		{
			name:   "process add",
			action: "proceso-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.AgregarRutaProcesosProceso(int(fixture.juntaID), 99, "HISTORY CREATED PROCESS")
				if err != nil {
					t.Fatalf("AgregarRutaProcesosProceso: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ? AND id_junta = ? AND numero = 3 AND proceso = 'HISTORY CREATED PROCESS'`, fixture.createdID, fixture.juntaID)
			},
		},
		{
			name:   "process delete",
			action: "proceso-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarRutaProcesosProceso(int(fixture.process1ID)); err != nil {
					t.Fatalf("EliminarRutaProcesosProceso: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`, fixture.process1ID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id_junta_proceso = ?`, fixture.process1ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`, fixture.process2ID)
			},
		},
		{
			name:   "process reorder",
			action: "proceso-reordenar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.ReordenarRutaProcesosProceso(int(fixture.juntaID), int(fixture.process2ID), -1); err != nil {
					t.Fatalf("ReordenarRutaProcesosProceso: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ? AND numero = 2`, fixture.process1ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ? AND numero = 1`, fixture.process2ID)
			},
		},
		{
			name:   "legend create",
			action: "leyenda-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.CrearRutaProcesosLeyenda("HISTORY CREATED LEGEND", "#ABCDEF", "global", nil, nil)
				if err != nil {
					t.Fatalf("CrearRutaProcesosLeyenda: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ? AND nombre = 'HISTORY CREATED LEGEND' AND color = '#ABCDEF' AND ambito = 'global'`, fixture.createdID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id NOT IN (SELECT id_junta FROM ruta_procesos_junta_leyenda WHERE id_leyenda = ?)`, fixture.createdID)
			},
		},
		{
			name:   "legend update",
			action: "leyenda-update",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.ActualizarRutaProcesosLeyenda(int(fixture.legend2ID), "HISTORY UPDATED LEGEND", "#654321"); err != nil {
					t.Fatalf("ActualizarRutaProcesosLeyenda: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ? AND nombre = 'HISTORY UPDATED LEGEND' AND color = '#654321'`, fixture.legend2ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ? AND id_leyenda = ?`, fixture.juntaID, fixture.legend2ID)
			},
		},
		{
			name:   "legend delete",
			action: "leyenda-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarRutaProcesosLeyenda(int(fixture.legend2ID)); err != nil {
					t.Fatalf("EliminarRutaProcesosLeyenda: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`, fixture.legend2ID)
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_leyenda = ?`, fixture.legend2ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`, fixture.legend1ID)
			},
		},
		{
			name:   "legend toggle",
			action: "leyenda-bloquear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.ToggleBloquearRutaProcesosLeyenda(int(fixture.legend2ID)); err != nil {
					t.Fatalf("ToggleBloquearRutaProcesosLeyenda: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ? AND bloqueado = 1`, fixture.legend2ID)
			},
		},
		{
			name:   "legend reorder",
			action: "leyenda-reordenar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.ReordenarRutaProcesosLeyenda(int(fixture.juntaID), int(fixture.legend2ID), -1); err != nil {
					t.Fatalf("ReordenarRutaProcesosLeyenda: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ? AND id_leyenda = ? AND orden = 1`, fixture.juntaID, fixture.legend1ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ? AND id_leyenda = ? AND orden = 0`, fixture.juntaID, fixture.legend2ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_junta = ? AND id_leyenda = ? AND orden = 2`, fixture.juntaID, fixture.hojaLegendID)
			},
		},
		{
			name:   "cronograma create",
			action: "crono-crear",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				var err error
				fixture.createdID, err = app.GuardarCronogramaDia(int(fixture.process2ID), "2026-02-02", int(fixture.legend2ID), "HISTORY CREATED CRONOGRAMA")
				if err != nil {
					t.Fatalf("GuardarCronogramaDia: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ? AND id_junta_proceso = ? AND fecha = '2026-02-02' AND id_leyenda = ? AND nota = 'HISTORY CREATED CRONOGRAMA'`, fixture.createdID, fixture.process2ID, fixture.legend2ID)
			},
		},
		{
			name:   "cronograma delete",
			action: "crono-eliminar",
			mutate: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				if err := app.EliminarCronogramaDia(int(fixture.cronogramaID)); err != nil {
					t.Fatalf("EliminarCronogramaDia: %v", err)
				}
			},
			assertAfter: func(t *testing.T, app *App, fixture *rutaHistoryFixture) {
				assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, fixture.cronogramaID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`, fixture.process1ID)
				assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`, fixture.hojaLegendID)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			before := captureRutaHistoryState(t, app)

			test.mutate(t, app, fixture)
			after := captureRutaHistoryState(t, app)
			if after == before {
				t.Fatal("mutation did not change persistent Ruta state")
			}
			test.assertAfter(t, app, fixture)
			historyID := assertSingleRutaHistoryEntry(t, app, test.action, true)

			if err := app.UndoRutaProcesos(); err != nil {
				t.Fatalf("UndoRutaProcesos: %v", err)
			}
			if got := captureRutaHistoryState(t, app); got != before {
				t.Fatalf("Undo did not restore the complete Ruta state\nwant: %s\n got: %s", before, got)
			}
			assertSingleRutaHistoryEntry(t, app, test.action, false)

			if err := app.RedoRutaProcesos(); err != nil {
				t.Fatalf("RedoRutaProcesos: %v", err)
			}
			if got := captureRutaHistoryState(t, app); got != after {
				t.Fatalf("Redo did not restore the complete Ruta state\nwant: %s\n got: %s", after, got)
			}
			test.assertAfter(t, app, fixture)
			if gotID := assertSingleRutaHistoryEntry(t, app, test.action, true); gotID != historyID {
				t.Fatalf("Redo changed persistent history entry ID from %d to %d", historyID, gotID)
			}
		})
	}
}

func TestRutaHistoryPersistsAcrossReopenUndoRedo(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)
	before := captureRutaHistoryState(t, app)

	if err := app.ActualizarRutaProcesosLeyenda(int(fixture.legend2ID), "PERSISTED LEGEND", "#abcdef"); err != nil {
		t.Fatalf("ActualizarRutaProcesosLeyenda: %v", err)
	}
	after := captureRutaHistoryState(t, app)
	if after == before {
		t.Fatal("mutation did not change persistent Ruta state")
	}
	historyID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", true)
	canUndo, canRedo := app.EstadoRutaProcesos()
	if !canUndo || canRedo {
		t.Fatalf("history state after mutation = undo %t, redo %t; want true, false", canUndo, canRedo)
	}

	reopenTestAppDB(t, app)
	if got := captureRutaHistoryState(t, app); got != after {
		t.Fatalf("reopen changed mutated Ruta state\nwant: %s\n got: %s", after, got)
	}
	if gotID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", true); gotID != historyID {
		t.Fatalf("reopen changed history entry ID from %d to %d", historyID, gotID)
	}
	canUndo, canRedo = app.EstadoRutaProcesos()
	if !canUndo || canRedo {
		t.Fatalf("history state after reopen = undo %t, redo %t; want true, false", canUndo, canRedo)
	}

	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("UndoRutaProcesos after reopen: %v", err)
	}
	if got := captureRutaHistoryState(t, app); got != before {
		t.Fatalf("Undo after reopen did not restore exact Ruta state\nwant: %s\n got: %s", before, got)
	}
	if gotID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", false); gotID != historyID {
		t.Fatalf("Undo changed history entry ID from %d to %d", historyID, gotID)
	}
	canUndo, canRedo = app.EstadoRutaProcesos()
	if canUndo || !canRedo {
		t.Fatalf("history state after Undo = undo %t, redo %t; want false, true", canUndo, canRedo)
	}

	reopenTestAppDB(t, app)
	if got := captureRutaHistoryState(t, app); got != before {
		t.Fatalf("second reopen changed undone Ruta state\nwant: %s\n got: %s", before, got)
	}
	if gotID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", false); gotID != historyID {
		t.Fatalf("second reopen changed history entry ID from %d to %d", historyID, gotID)
	}
	canUndo, canRedo = app.EstadoRutaProcesos()
	if canUndo || !canRedo {
		t.Fatalf("history state after second reopen = undo %t, redo %t; want false, true", canUndo, canRedo)
	}

	if err := app.RedoRutaProcesos(); err != nil {
		t.Fatalf("RedoRutaProcesos after second reopen: %v", err)
	}
	if got := captureRutaHistoryState(t, app); got != after {
		t.Fatalf("Redo after second reopen did not restore exact Ruta state\nwant: %s\n got: %s", after, got)
	}
	if gotID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", true); gotID != historyID {
		t.Fatalf("Redo changed history entry ID from %d to %d", historyID, gotID)
	}
	canUndo, canRedo = app.EstadoRutaProcesos()
	if !canUndo || canRedo {
		t.Fatalf("history state after Redo = undo %t, redo %t; want true, false", canUndo, canRedo)
	}
}

func TestRutaHistoryNoOpReordersDoNotCreateHistory(t *testing.T) {
	tests := []struct {
		name    string
		reorder func(*App, *rutaHistoryFixture) error
	}{
		{
			name: "first process cannot move up",
			reorder: func(app *App, fixture *rutaHistoryFixture) error {
				return app.ReordenarRutaProcesosProceso(int(fixture.juntaID), int(fixture.process1ID), -1)
			},
		},
		{
			name: "first legend cannot move up",
			reorder: func(app *App, fixture *rutaHistoryFixture) error {
				return app.ReordenarRutaProcesosLeyenda(int(fixture.juntaID), int(fixture.legend1ID), -1)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			before := captureRutaHistoryState(t, app)

			if err := test.reorder(app, fixture); err != nil {
				t.Fatalf("no-op reorder: %v", err)
			}
			if got := captureRutaHistoryState(t, app); got != before {
				t.Fatalf("no-op reorder changed Ruta state\nwant: %s\n got: %s", before, got)
			}
			assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_historico`)
			assertRutaHistoryCount(t, app, 0, `SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`)
		})
	}
}

func TestRutaHistoryNoOpMutationsPreserveRedo(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*App, *rutaHistoryFixture) error
	}{
		{
			name: "toggle nonexistent legend",
			mutate: func(app *App, fixture *rutaHistoryFixture) error {
				return app.ToggleBloquearRutaProcesosLeyenda(99999)
			},
		},
		{
			name: "same-value legend update",
			mutate: func(app *App, fixture *rutaHistoryFixture) error {
				return app.ActualizarRutaProcesosLeyenda(int(fixture.legend2ID), "HISTORY LEGEND TWO", "#222222")
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			if err := app.ActualizarRutaProcesosLeyenda(int(fixture.legend2ID), "REDO LEGEND", "#abcdef"); err != nil {
				t.Fatalf("create redo entry: %v", err)
			}
			updated := captureRutaHistoryState(t, app)
			historyID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", true)
			if err := app.UndoRutaProcesos(); err != nil {
				t.Fatalf("UndoRutaProcesos: %v", err)
			}
			beforeNoOp := captureRutaHistoryState(t, app)

			if err := test.mutate(app, fixture); err != nil {
				t.Fatalf("no-op mutation: %v", err)
			}
			if got := captureRutaHistoryState(t, app); got != beforeNoOp {
				t.Fatalf("no-op mutation changed Ruta state\nwant: %s\n got: %s", beforeNoOp, got)
			}
			if gotID := assertSingleRutaHistoryEntry(t, app, "leyenda-update", false); gotID != historyID {
				t.Fatalf("no-op mutation changed history entry ID from %d to %d", historyID, gotID)
			}
			canUndo, canRedo := app.EstadoRutaProcesos()
			if canUndo || !canRedo {
				t.Fatalf("history state after no-op = undo %t, redo %t; want false, true", canUndo, canRedo)
			}

			if err := app.RedoRutaProcesos(); err != nil {
				t.Fatalf("RedoRutaProcesos after no-op: %v", err)
			}
			if got := captureRutaHistoryState(t, app); got != updated {
				t.Fatalf("Redo did not restore update after no-op\nwant: %s\n got: %s", updated, got)
			}
		})
	}
}

func TestGuardarCronogramaDiaRequiereLeyendaVinculadaALaJunta(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)
	otherLegendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'junta', 0)`, "OTHER JUNTA LEGEND", "#444444")
	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 0)`, fixture.otherJuntaID, otherLegendID)
	before := captureRutaHistoryState(t, app)

	id, err := app.GuardarCronogramaDia(int(fixture.process2ID), "2026-03-02", int(otherLegendID), "INVALID CROSS JUNTA")
	if err == nil || !strings.Contains(err.Error(), "vinculada") {
		t.Fatalf("GuardarCronogramaDia with unlinked legend error = %v", err)
	}
	if id != 0 {
		t.Fatalf("rejected GuardarCronogramaDia ID = %d, want 0", id)
	}
	if got := captureRutaHistoryState(t, app); got != before {
		t.Fatalf("rejected GuardarCronogramaDia changed Ruta state\nwant: %s\n got: %s", before, got)
	}
	assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_historico`)
	assertRutaHistoryCount(t, app, 0, `SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`)

	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 3)`, fixture.juntaID, otherLegendID)
	id, err = app.GuardarCronogramaDia(int(fixture.process2ID), "2026-03-02", int(otherLegendID), "VALID JUNTA LEGEND")
	if err != nil {
		t.Fatalf("GuardarCronogramaDia with linked legend: %v", err)
	}
	assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ? AND id_junta_proceso = ? AND id_leyenda = ?`, id, fixture.process2ID, otherLegendID)
	assertSingleRutaHistoryEntry(t, app, "crono-crear", true)
}

func TestGuardarCronogramaDiaAceptaAmbitosValidosVinculados(t *testing.T) {
	tests := []struct {
		name        string
		setupLegend func(*testing.T, *App, *rutaHistoryFixture) int64
	}{
		{
			name: "global",
			setupLegend: func(t *testing.T, app *App, fixture *rutaHistoryFixture) int64 {
				id := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'global', 0)`, "VALID GLOBAL", "#445566")
				insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 3)`, fixture.juntaID, id)
				return id
			},
		},
		{
			name: "hoja",
			setupLegend: func(t *testing.T, app *App, fixture *rutaHistoryFixture) int64 {
				return fixture.hojaLegendID
			},
		},
		{
			name: "junta",
			setupLegend: func(t *testing.T, app *App, fixture *rutaHistoryFixture) int64 {
				return fixture.legend2ID
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			legendID := test.setupLegend(t, app, fixture)

			id, err := app.GuardarCronogramaDia(int(fixture.process2ID), "2026-03-09", int(legendID), "VALID "+strings.ToUpper(test.name))
			if err != nil {
				t.Fatalf("GuardarCronogramaDia with %s legend: %v", test.name, err)
			}
			assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ? AND id_junta_proceso = ? AND id_leyenda = ?`, id, fixture.process2ID, legendID)
			assertSingleRutaHistoryEntry(t, app, "crono-crear", true)
		})
	}
}

func TestGuardarCronogramaDiaRechazaReferenciasFueraDeAmbitoSinMutar(t *testing.T) {
	tests := []struct {
		name      string
		wantError string
		setup     func(*testing.T, *App, *rutaHistoryFixture) (int, int)
	}{
		{
			name:      "leyenda de otra junta sin vinculo",
			wantError: "vinculada",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				legendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'junta', 0)`, "FOREIGN JUNTA", "#551111")
				insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 0)`, fixture.otherJuntaID, legendID)
				return int(fixture.process2ID), int(legendID)
			},
		},
		{
			name:      "vinculo obsoleto de otra hoja",
			wantError: "hoja",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				legendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, id_hoja, bloqueado) VALUES (?, ?, 'hoja', ?, 0)`, "STALE FOREIGN HOJA", "#552222", fixture.otherHojaID)
				insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 3)`, fixture.juntaID, legendID)
				return int(fixture.process2ID), int(legendID)
			},
		},
		{
			name:      "ambito importado invalido",
			wantError: "ámbito",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				legendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'importado', 0)`, "INVALID SCOPE", "#553333")
				insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 3)`, fixture.juntaID, legendID)
				return int(fixture.process2ID), int(legendID)
			},
		},
		{
			name:      "leyenda de hoja importada sin hoja",
			wantError: "hoja",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				legendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'hoja', 0)`, "MISSING HOJA SCOPE", "#554444")
				insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 3)`, fixture.juntaID, legendID)
				return int(fixture.process2ID), int(legendID)
			},
		},
		{
			name:      "proceso inexistente",
			wantError: "proceso no encontrado",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				return 999999, int(fixture.legend2ID)
			},
		},
		{
			name:      "leyenda inexistente",
			wantError: "leyenda no encontrada",
			setup: func(t *testing.T, app *App, fixture *rutaHistoryFixture) (int, int) {
				return int(fixture.process2ID), 999999
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			processID, legendID := test.setup(t, app, fixture)
			before := captureRutaHistoryState(t, app)

			id, err := app.GuardarCronogramaDia(processID, "2026-03-10", legendID, "REJECTED")
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("GuardarCronogramaDia error = %v, want containing %q", err, test.wantError)
			}
			if id != 0 {
				t.Fatalf("rejected GuardarCronogramaDia ID = %d, want 0", id)
			}
			if got := captureRutaHistoryState(t, app); got != before {
				t.Fatalf("rejected GuardarCronogramaDia changed Ruta state\nwant: %s\n got: %s", before, got)
			}
			assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE fecha = '2026-03-10' AND nota = 'REJECTED'`)
			assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_historico`)
			assertRutaHistoryCount(t, app, 0, `SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`)
		})
	}
}

func TestRutaProcesosCronogramaTemplateFiltraLeyendasPorProceso(t *testing.T) {
	source, err := os.ReadFile("web/templates/ruta_procesos.html")
	if err != nil {
		t.Fatalf("read ruta_procesos template: %v", err)
	}
	text := string(source)
	markers := []string{
		"var proc = procesos.find(function(p) { return p.id === procId; });",
		"junta_legend.filter(function(jl)",
		"jl.id_junta === proc.id_junta",
		"item.id === jl.id_leyenda",
		"l.ambito !== 'global' && l.ambito !== 'hoja' && l.ambito !== 'junta'",
		"l.id_hoja !== procJunta.id_hoja",
	}
	for _, marker := range markers {
		if !strings.Contains(text, marker) {
			t.Errorf("ruta cronograma template missing scope marker %q", marker)
		}
	}
	if processIndex, linksIndex := strings.Index(text, markers[0]), strings.Index(text, markers[1]); processIndex < 0 || linksIndex < 0 || processIndex > linksIndex {
		t.Error("abrirEditarCronograma must resolve the process before filtering junta legend links")
	}
}

func TestEliminarRutaProcesosHojaRechazaCronogramaEntreHojas(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)
	otherProcessID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_proceso(id_junta, numero, proceso) VALUES (?, 1, ?)`, fixture.otherJuntaID, "OTHER HOJA PROCESS")
	otherLegendID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES (?, ?, 'junta', 0)`, "OTHER HOJA LEGEND", "#555555")
	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 0)`, fixture.otherJuntaID, otherLegendID)
	outsideCronogramaID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_cronograma(id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?)`, otherProcessID, "2026-03-02", otherLegendID, "OUTSIDE CRONOGRAMA")
	crossHojaCronogramaID := insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_cronograma(id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?)`, otherProcessID, "2026-03-03", fixture.hojaLegendID, "CROSS HOJA CRONOGRAMA")
	before := captureRutaHistoryState(t, app)

	if err := app.EliminarRutaProcesosHoja(int(fixture.hojaID)); err == nil || !strings.Contains(err.Error(), "referencia inconsistente") {
		t.Fatalf("EliminarRutaProcesosHoja with cross-hoja cronograma error = %v", err)
	}
	if got := captureRutaHistoryState(t, app); got != before {
		t.Fatalf("rejected sheet deletion changed Ruta state\nwant: %s\n got: %s", before, got)
	}
	assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_historico`)
	assertRutaHistoryCount(t, app, 0, `SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`)

	if _, err := app.db.Exec(`DELETE FROM ruta_procesos_cronograma WHERE id = ?`, crossHojaCronogramaID); err != nil {
		t.Fatalf("remove inconsistent fixture: %v", err)
	}
	if err := app.EliminarRutaProcesosHoja(int(fixture.hojaID)); err != nil {
		t.Fatalf("EliminarRutaProcesosHoja normal path: %v", err)
	}
	assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ?`, fixture.hojaID)
	assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, fixture.cronogramaID)
	assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`, outsideCronogramaID)
	assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`, otherProcessID)
	assertSingleRutaHistoryEntry(t, app, "hoja-eliminar", true)
}

func seedRutaHistoryFixture(t *testing.T, app *App) *rutaHistoryFixture {
	t.Helper()
	fixture := &rutaHistoryFixture{}
	fixture.hojaID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_hoja(nombre) VALUES (?)`, "HISTORY HOJA")
	fixture.otherHojaID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_hoja(nombre) VALUES (?)`, "HISTORY OTHER HOJA")
	fixture.juntaID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta(id_hoja, numero, consecutiva, fecha, nombre) VALUES (?, ?, ?, ?, ?)`, fixture.hojaID, 1, 10, "2026-01-01", "HISTORY JUNTA")
	fixture.otherJuntaID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta(id_hoja, numero, consecutiva, fecha, nombre) VALUES (?, ?, ?, ?, ?)`, fixture.otherHojaID, 1, 20, "2026-02-01", "HISTORY OTHER JUNTA")

	fixture.week1ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_semana(id_junta, numero, fecha_inicio, fecha_fin) VALUES (?, ?, ?, ?)`, fixture.juntaID, 1, "2026-01-05", "2026-01-09")
	fixture.week2ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_semana(id_junta, numero, fecha_inicio, fecha_fin) VALUES (?, ?, ?, ?)`, fixture.juntaID, 2, "2026-01-12", "2026-01-16")
	fixture.week3ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_semana(id_junta, numero, fecha_inicio, fecha_fin) VALUES (?, ?, ?, ?)`, fixture.juntaID, 3, "2026-01-19", "2026-01-23")

	fixture.process1ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_proceso(id_junta, numero, proceso) VALUES (?, ?, ?)`, fixture.juntaID, 1, "HISTORY PROCESS ONE")
	fixture.process2ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_proceso(id_junta, numero, proceso) VALUES (?, ?, ?)`, fixture.juntaID, 2, "HISTORY PROCESS TWO")

	fixture.legend1ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, id_hoja, bloqueado) VALUES (?, ?, 'junta', NULL, 0)`, "HISTORY LEGEND ONE", "#111111")
	fixture.legend2ID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, id_hoja, bloqueado) VALUES (?, ?, 'junta', NULL, 0)`, "HISTORY LEGEND TWO", "#222222")
	fixture.hojaLegendID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, id_hoja, bloqueado) VALUES (?, ?, 'hoja', ?, 0)`, "HISTORY HOJA LEGEND", "#333333", fixture.hojaID)
	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, ?)`, fixture.juntaID, fixture.legend1ID, 0)
	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, ?)`, fixture.juntaID, fixture.legend2ID, 1)
	insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, ?)`, fixture.juntaID, fixture.hojaLegendID, 2)

	fixture.cronogramaID = insertRutaHistoryRow(t, app, `INSERT INTO ruta_procesos_cronograma(id_junta_proceso, fecha, id_leyenda, nota) VALUES (?, ?, ?, ?)`, fixture.process1ID, "2026-01-05", fixture.hojaLegendID, "HISTORY CRONOGRAMA")
	return fixture
}

func insertRutaHistoryRow(t *testing.T, app *App, query string, args ...interface{}) int64 {
	t.Helper()
	result, err := app.db.Exec(query, args...)
	if err != nil {
		t.Fatalf("seed Ruta fixture: %v", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("seed Ruta fixture LastInsertId: %v", err)
	}
	return id
}

func captureRutaHistoryState(t *testing.T, app *App) string {
	t.Helper()
	snapshot, err := app.captureRutaProcesosSnapshot()
	if err != nil {
		t.Fatalf("capture Ruta state: %v", err)
	}
	rowSets := []*[]map[string]interface{}{
		&snapshot.Hojas,
		&snapshot.Juntas,
		&snapshot.Semanas,
		&snapshot.Procesos,
		&snapshot.Cronograma,
		&snapshot.Leyendas,
		&snapshot.JuntaLeyenda,
	}
	for _, rows := range rowSets {
		sort.Slice(*rows, func(i, j int) bool {
			return undoInt((*rows)[i]["id"]) < undoInt((*rows)[j]["id"])
		})
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal Ruta state: %v", err)
	}
	return string(encoded)
}

func assertSingleRutaHistoryEntry(t *testing.T, app *App, wantAction string, active bool) int64 {
	t.Helper()
	assertRutaHistoryCount(t, app, 1, `SELECT COUNT(*) FROM ruta_procesos_historico`)

	var id int64
	var action, beforeState, afterState string
	if err := app.db.QueryRow(`SELECT id, action, before_state, after_state FROM ruta_procesos_historico`).Scan(&id, &action, &beforeState, &afterState); err != nil {
		t.Fatalf("read Ruta history entry: %v", err)
	}
	if action != wantAction {
		t.Fatalf("history action = %q, want %q", action, wantAction)
	}
	if !json.Valid([]byte(beforeState)) || !json.Valid([]byte(afterState)) {
		t.Fatalf("history entry %d contains invalid state JSON", id)
	}
	if beforeState == afterState {
		t.Fatalf("history entry %d does not describe a state change", id)
	}

	var cursor int64
	if err := app.db.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&cursor); err != nil {
		t.Fatalf("read Ruta history cursor: %v", err)
	}
	wantCursor := int64(0)
	if active {
		wantCursor = id
	}
	if cursor != wantCursor {
		t.Fatalf("history cursor = %d, want %d", cursor, wantCursor)
	}
	return id
}

func assertRutaHistoryCount(t *testing.T, app *App, want int, query string, args ...interface{}) {
	t.Helper()
	var got int
	if err := app.db.QueryRow(query, args...).Scan(&got); err != nil {
		t.Fatalf("query Ruta row count: %v", err)
	}
	if got != want {
		t.Fatalf("Ruta row count = %d, want %d for %q", got, want, query)
	}
}
