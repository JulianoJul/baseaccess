//go:build cgo

package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/mattn/go-sqlite3"
)

func (a *App) copyDBOnline(destPath string) error {
	if a.db == nil {
		return fmt.Errorf("no hay base de datos abierta")
	}
	if source, err := filepath.Abs(a.dbPath); err == nil {
		if destination, err := filepath.Abs(destPath); err == nil && source == destination {
			return fmt.Errorf("el destino del backup no puede ser la base de datos abierta")
		}
	}
	_ = os.Remove(destPath)
	destDB, err := sql.Open("sqlite3", destPath)
	if err != nil {
		return err
	}
	defer destDB.Close()
	srcConn, err := a.db.Conn(context.Background())
	if err != nil {
		return err
	}
	defer srcConn.Close()
	destConn, err := destDB.Conn(context.Background())
	if err != nil {
		return err
	}
	defer destConn.Close()
	return destConn.Raw(func(destDriver interface{}) error {
		destSQLite, ok := destDriver.(*sqlite3.SQLiteConn)
		if !ok {
			return fmt.Errorf("conexión de destino SQLite inválida")
		}
		return srcConn.Raw(func(srcDriver interface{}) error {
			srcSQLite, ok := srcDriver.(*sqlite3.SQLiteConn)
			if !ok {
				return fmt.Errorf("conexión de origen SQLite inválida")
			}
			backup, err := destSQLite.Backup("main", srcSQLite, "main")
			if err != nil {
				return err
			}
			for {
				done, stepErr := backup.Step(128)
				if stepErr != nil {
					_ = backup.Finish()
					return stepErr
				}
				if done {
					return backup.Finish()
				}
				time.Sleep(time.Millisecond)
			}
		})
	})
}
