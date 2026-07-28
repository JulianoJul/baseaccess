//go:build !cgo

package main

import (
	"fmt"
	"os"
	"path/filepath"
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
	_, err := a.db.Exec(`VACUUM INTO ?`, destPath)
	return err
}
