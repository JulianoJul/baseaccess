package main

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

// exportarFilasExcel llama al endpoint de exportación y devuelve las filas de
// la hoja del módulo (encabezados incluidos). Falla si el status no es 200.
func exportarFilasExcel(t *testing.T, app *App, modulo, query string) [][]string {
	t.Helper()
	h := &TemplateHandler{app: app}
	r := httptest.NewRequest(http.MethodGet, "/api/exportar-excel?modulo="+modulo+"&"+query, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("export status=%d body=%s", w.Code, w.Body.String())
	}
	book, err := excelize.OpenReader(bytes.NewReader(w.Body.Bytes()))
	if err != nil {
		t.Fatalf("abrir exportación: %v", err)
	}
	defer book.Close()
	filas, err := book.GetRows(Modulos[modulo].Nombre)
	if err != nil {
		t.Fatalf("leer filas exportadas: %v", err)
	}
	return filas
}

// El filtro de estatus por nombre sobrevive a nombres del catálogo con
// espacios o variantes de mayúsculas: el TRIM se aplica en ambos lados.
func TestExportFiltroEstatusNormalizado(t *testing.T) {
	app := testApp(t)
	// Deriva los nombres del catálogo como aparecerían tras un import/edición
	// con espacios alrededor.
	for _, q := range []string{
		`UPDATE cat_estatus_detalle SET nombre = ' PENDIENTE ' WHERE id = 1`,
		`UPDATE cat_estatus_detalle SET nombre = 'FIRMADO ' WHERE id = 2`,
		`UPDATE cat_estatus_detalle SET nombre = '  SE RECIBE PARA LA FIRMA' WHERE id = 7`,
		`UPDATE cat_estatus_detalle SET nombre = 'SE ENTREGA CON LA FIRMA  ' WHERE id = 5`,
	} {
		if _, err := app.db.Exec(q); err != nil {
			t.Fatalf("exec %s: %v", q, err)
		}
	}
	estatus := map[string]int64{"1": 1, "2": 2, "7": 7, "5": 5, "3": 3, "4": 4}
	esperados := map[string]int{"1": 1, "2": 2, "7": 1, "5": 1, "3": 1, "4": 1}
	for i := 0; i < 2; i++ {
		solped := fmt.Sprintf("N-%d", i)
		if _, err := app.GuardarFila("expedientes", map[string]interface{}{
			"solped":     solped,
			"id_estatus": 2,
		}); err != nil {
			t.Fatalf("guardar %s: %v", solped, err)
		}
	}
	for _, id := range []string{"1", "7", "5", "3", "4"} {
		if _, err := app.GuardarFila("expedientes", map[string]interface{}{
			"solped":     "E-" + id,
			"id_estatus": estatus[id],
		}); err != nil {
			t.Fatalf("guardar estatus %s: %v", id, err)
		}
	}
	for id, esperado := range esperados {
		filas := exportarFilasExcel(t, app, "expedientes", "id_estatus="+id+"&columnas=id_expediente,estatus_detalle")
		if got := len(filas) - 1; got != esperado {
			t.Errorf("filtro id_estatus=%s: filas=%d, want %d", id, got, esperado)
		}
	}
}

// La columna hoja/id_hoja no se exporta: no aparece en los encabezados ni
// aunque el frontend la incluya en el parámetro columnas.
func TestExportSinColumnaHoja(t *testing.T) {
	app := testApp(t)
	if _, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":     "HOJA-1",
		"id_estatus": 1,
	}); err != nil {
		t.Fatalf("guardar registro: %v", err)
	}
	// Sin parámetro columnas: la lista completa tampoco debe incluir la hoja.
	filas := exportarFilasExcel(t, app, "expedientes", "")
	for _, col := range filas[0] {
		if strings.EqualFold(col, "hoja") || strings.EqualFold(col, "id hoja") {
			t.Fatalf("la columna hoja aparece en la exportación: %#v", filas[0])
		}
	}
	// El frontend envía id_hoja (viene de /api/columnas-modulo); debe
	// descartarse silenciosamente sin romper el resto de las columnas.
	filas = exportarFilasExcel(t, app, "expedientes", "columnas=id_expediente,id_hoja,estatus_detalle")
	if len(filas) != 2 {
		t.Fatalf("filas exportadas = %d, want 2: %#v", len(filas), filas)
	}
	if filas[0][0] != "N°" || filas[0][1] != "Estatus Detalle" {
		t.Fatalf("encabezados inesperados: %#v", filas[0])
	}
}

// Las fechas con hora se exportan solo con la parte YYYY-MM-DD y como cadena
// simple (no serial de Excel).
func TestExportFechasSinHora(t *testing.T) {
	app := testApp(t)
	rows := []map[string]interface{}{
		{"solped": "F-1", "fecha_recibido": "2026-01-01 12:34:56", "fecha_devuelto": "2026-02-02 08:00:00", "monto_adjudicado_bs": 12345.67},
		{"solped": "F-2", "fecha_recibido": "2026-03-01T09:05:30", "fecha_devuelto": "2026-03-02", "monto_adjudicado_usd": 987.5},
	}
	for _, row := range rows {
		if _, err := app.GuardarFila("expedientes", row); err != nil {
			t.Fatalf("guardar %#v: %v", row, err)
		}
	}
	filas := exportarFilasExcel(t, app, "expedientes", "columnas=solped,fecha_recibido,fecha_devuelto,monto_adjudicado_bs")
	if len(filas) != 3 {
		t.Fatalf("filas exportadas = %d, want 3: %#v", len(filas), filas)
	}
	esperadas := map[string][3]string{
		"F-1": {"2026-01-01", "2026-02-02", "12345.67"},
		"F-2": {"2026-03-01", "2026-03-02", "987.5"},
	}
	for _, fila := range filas[1:] {
		esperada, ok := esperadas[fila[0]]
		if !ok {
			t.Fatalf("fila inesperada: %#v", fila)
		}
		if fila[1] != esperada[0] || fila[2] != esperada[1] {
			t.Errorf("fechas de %s = %q, %q; want %q, %q", fila[0], fila[1], fila[2], esperada[0], esperada[1])
		}
		if len(fila) > 3 && fila[3] == "" {
			t.Errorf("monto de %s vacío: los valores numéricos no deben tocarse", fila[0])
		}
	}
}
