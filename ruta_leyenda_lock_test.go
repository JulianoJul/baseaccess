package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

type rutaLeyendaEstadoPrueba struct {
	nombre     string
	color      string
	bloqueado  int
	relaciones int
}

func leerRutaLeyendaEstadoPrueba(t *testing.T, app *App, id int) rutaLeyendaEstadoPrueba {
	t.Helper()
	var estado rutaLeyendaEstadoPrueba
	if err := app.db.QueryRow(`SELECT nombre, color, bloqueado FROM ruta_procesos_leyenda WHERE id = ?`, id).Scan(&estado.nombre, &estado.color, &estado.bloqueado); err != nil {
		t.Fatalf("leer leyenda %d: %v", id, err)
	}
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id_leyenda = ?`, id).Scan(&estado.relaciones); err != nil {
		t.Fatalf("contar relaciones de leyenda %d: %v", id, err)
	}
	return estado
}

func leerRutaHistorialEstadoPrueba(t *testing.T, app *App) (int, int) {
	t.Helper()
	var cantidad, cursor int
	if err := app.db.QueryRow(`SELECT COUNT(*) FROM ruta_procesos_historico`).Scan(&cantidad); err != nil {
		t.Fatalf("contar historial de Ruta: %v", err)
	}
	if err := app.db.QueryRow(`SELECT pos FROM ruta_procesos_historico_cursor WHERE id = 1`).Scan(&cursor); err != nil {
		t.Fatalf("leer cursor de Ruta: %v", err)
	}
	return cantidad, cursor
}

func TestRutaProcesosLeyendaBloqueadaRechazaMutacionesSinHistorial(t *testing.T) {
	app := testApp(t)
	hojaID, err := app.CrearRutaProcesosHoja("BLOQUEOS")
	if err != nil {
		t.Fatalf("crear hoja: %v", err)
	}
	juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "1", "2026-08-03", "JUNTA BLOQUEOS")
	if err != nil {
		t.Fatalf("crear junta: %v", err)
	}
	leyendaID, err := app.CrearRutaProcesosLeyenda("ORIGINAL", "#123456", "junta", nil, ptrIntPrueba(int(juntaID)))
	if err != nil {
		t.Fatalf("crear leyenda: %v", err)
	}
	if err := app.ToggleBloquearRutaProcesosLeyenda(int(leyendaID)); err != nil {
		t.Fatalf("bloquear leyenda: %v", err)
	}

	estadoInicial := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID))
	cantidadInicial, cursorInicial := leerRutaHistorialEstadoPrueba(t, app)

	if err := app.ActualizarRutaProcesosLeyenda(int(leyendaID), "MODIFICADA", "#abcdef"); err == nil || !strings.Contains(err.Error(), "bloqueada") || !strings.Contains(err.Error(), "actualizar") {
		t.Fatalf("error al actualizar leyenda bloqueada = %v", err)
	}
	if err := app.EliminarRutaProcesosLeyenda(int(leyendaID)); err == nil || !strings.Contains(err.Error(), "bloqueada") || !strings.Contains(err.Error(), "eliminar") {
		t.Fatalf("error al eliminar leyenda bloqueada = %v", err)
	}
	if estado := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID)); estado != estadoInicial {
		t.Fatalf("estado tras mutaciones rechazadas = %+v, inicial = %+v", estado, estadoInicial)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial || cursor != cursorInicial {
		t.Fatalf("historial tras rechazos = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}

	if err := app.ToggleBloquearRutaProcesosLeyenda(int(leyendaID)); err != nil {
		t.Fatalf("desbloquear leyenda: %v", err)
	}
	if err := app.ActualizarRutaProcesosLeyenda(int(leyendaID), "MODIFICADA", "#abcdef"); err != nil {
		t.Fatalf("actualizar leyenda desbloqueada: %v", err)
	}
	estadoFinal := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID))
	if estadoFinal.nombre != "MODIFICADA" || estadoFinal.color != "#abcdef" || estadoFinal.bloqueado != 0 || estadoFinal.relaciones != estadoInicial.relaciones {
		t.Fatalf("estado tras desbloquear y actualizar = %+v", estadoFinal)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial+2 || cursor <= cursorInicial {
		t.Fatalf("historial tras desbloquear y actualizar = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}
}

func TestEliminarRutaProcesosHojaRechazaLeyendaDeHojaBloqueada(t *testing.T) {
	app := testApp(t)
	hojaID, err := app.CrearRutaProcesosHoja("HOJA CON LEYENDA BLOQUEADA")
	if err != nil {
		t.Fatalf("crear hoja: %v", err)
	}
	juntaID, err := app.CrearRutaProcesosJunta(int(hojaID), 1, "1", "2026-08-03", "JUNTA DE HOJA")
	if err != nil {
		t.Fatalf("crear junta: %v", err)
	}
	procesoID, err := app.AgregarRutaProcesosProceso(int(juntaID), 1, "PROCESO DE HOJA")
	if err != nil {
		t.Fatalf("crear proceso: %v", err)
	}
	leyendaID, err := app.CrearRutaProcesosLeyenda("LEYENDA DE HOJA", "#123456", "hoja", ptrIntPrueba(int(hojaID)), nil)
	if err != nil {
		t.Fatalf("crear leyenda de hoja: %v", err)
	}
	cronogramaID, err := app.GuardarCronogramaDia(int(procesoID), "2026-08-03", int(leyendaID), "CRONOGRAMA DE HOJA")
	if err != nil {
		t.Fatalf("crear cronograma: %v", err)
	}
	if err := app.ToggleBloquearRutaProcesosLeyenda(int(leyendaID)); err != nil {
		t.Fatalf("bloquear leyenda de hoja: %v", err)
	}

	estadoInicial := captureRutaHistoryState(t, app)
	cantidadInicial, cursorInicial := leerRutaHistorialEstadoPrueba(t, app)
	if err := app.EliminarRutaProcesosHoja(int(hojaID)); err == nil || !strings.Contains(err.Error(), "leyenda bloqueada") || !strings.Contains(err.Error(), "eliminar") {
		t.Fatalf("error al eliminar hoja con leyenda bloqueada = %v", err)
	}
	if estado := captureRutaHistoryState(t, app); estado != estadoInicial {
		t.Fatalf("estado tras eliminar hoja rechazada = %s, inicial = %s", estado, estadoInicial)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial || cursor != cursorInicial {
		t.Fatalf("historial tras eliminar hoja rechazada = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}

	if err := app.ToggleBloquearRutaProcesosLeyenda(int(leyendaID)); err != nil {
		t.Fatalf("desbloquear leyenda de hoja: %v", err)
	}
	if err := app.EliminarRutaProcesosHoja(int(hojaID)); err != nil {
		t.Fatalf("eliminar hoja desbloqueada: %v", err)
	}
	for tabla, consulta := range map[string]string{
		"hoja":       `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ?`,
		"junta":      `SELECT COUNT(*) FROM ruta_procesos_junta WHERE id = ?`,
		"proceso":    `SELECT COUNT(*) FROM ruta_procesos_junta_proceso WHERE id = ?`,
		"leyenda":    `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`,
		"cronograma": `SELECT COUNT(*) FROM ruta_procesos_cronograma WHERE id = ?`,
	} {
		id := hojaID
		switch tabla {
		case "junta":
			id = juntaID
		case "proceso":
			id = procesoID
		case "leyenda":
			id = leyendaID
		case "cronograma":
			id = cronogramaID
		}
		var cantidad int
		if err := app.db.QueryRow(consulta, id).Scan(&cantidad); err != nil {
			t.Fatalf("contar %s tras eliminar hoja: %v", tabla, err)
		}
		if cantidad != 0 {
			t.Errorf("%s conservado tras eliminar hoja: %d", tabla, cantidad)
		}
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial+2 || cursor <= cursorInicial {
		t.Fatalf("historial tras desbloquear y eliminar hoja = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}
}

func TestEliminarRutaProcesosHojaRechazaLeyendaBloqueadaConAmbitoObsoleto(t *testing.T) {
	app := testApp(t)
	fixture := seedRutaHistoryFixture(t, app)
	leyendaObsoletaID := insertRutaHistoryRow(t, app, `
		INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, id_hoja, bloqueado)
		VALUES (?, ?, 'junta', ?, 1)`, "LEYENDA CON AMBITO OBSOLETO", "#445566", fixture.hojaID)
	relacionObsoletaID := insertRutaHistoryRow(t, app, `
		INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden)
		VALUES (?, ?, ?)`, fixture.juntaID, leyendaObsoletaID, 3)

	estadoInicial := captureRutaHistoryState(t, app)
	cantidadInicial, cursorInicial := leerRutaHistorialEstadoPrueba(t, app)
	if err := app.EliminarRutaProcesosHoja(int(fixture.hojaID)); err == nil || !strings.Contains(err.Error(), "leyenda bloqueada") || !strings.Contains(err.Error(), "eliminar") {
		t.Fatalf("error al eliminar hoja con leyenda bloqueada de ámbito obsoleto = %v", err)
	}
	if estado := captureRutaHistoryState(t, app); estado != estadoInicial {
		t.Fatalf("estado tras rechazo transaccional = %s, inicial = %s", estado, estadoInicial)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial || cursor != cursorInicial {
		t.Fatalf("historial tras rechazo transaccional = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}

	if err := app.ToggleBloquearRutaProcesosLeyenda(int(leyendaObsoletaID)); err != nil {
		t.Fatalf("desbloquear leyenda de ámbito obsoleto: %v", err)
	}
	if err := app.EliminarRutaProcesosHoja(int(fixture.hojaID)); err != nil {
		t.Fatalf("eliminar hoja tras desbloquear leyenda de ámbito obsoleto: %v", err)
	}
	for tabla, consulta := range map[string]string{
		"hoja":              `SELECT COUNT(*) FROM ruta_procesos_hoja WHERE id = ?`,
		"leyenda obsoleta":  `SELECT COUNT(*) FROM ruta_procesos_leyenda WHERE id = ?`,
		"relación obsoleta": `SELECT COUNT(*) FROM ruta_procesos_junta_leyenda WHERE id = ?`,
	} {
		id := fixture.hojaID
		switch tabla {
		case "leyenda obsoleta":
			id = leyendaObsoletaID
		case "relación obsoleta":
			id = relacionObsoletaID
		}
		var cantidad int
		if err := app.db.QueryRow(consulta, id).Scan(&cantidad); err != nil {
			t.Fatalf("contar %s tras eliminar hoja: %v", tabla, err)
		}
		if cantidad != 0 {
			t.Errorf("%s conservada tras eliminar hoja: %d", tabla, cantidad)
		}
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial+2 || cursor <= cursorInicial {
		t.Fatalf("historial tras desbloquear y eliminar hoja = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}
}

func TestRutaProcesosLeyendaRechazaIDsInexistentesSinHistorial(t *testing.T) {
	app := testApp(t)
	cantidadInicial, cursorInicial := leerRutaHistorialEstadoPrueba(t, app)

	for operacion, ejecutar := range map[string]func() error{
		"actualizar": func() error { return app.ActualizarRutaProcesosLeyenda(99999, "NO EXISTE", "#000000") },
		"eliminar":   func() error { return app.EliminarRutaProcesosLeyenda(99999) },
	} {
		if err := ejecutar(); err == nil || !strings.Contains(err.Error(), "leyenda no encontrada") {
			t.Errorf("%s ID inexistente: error = %v", operacion, err)
		}
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial || cursor != cursorInicial {
		t.Fatalf("historial tras IDs inexistentes = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}
}

func TestRutaProcesosLeyendaBloqueadaUIYEndpointsDirectos(t *testing.T) {
	app := testApp(t)
	resultado, err := app.db.Exec(`INSERT INTO ruta_procesos_hoja(nombre) VALUES ('UI BLOQUEADA')`)
	if err != nil {
		t.Fatalf("crear hoja: %v", err)
	}
	hojaID, err := resultado.LastInsertId()
	if err != nil {
		t.Fatalf("ID de hoja: %v", err)
	}
	resultado, err = app.db.Exec(`INSERT INTO ruta_procesos_junta(id_hoja, numero, consecutiva, fecha, nombre) VALUES (?, 1, 1, '2026-08-03', 'JUNTA UI')`, hojaID)
	if err != nil {
		t.Fatalf("crear junta: %v", err)
	}
	juntaID, err := resultado.LastInsertId()
	if err != nil {
		t.Fatalf("ID de junta: %v", err)
	}
	resultado, err = app.db.Exec(`INSERT INTO ruta_procesos_leyenda(nombre, color, ambito, bloqueado) VALUES ('LEYENDA CERRADA', '#112233', 'junta', 1)`)
	if err != nil {
		t.Fatalf("crear leyenda bloqueada: %v", err)
	}
	leyendaID, err := resultado.LastInsertId()
	if err != nil {
		t.Fatalf("ID de leyenda: %v", err)
	}
	if _, err := app.db.Exec(`INSERT INTO ruta_procesos_junta_leyenda(id_junta, id_leyenda, orden) VALUES (?, ?, 7)`, juntaID, leyendaID); err != nil {
		t.Fatalf("relacionar leyenda: %v", err)
	}

	h, err := NewTemplateHandler(app)
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}
	vista := httptest.NewRecorder()
	h.ServeHTTP(vista, httptest.NewRequest(http.MethodGet, "/api/ruta-procesos?hoja="+strconv.FormatInt(hojaID, 10), nil))
	if vista.Code != http.StatusOK {
		t.Fatalf("vista status = %d, body = %s", vista.Code, vista.Body.String())
	}
	html := vista.Body.String()
	idLeyenda := strconv.FormatInt(leyendaID, 10)
	idJunta := strconv.FormatInt(juntaID, 10)
	for descripcion, patron := range map[string]string{
		"aviso de bloqueo":       `title="Leyenda bloqueada: no se puede editar ni eliminar"`,
		"distintivo de bloqueo":  `>\s*BLOQUEADA\s*</span>`,
		"acción de desbloqueo":   `toggleBloquearLeyenda\s*\(\s*['"]?` + regexp.QuoteMeta(idLeyenda) + `['"]?\s*\)`,
		"título de desbloqueo":   `title="Desbloquear leyenda"`,
		"acción de mover arriba": `moverLeyenda\s*\(\s*['"]?` + regexp.QuoteMeta(idJunta) + `['"]?\s*,\s*['"]?` + regexp.QuoteMeta(idLeyenda) + `['"]?\s*,\s*-1\s*\)`,
		"acción de mover abajo":  `moverLeyenda\s*\(\s*['"]?` + regexp.QuoteMeta(idJunta) + `['"]?\s*,\s*['"]?` + regexp.QuoteMeta(idLeyenda) + `['"]?\s*,\s*1\s*\)`,
	} {
		if !regexp.MustCompile(patron).MatchString(html) {
			t.Errorf("vista de leyenda bloqueada sin %s (patrón %q)", descripcion, patron)
		}
	}
	patronEditar := regexp.MustCompile(`editarLeyenda\s*\(\s*['"]?` + regexp.QuoteMeta(idLeyenda) + `['"]?\s*[,)]`)
	patronEliminar := regexp.MustCompile(`eliminarLeyenda\s*\(\s*['"]?` + regexp.QuoteMeta(idLeyenda) + `['"]?\s*\)`)
	if patronEditar.MatchString(html) || patronEliminar.MatchString(html) {
		t.Fatal("la leyenda bloqueada expone acciones de editar o eliminar")
	}

	estadoInicial := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID))
	cantidadInicial, cursorInicial := leerRutaHistorialEstadoPrueba(t, app)
	request := func(path string, valores url.Values) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(valores.Encode()))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	respuestas := []*httptest.ResponseRecorder{
		request("/api/ruta-procesos-leyenda-actualizar", url.Values{"id": {idLeyenda}, "nombre": {"BYPASS"}, "color": {"#ffffff"}}),
		request("/api/ruta-procesos-leyenda-eliminar", url.Values{"id": {idLeyenda}}),
	}
	for _, respuesta := range respuestas {
		if respuesta.Code < http.StatusBadRequest || !strings.Contains(respuesta.Body.String(), "bloqueada") {
			t.Errorf("bypass status = %d, body = %s", respuesta.Code, respuesta.Body.String())
		}
	}
	if estado := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID)); estado != estadoInicial {
		t.Fatalf("estado tras bypass HTTP = %+v, inicial = %+v", estado, estadoInicial)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial || cursor != cursorInicial {
		t.Fatalf("historial tras bypass HTTP = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}

	desbloqueada := request("/api/ruta-procesos-leyenda-bloquear", url.Values{"id": {idLeyenda}})
	if desbloqueada.Code != http.StatusOK {
		t.Fatalf("desbloquear vía HTTP status = %d, body = %s", desbloqueada.Code, desbloqueada.Body.String())
	}
	actualizada := request("/api/ruta-procesos-leyenda-actualizar", url.Values{"id": {idLeyenda}, "nombre": {"EDITADA TRAS DESBLOQUEAR"}, "color": {"#abcdef"}})
	if actualizada.Code != http.StatusOK {
		t.Fatalf("actualizar tras desbloquear status = %d, body = %s", actualizada.Code, actualizada.Body.String())
	}
	estadoFinal := leerRutaLeyendaEstadoPrueba(t, app, int(leyendaID))
	if estadoFinal.nombre != "EDITADA TRAS DESBLOQUEAR" || estadoFinal.color != "#abcdef" || estadoFinal.bloqueado != 0 || estadoFinal.relaciones != estadoInicial.relaciones {
		t.Fatalf("estado HTTP tras desbloquear y actualizar = %+v", estadoFinal)
	}
	if cantidad, cursor := leerRutaHistorialEstadoPrueba(t, app); cantidad != cantidadInicial+2 || cursor <= cursorInicial {
		t.Fatalf("historial HTTP tras desbloquear y actualizar = (%d, %d), inicial = (%d, %d)", cantidad, cursor, cantidadInicial, cursorInicial)
	}
}

func ptrIntPrueba(valor int) *int {
	return &valor
}
