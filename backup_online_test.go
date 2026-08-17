package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestCopyDBOnlineIncludesUncheckpointedWALData(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.db")
	destination := filepath.Join(dir, "copy.db")
	db := openSQLiteWithSQL(t, source)
	if _, err := db.Exec(`PRAGMA wal_autocheckpoint=0; CREATE TABLE online_backup_test(id INTEGER PRIMARY KEY, value TEXT)`); err != nil {
		t.Fatalf("prepare WAL database: %v", err)
	}
	if _, err := db.Exec(`INSERT INTO online_backup_test(value) VALUES ('only-in-wal')`); err != nil {
		t.Fatalf("insert WAL-backed row: %v", err)
	}
	walInfo, err := os.Stat(source + "-wal")
	if err != nil {
		t.Fatalf("stat WAL: %v", err)
	}
	if walInfo.Size() == 0 {
		t.Fatal("source WAL is empty; test did not create WAL-backed data")
	}

	app := &App{db: db, dbPath: source}
	if err := app.copyDBOnline(destination); err != nil {
		t.Fatalf("copyDBOnline: %v", err)
	}
	copyDB, err := sql.Open("sqlite3", destination+"?_foreign_keys=on")
	if err != nil {
		t.Fatalf("open backup: %v", err)
	}
	defer copyDB.Close()
	var integrity, value string
	if err := copyDB.QueryRow(`PRAGMA integrity_check`).Scan(&integrity); err != nil {
		t.Fatalf("backup integrity check: %v", err)
	}
	if integrity != "ok" {
		t.Fatalf("backup integrity_check = %q", integrity)
	}
	if err := copyDB.QueryRow(`SELECT value FROM online_backup_test WHERE id = 1`).Scan(&value); err != nil {
		t.Fatalf("read WAL-backed row from backup: %v", err)
	}
	if value != "only-in-wal" {
		t.Fatalf("backup value = %q", value)
	}
}
