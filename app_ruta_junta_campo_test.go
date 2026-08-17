package main

import (
	"strings"
	"testing"
)

func juntaCampoRow(t *testing.T, app *App, id int64) (int, int, string, string) {
	t.Helper()
	var numero, consecutiva int
	var fecha, nombre string
	if err := app.db.QueryRow(`SELECT numero, consecutiva, fecha, nombre FROM ruta_procesos_junta WHERE id = ?`, id).Scan(&numero, &consecutiva, &fecha, &nombre); err != nil {
		t.Fatalf("read junta row: %v", err)
	}
	return numero, consecutiva, fecha, nombre
}

func TestActualizarRutaProcesosJuntaCampoSoloColumnaIndicada(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)

	if err := app.ActualizarRutaProcesosJuntaCampo(int(fixture.juntaID), "numero", "7"); err != nil {
		t.Fatalf("ActualizarRutaProcesosJuntaCampo numero: %v", err)
	}
	numero, consecutiva, fecha, nombre := juntaCampoRow(t, app, fixture.juntaID)
	if numero != 7 || consecutiva != 10 || fecha != "2026-01-01" || nombre != "HISTORY JUNTA" {
		t.Fatalf("junta row = numero %d, consecutiva %d, fecha %q, nombre %q; want 7, 10, 2026-01-01, HISTORY JUNTA", numero, consecutiva, fecha, nombre)
	}
	assertSingleRutaHistoryEntry(t, app, "junta-update", true)
}

func TestActualizarRutaProcesosJuntaCampoUndoReverteSoloElCampo(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)

	if err := app.ActualizarRutaProcesosJuntaCampo(int(fixture.juntaID), "numero", "7"); err != nil {
		t.Fatalf("ActualizarRutaProcesosJuntaCampo numero: %v", err)
	}
	if err := app.ActualizarRutaProcesosJuntaCampo(int(fixture.juntaID), "nombre", "NUEVO NOMBRE"); err != nil {
		t.Fatalf("ActualizarRutaProcesosJuntaCampo nombre: %v", err)
	}
	var firstID int64
	if err := app.db.QueryRow(`SELECT MIN(id) FROM ruta_procesos_historico`).Scan(&firstID); err != nil {
		t.Fatalf("read first history entry id: %v", err)
	}
	assertRutaHistoryCount(t, app, 2, `SELECT COUNT(*) FROM ruta_procesos_historico`)

	if err := app.UndoRutaProcesos(); err != nil {
		t.Fatalf("UndoRutaProcesos: %v", err)
	}
	numero, consecutiva, fecha, nombre := juntaCampoRow(t, app, fixture.juntaID)
	if numero != 7 || consecutiva != 10 || fecha != "2026-01-01" || nombre != "HISTORY JUNTA" {
		t.Fatalf("junta row after undo = numero %d, consecutiva %d, fecha %q, nombre %q; want 7, 10, 2026-01-01, HISTORY JUNTA", numero, consecutiva, fecha, nombre)
	}
	var pos int64
	if err := app.db.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&pos); err != nil {
		t.Fatalf("read history cursor: %v", err)
	}
	if pos != firstID {
		t.Fatalf("history cursor after undo = %d, want %d", pos, firstID)
	}
}

func TestActualizarRutaProcesosJuntaCampoRechazaValoresInvalidos(t *testing.T) {
	tests := []struct {
		name      string
		campo     string
		valor     string
		wantError string
	}{
		{name: "campo inválido", campo: "proceso", valor: "x", wantError: "campo inválido"},
		{name: "nombre vacío", campo: "nombre", valor: "   ", wantError: "no puede estar vacío"},
		{name: "numero vacío", campo: "numero", valor: "   ", wantError: "no puede estar vacío"},
		{name: "consecutiva no numérica", campo: "consecutiva", valor: "abc", wantError: "valor numérico inválido"},
		{name: "fecha vacía", campo: "fecha", valor: "", wantError: "no puede estar vacía"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			app := testApp(t)
			fixture := seedRutaHistoryFixture(t, app)
			before := captureRutaHistoryState(t, app)

			err := app.ActualizarRutaProcesosJuntaCampo(int(fixture.juntaID), test.campo, test.valor)
			if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("ActualizarRutaProcesosJuntaCampo error = %v, want containing %q", err, test.wantError)
			}
			numero, consecutiva, fecha, nombre := juntaCampoRow(t, app, fixture.juntaID)
			if numero != 1 || consecutiva != 10 || fecha != "2026-01-01" || nombre != "HISTORY JUNTA" {
				t.Fatalf("rejected update changed junta row: numero %d, consecutiva %d, fecha %q, nombre %q", numero, consecutiva, fecha, nombre)
			}
			if got := captureRutaHistoryState(t, app); got != before {
				t.Fatalf("rejected update changed Ruta state\nwant: %s\n got: %s", before, got)
			}
			assertRutaHistoryCount(t, app, 0, `SELECT COUNT(*) FROM ruta_procesos_historico`)
			assertRutaHistoryCount(t, app, 0, `SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`)
		})
	}
}

func TestActualizarRutaProcesosJuntaCampoFechaRegistraJuntaFecha(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)

	if err := app.ActualizarRutaProcesosJuntaCampo(int(fixture.juntaID), "fecha", "2026-08-05"); err != nil {
		t.Fatalf("ActualizarRutaProcesosJuntaCampo fecha: %v", err)
	}
	numero, consecutiva, fecha, nombre := juntaCampoRow(t, app, fixture.juntaID)
	if numero != 1 || consecutiva != 10 || fecha != "2026-08-05" || nombre != "HISTORY JUNTA" {
		t.Fatalf("junta row = numero %d, consecutiva %d, fecha %q, nombre %q; want 1, 10, 2026-08-05, HISTORY JUNTA", numero, consecutiva, fecha, nombre)
	}
	assertSingleRutaHistoryEntry(t, app, "junta-fecha", true)
}
