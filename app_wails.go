//go:build wails

package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) AbrirDialogoBD() (string, error) {
	return wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Seleccionar base de datos",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "SQLite DB", Pattern: "*.db;*.sqlite"},
		},
	})
}

func (a *App) GuardarDialogoBD(nombreDefault string) (string, error) {
	return wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "Guardar copia de base de datos",
		DefaultFilename: nombreDefault,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "SQLite DB", Pattern: "*.db;*.sqlite"},
		},
	})
}

func (a *App) GuardarPNGRuta(dataBase64 string) (string, error) {
	const maxPNGBytes = 50 * 1024 * 1024
	dataBase64 = strings.TrimPrefix(dataBase64, "data:image/png;base64,")
	if len(dataBase64) > 4*(maxPNGBytes+1024)/3 {
		return "", fmt.Errorf("datos PNG demasiado grandes")
	}
	data, err := base64.StdEncoding.DecodeString(dataBase64)
	if err != nil || len(data) > maxPNGBytes {
		return "", fmt.Errorf("datos PNG inválidos")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	descargas := filepath.Join(home, "Descargas")
	if _, err := os.Stat(descargas); err != nil {
		downloads := filepath.Join(home, "Downloads")
		if _, err := os.Stat(downloads); err == nil {
			descargas = downloads
		} else if err := os.MkdirAll(descargas, 0o755); err != nil {
			return "", err
		}
	}
	path := filepath.Join(descargas, "ruta-procesos.png")
	if _, err := os.Stat(path); err == nil {
		for i := 1; ; i++ {
			candidate := filepath.Join(descargas, fmt.Sprintf("ruta-procesos (%d).png", i))
			if _, err := os.Stat(candidate); os.IsNotExist(err) {
				path = candidate
				break
			}
		}
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}
