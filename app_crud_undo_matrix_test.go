package main

import (
	"database/sql"
	"fmt"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestCRUDUndoRedoAllModulos(t *testing.T) {
	tests := []struct {
		modulo string
		campo  string
	}{
		{"expedientes", "solped"},
		{"requisiciones", "descripcion_materiales"},
		{"memorandums", "asunto"},
		{"recobros", "asunto"},
		{"valuaciones", "solped"},
		{"aprobacion_jd", "solped"},
		{"certificacion_bdu", "observaciones"},
		{"vacaciones", "observaciones"},
		{"reposos_medicos", "observaciones"},
	}
	if len(tests) != len(Modulos) {
		t.Fatalf("test matrix has %d modules, application has %d", len(tests), len(Modulos))
	}

	for _, tt := range tests {
		t.Run(tt.modulo, func(t *testing.T) {
			app := testApp(t)
			cfg := Modulos[tt.modulo]
			const docBefore, docAfter = int64(9001), int64(9002)
			if _, err := app.db.Exec(`INSERT INTO cat_documento(id,nombre,modulo) VALUES
				(?, 'MATRIX DOC BEFORE', 'global'), (?, 'MATRIX DOC AFTER', 'global')`, docBefore, docAfter); err != nil {
				t.Fatalf("seed documents: %v", err)
			}

			assertUndoState(t, app, tt.modulo, false, false)
			before := "before-" + tt.modulo
			id, err := app.GuardarFila(tt.modulo, map[string]interface{}{
				tt.campo:     before,
				"id_estatus": 1,
			}, []int64{docBefore})
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, before, []int64{docBefore})
			assertUndoState(t, app, tt.modulo, true, false)

			if _, err := app.UndoModulo(tt.modulo); err != nil {
				t.Fatalf("undo create: %v", err)
			}
			assertModuloMissing(t, app, tt.modulo, id)
			assertUndoState(t, app, tt.modulo, false, true)
			if _, err := app.RedoModulo(tt.modulo); err != nil {
				t.Fatalf("redo create: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, before, []int64{docBefore})

			after := "after-" + tt.modulo
			if _, err := app.GuardarFila(tt.modulo, map[string]interface{}{
				cfg.IDColumna: id,
				tt.campo:      after,
				"id_estatus":  1,
			}, []int64{docAfter}); err != nil {
				t.Fatalf("update: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, after, []int64{docAfter})
			if _, err := app.UndoModulo(tt.modulo); err != nil {
				t.Fatalf("undo update: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, before, []int64{docBefore})
			assertUndoState(t, app, tt.modulo, true, true)

			reopenTestAppDB(t, app)
			assertUndoState(t, app, tt.modulo, true, true)
			if _, err := app.RedoModulo(tt.modulo); err != nil {
				t.Fatalf("redo update after reopen: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, after, []int64{docAfter})

			if _, err := app.UndoModulo(tt.modulo); err != nil {
				t.Fatalf("undo update before branching: %v", err)
			}
			branch := "branch-" + tt.modulo
			if _, err := app.GuardarFila(tt.modulo, map[string]interface{}{
				cfg.IDColumna: id,
				tt.campo:      branch,
				"id_estatus":  1,
			}, []int64{docAfter}); err != nil {
				t.Fatalf("divergent update: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, branch, []int64{docAfter})
			assertUndoState(t, app, tt.modulo, true, false)
			if _, err := app.RedoModulo(tt.modulo); err == nil {
				t.Fatal("redo remained available after divergent update")
			}

			if err := app.EliminarFila(tt.modulo, id); err != nil {
				t.Fatalf("delete: %v", err)
			}
			assertModuloMissing(t, app, tt.modulo, id)
			if _, err := app.UndoModulo(tt.modulo); err != nil {
				t.Fatalf("undo delete: %v", err)
			}
			assertModuloRow(t, app, tt.modulo, id, tt.campo, branch, []int64{docAfter})
			assertUndoState(t, app, tt.modulo, true, true)
			if _, err := app.RedoModulo(tt.modulo); err != nil {
				t.Fatalf("redo delete: %v", err)
			}
			assertModuloMissing(t, app, tt.modulo, id)
			assertUndoState(t, app, tt.modulo, true, false)
		})
	}
}

func assertUndoState(t *testing.T, app *App, modulo string, wantUndo, wantRedo bool) {
	t.Helper()
	gotUndo, gotRedo := app.EstadoUndoModulo(modulo)
	if gotUndo != wantUndo || gotRedo != wantRedo {
		t.Fatalf("EstadoUndoModulo(%q) = (%v, %v), want (%v, %v)", modulo, gotUndo, gotRedo, wantUndo, wantRedo)
	}
}

func assertModuloMissing(t *testing.T, app *App, modulo string, id int64) {
	t.Helper()
	cfg := Modulos[modulo]
	var count int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, id).Scan(&count); err != nil {
		t.Fatalf("count missing row: %v", err)
	}
	if count != 0 {
		t.Fatalf("%s row %d still exists", modulo, id)
	}
}

func assertModuloRow(t *testing.T, app *App, modulo string, id int64, campo, want string, wantDocs []int64) {
	t.Helper()
	cfg := Modulos[modulo]
	var got sql.NullString
	if err := app.db.QueryRow(`SELECT `+campo+` FROM `+cfg.Tabla+` WHERE `+cfg.IDColumna+` = ?`, id).Scan(&got); err != nil {
		t.Fatalf("read %s row %d: %v", modulo, id, err)
	}
	if !got.Valid || got.String != want {
		t.Fatalf("%s.%s = %q, want %q", modulo, campo, got.String, want)
	}
	rel := documentosPorModulo[modulo]
	rows, err := app.db.Query(`SELECT id_documento FROM `+rel.tabla+` WHERE `+rel.fk+` = ? ORDER BY id_documento`, id)
	if err != nil {
		t.Fatalf("read document pivot: %v", err)
	}
	defer rows.Close()
	var gotDocs []int64
	for rows.Next() {
		var docID int64
		if err := rows.Scan(&docID); err != nil {
			t.Fatalf("scan document pivot: %v", err)
		}
		gotDocs = append(gotDocs, docID)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate document pivot: %v", err)
	}
	if fmt.Sprint(gotDocs) != fmt.Sprint(wantDocs) {
		t.Fatalf("%s documents = %v, want %v", modulo, gotDocs, wantDocs)
	}
}

func reopenTestAppDB(t *testing.T, app *App) {
	t.Helper()
	var seq int
	var name, path string
	if err := app.db.QueryRow(`SELECT seq, name, file FROM pragma_database_list WHERE name = 'main'`).Scan(&seq, &name, &path); err != nil {
		t.Fatalf("locate test database: %v", err)
	}
	if err := app.db.Close(); err != nil {
		t.Fatalf("close test database: %v", err)
	}
	db, err := sql.Open("sqlite3", path+dsnParams)
	if err != nil {
		t.Fatalf("reopen test database: %v", err)
	}
	if err := db.Ping(); err != nil {
		db.Close()
		t.Fatalf("ping reopened database: %v", err)
	}
	app.db = db
	t.Cleanup(func() { db.Close() })
}
