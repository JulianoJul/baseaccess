package main

import (
	"fmt"
	"path/filepath"
	"testing"
)

func BenchmarkSQLFilteringPagination(b *testing.B) {
	for _, rowCount := range []int{1_000, 10_000} {
		b.Run(fmt.Sprintf("rows_%d", rowCount), func(b *testing.B) {
			app := benchmarkApp(b)
			tx, err := app.db.Begin()
			if err != nil {
				b.Fatal(err)
			}
			stmt, err := tx.Prepare(`INSERT INTO expedientes(solped,id_gerencia,id_estatus,descripcion_proceso) VALUES (?,?,?,?)`)
			if err != nil {
				b.Fatal(err)
			}
			for i := 0; i < rowCount; i++ {
				description := "ordinary pagination row"
				if i%100 == 0 {
					description = "needle representative match"
				}
				if _, err := stmt.Exec(fmt.Sprintf("BENCH-%06d", i), 1, 1, description); err != nil {
					b.Fatal(err)
				}
			}
			if err := stmt.Close(); err != nil {
				b.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				rows, pages, err := app.ObtenerFilasPaginadoConFiltro("expedientes", "id_expediente DESC", "needle", 10, 25)
				if err != nil {
					b.Fatal(err)
				}
				if len(rows) == 0 || pages < 1 {
					b.Fatalf("unexpected result: rows=%d pages=%d", len(rows), pages)
				}
			}
		})
	}
}

func BenchmarkCRUD(b *testing.B) {
	app := benchmarkApp(b)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		id, err := app.GuardarFila("memorandums", map[string]interface{}{
			"asunto":     "benchmark create",
			"id_estatus": 1,
		})
		if err != nil {
			b.Fatal(err)
		}
		if _, err := app.GuardarFila("memorandums", map[string]interface{}{
			"id_memorandum": id,
			"asunto":        "benchmark update",
			"id_estatus":    1,
		}); err != nil {
			b.Fatal(err)
		}
		if err := app.EliminarFila("memorandums", id); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRutaHistoryMutationDeltaGrowth(b *testing.B) {
	for _, children := range []int{0, 1_000} {
		b.Run(fmt.Sprintf("unrelated_children_%d", children), func(b *testing.B) {
			app := benchmarkApp(b)
			hojaID, err := app.CrearRutaProcesosHoja("BENCH DELTA")
			if err != nil {
				b.Fatal(err)
			}
			juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "1", "2026-01-01", "BENCH DELTA")
			if err != nil {
				b.Fatal(err)
			}
			tx, err := app.db.Begin()
			if err != nil {
				b.Fatal(err)
			}
			stmt, err := tx.Prepare(`INSERT INTO ruta_procesos_junta_proceso(id_junta,numero,proceso) VALUES (?,?,?)`)
			if err != nil {
				b.Fatal(err)
			}
			for i := 0; i < children; i++ {
				if _, err := stmt.Exec(juntaID, i+1, "preseeded child"); err != nil {
					b.Fatal(err)
				}
			}
			if err := stmt.Close(); err != nil {
				b.Fatal(err)
			}
			if err := tx.Commit(); err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()
			b.ResetTimer()
			var i int
			for b.Loop() {
				if err := app.ActualizarRutaProcesosJunta(int(juntaID), 1, "1", "2026-01-01", fmt.Sprintf("mutation-%d", i)); err != nil {
					b.Fatal(err)
				}
				i++
			}
			b.StopTimer()
			var entries int
			var bytes int64
			if err := app.db.QueryRow(`SELECT COUNT(*), COALESCE(SUM(LENGTH(before_state)+LENGTH(after_state)),0) FROM ruta_procesos_historico`).Scan(&entries, &bytes); err != nil {
				b.Fatal(err)
			}
			if entries > 0 {
				b.ReportMetric(float64(bytes)/float64(entries), "history-B/entry")
			}
		})
	}
}

func benchmarkApp(b *testing.B) *App {
	b.Helper()
	app := NewApp()
	path := filepath.Join(b.TempDir(), "benchmark.db")
	if err := app.AbrirBaseDatos(path); err != nil {
		b.Fatalf("open benchmark database: %v", err)
	}
	// Timed mutations must not include rotating an online backup.
	app.dbPath = ""
	b.Cleanup(func() { app.CerrarBaseDatos() })
	return app
}
