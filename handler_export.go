package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"
)

type exportRequest struct {
	cfg               ModuloConfig
	columns           []string
	where             string
	args              []interface{}
	expedienteFrentes bool
	recobroFechas     bool
}

func quoteExportIdentifier(identifier string) string {
	return `"` + strings.ReplaceAll(identifier, `"`, `""`) + `"`
}

func exportLabel(column string) string {
	words := strings.Fields(strings.ReplaceAll(column, "_", " "))
	for i, word := range words {
		words[i] = strings.ToUpper(word[:1]) + word[1:]
	}
	return strings.Join(words, " ")
}

func prepareExport(r *http.Request, db *sql.DB) (exportRequest, error) {
	_, cfg, ok := moduloDesdeRequest(r)
	if !ok {
		return exportRequest{}, fmt.Errorf("modulo invalido")
	}
	expedienteFrentes := false
	if cfg.Tabla == "expedientes" {
		var err error
		expedienteFrentes, err = tablaExiste(db, "expediente_frentes_adicionales")
		if err != nil {
			return exportRequest{}, err
		}
	}
	columnRows, err := db.Query("SELECT * FROM " + cfg.Vista + " LIMIT 0")
	if err != nil {
		return exportRequest{}, err
	}
	viewColumns, err := columnRows.Columns()
	columnRows.Close()
	if err != nil {
		return exportRequest{}, err
	}
	validColumns := make(map[string]bool, len(viewColumns))
	for _, column := range viewColumns {
		validColumns[column] = true
	}
	// Recobros: los periodos adicionales viajan dentro de fecha_inicio/fecha_final
	// separados por " / " (estilo frentes), consumiendo la columna JSON.
	recobroFechas := cfg.Tabla == "recobros" && validColumns["fechas_adicionales"]

	columns := make([]string, 0, len(viewColumns))
	ordered := make(map[string]bool, len(viewColumns))
	for _, column := range cfg.OrdenExcel {
		if validColumns[column] {
			columns = append(columns, column)
			ordered[column] = true
		}
	}
	extra := make([]string, 0, len(viewColumns))
	for _, column := range viewColumns {
		// id_hoja no se exporta como columna (el mecanismo de hojas se
		// conserva solo como filtro interno de la hoja activa); el JSON de
		// fechas adicionales de recobros tampoco aporta en la exportación.
		if !ordered[column] && column != "fecha_creacion" && column != "fecha_actualizacion" && column != "id_hoja" {
			extra = append(extra, column)
		}
	}
	sort.Strings(extra)
	columns = append(columns, extra...)

	// El JSON de fechas adicionales de recobros no aporta en la exportación.
	filtradas := columns[:0]
	for _, column := range columns {
		if column != "fechas_adicionales" {
			filtradas = append(filtradas, column)
		}
	}
	columns = filtradas

	if raw := r.URL.Query().Get("columnas"); raw != "" {
		selected := make(map[string]bool)
		for _, column := range strings.Split(raw, ",") {
			column = strings.TrimSpace(column)
			if column == "" || !validColumns[column] {
				return exportRequest{}, fmt.Errorf("columna de exportación inválida: %s", column)
			}
			selected[column] = true
		}
		filtered := columns[:0]
		for _, column := range columns {
			if selected[column] {
				filtered = append(filtered, column)
			}
		}
		if len(filtered) == 0 {
			return exportRequest{}, fmt.Errorf("debe seleccionar al menos una columna")
		}
		columns = filtered
	}

	fechaDesde := r.URL.Query().Get("fecha_desde")
	fechaHasta := r.URL.Query().Get("fecha_hasta")
	for _, value := range []string{fechaDesde, fechaHasta} {
		if value != "" {
			parsed, err := time.Parse("2006-01-02", value)
			if err != nil || parsed.Format("2006-01-02") != value {
				return exportRequest{}, fmt.Errorf("fecha de exportación inválida")
			}
		}
	}
	if fechaDesde != "" && fechaHasta != "" && fechaDesde > fechaHasta {
		return exportRequest{}, fmt.Errorf("la fecha desde no puede ser mayor que la fecha hasta")
	}

	catalogNames := make(map[string]map[string]string, len(catalogosValidos))
	for key, table := range catalogosValidos {
		rows, err := db.Query("SELECT id, nombre FROM " + table)
		if err != nil {
			return exportRequest{}, err
		}
		items := make(map[string]string)
		for rows.Next() {
			var id int
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				rows.Close()
				return exportRequest{}, err
			}
			items[strconv.Itoa(id)] = strings.TrimSpace(name)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return exportRequest{}, err
		}
		catalogNames[key] = items
	}

	where := make([]string, 0, 4)
	args := make([]interface{}, 0, 4)
	if raw := r.URL.Query().Get("ids"); raw != "" {
		seen := make(map[string]bool)
		ids := make([]string, 0, 8)
		for _, part := range strings.Split(raw, ",") {
			part = strings.TrimSpace(part)
			if part == "" || seen[part] {
				continue
			}
			if _, err := strconv.ParseInt(part, 10, 64); err != nil {
				return exportRequest{}, fmt.Errorf("id de selección inválido: %s", part)
			}
			seen[part] = true
			ids = append(ids, part)
		}
		if len(ids) == 0 {
			return exportRequest{}, fmt.Errorf("debe seleccionar al menos un registro")
		}
		placeholders := make([]string, len(ids))
		for i := range ids {
			placeholders[i] = "?"
			args = append(args, ids[i])
		}
		where = append(where, quoteExportIdentifier(cfg.IDColumna)+" IN ("+strings.Join(placeholders, ",")+")")
	}
	if fechaDesde != "" || fechaHasta != "" {
		where = append(where, `COALESCE(`+quoteExportIdentifier(cfg.FechaColumna)+`, '') != ''`)
	}
	if fechaDesde != "" {
		where = append(where, quoteExportIdentifier(cfg.FechaColumna)+" >= ?")
		args = append(args, fechaDesde)
	}
	if fechaHasta != "" {
		where = append(where, quoteExportIdentifier(cfg.FechaColumna)+" <= ?")
		args = append(args, fechaHasta)
	}
	for key, values := range r.URL.Query() {
		if !strings.HasPrefix(key, "id_") || len(values) == 0 || values[0] == "" {
			continue
		}
		mapping, ok := UnifiedCatalogFilters[key]
		if !ok || !validColumns[mapping.RowKey] {
			return exportRequest{}, fmt.Errorf("filtro de exportación inválido: %s", key)
		}
		value := values[0]
		if _, err := strconv.ParseInt(value, 10, 64); err != nil {
			return exportRequest{}, fmt.Errorf("valor de filtro inválido: %s", key)
		}
		// Si la vista expone la columna cruda (p. ej. id_estatus), filtrar por
		// id directamente es más robusto que comparar el nombre resuelto del
		// catálogo contra el nombre mostrado por la vista.
		if validColumns[key] {
			where = append(where, quoteExportIdentifier(key)+" = ?")
			args = append(args, value)
			continue
		}
		expected, ok := catalogNames[mapping.Key][value]
		if !ok {
			return exportRequest{}, fmt.Errorf("valor de filtro desconocido: %s", key)
		}
		column := quoteExportIdentifier(mapping.RowKey)
		if key == "id_documento" {
			where = append(where, `instr(' / ' || lower(TRIM(COALESCE(`+column+`, ''))) || ' / ', ' / ' || lower(TRIM(?)) || ' / ') > 0`)
		} else {
			where = append(where, `lower(TRIM(COALESCE(`+column+`, ''))) = lower(TRIM(?))`)
		}
		args = append(args, expected)
	}
	// Mecanismo de hojas: exportar únicamente la hoja activa.
	if validColumns["id_hoja"] {
		var existe int
		if err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'bd_hojas'`).Scan(&existe); err != nil {
			return exportRequest{}, err
		}
		if existe > 0 {
			var activa int64
			if err := db.QueryRow(`SELECT id FROM bd_hojas WHERE activo = 1 LIMIT 1`).Scan(&activa); err != nil && err != sql.ErrNoRows {
				return exportRequest{}, err
			}
			if activa > 0 {
				where = append(where, `"id_hoja" = ?`)
				args = append(args, activa)
			}
		}
	}

	whereSQL := ""
	if len(where) > 0 {
		whereSQL = " WHERE " + strings.Join(where, " AND ")
	}
	return exportRequest{cfg: cfg, columns: columns, where: whereSQL, args: args, expedienteFrentes: expedienteFrentes, recobroFechas: recobroFechas}, nil
}

func exportAmountText(expression string) string {
	return `CASE WHEN ` + expression + ` IS NULL THEN '' ELSE ` +
		`rtrim(rtrim(printf('%.15f', CAST(` + expression + ` AS REAL)), '0'), '.') END`
}

func expedienteExportExpression(column string) string {
	const childTable = "expediente_frentes_adicionales"
	frontCount := `(SELECT COUNT(*) FROM ` + childTable + ` f_count WHERE f_count.id_expediente = export_row."id_expediente")`
	fronts := func(value string) string {
		return `(SELECT GROUP_CONCAT(frente, ' / ') FROM (
			SELECT 'Frente ' || char(64 + f.orden) || ': ' || ` + value + ` AS frente
			FROM ` + childTable + ` f
			LEFT JOIN cat_empresas emp ON f.id_empresa = emp.id
			WHERE f.id_expediente = export_row."id_expediente"
			ORDER BY f.orden
		))`
	}
	var base, extras string
	switch column {
	case "empresa_adjudicada":
		base = `export_row."empresa_adjudicada"`
		extras = fronts(`COALESCE(emp.nombre, '')`)
	case "monto_adjudicado_bs":
		base = `export_row."monto_adjudicado_bs"`
		extras = fronts(exportAmountText(`f.monto_adjudicado_bs`))
	case "monto_adjudicado_usd":
		base = `export_row."monto_adjudicado_usd"`
		extras = fronts(exportAmountText(`f.monto_adjudicado_usd`))
	default:
		return ""
	}
	return `CASE WHEN ` + frontCount + ` > 0 THEN 'Frente A: ' || ` +
		func() string {
			if strings.HasPrefix(column, "monto_") {
				return exportAmountText(base)
			}
			return `COALESCE(` + base + `, '')`
		}() + ` || ' / ' || ` + extras + ` ELSE ` + base + ` END AS ` + quoteExportIdentifier(column)
}

// recobroFechasExpression devuelve la columna base (fecha_inicio/fecha_final)
// concatenada con los periodos adicionales guardados en fechas_adicionales
// (JSON), separados por " / " — mismo estilo que los frentes de expedientes.
// Inicio y final se iteran sobre los mismos índices del array, por lo que las
// posiciones quedan alineadas y los huecos (campo faltante, null, vacío o
// elemento legado no-objeto) se conservan como segmentos vacíos. Solo se
// expande si el JSON es un array válido; datos corruptos se omiten sin romper
// la exportación.
func recobroFechasExpression(column string) string {
	campo := "fecha_inicio"
	if column == "fecha_final" {
		campo = "fecha_final"
	} else if column != "fecha_inicio" {
		return ""
	}
	jsonSource := `CASE WHEN json_valid(export_row."fechas_adicionales")
		AND json_type(export_row."fechas_adicionales") = 'array'
		THEN export_row."fechas_adicionales" ELSE '[]' END`
	// Un segmento por posición del array: el valor del campo si el elemento es
	// un objeto con valor no vacío; cadena vacía (hueco) en cualquier otro caso.
	// Para elementos escalares, json_each.value es el valor decodificado (sin
	// comillas), así que json_valid previo evita "malformed JSON" en datos
	// legados. GROUP_CONCAT omite solo NULL, así que el segmento nunca es NULL.
	segmento := `CASE WHEN json_valid(json_each.value)
		AND json_type(json_each.value) = 'object'
		THEN COALESCE(json_extract(json_each.value, '$.` + campo + `'), '')
		ELSE '' END`
	grupo := `(SELECT GROUP_CONCAT(` + segmento + `, ' / ')
		FROM json_each(` + jsonSource + `))`
	cuenta := `(SELECT COUNT(*) FROM json_each(` + jsonSource + `))`
	base := `COALESCE(export_row."` + column + `", '')`
	// Con N elementos adicionales hay N+1 segmentos: la posición base siempre
	// está presente (aunque esté vacía) seguida de un segmento por elemento.
	return `CASE WHEN ` + cuenta + ` > 0 THEN ` + base + ` || ' / ' || ` + grupo +
		` ELSE ` + base + ` END AS ` + quoteExportIdentifier(column)
}

// exportDateTimeRE reconoce marcas de tiempo completas ("2026-01-01 12:34:56",
// "2026-01-01T12:34:56Z" o con offset) para exportarlas solo con la parte de
// fecha. Se aplica a columnas de texto; las columnas DATE/DATETIME llegan como
// time.Time (driver SQLite) y se recortan antes.
var exportDateTimeRE = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})[T ]\d{2}:\d{2}(:\d{2})?(Z|[+-]\d{2}:\d{2})?$`)

func scanExportRow(rows *sql.Rows, columnCount int) ([]interface{}, error) {
	values := make([]interface{}, columnCount)
	destinations := make([]interface{}, columnCount)
	for i := range values {
		destinations[i] = &values[i]
	}
	if err := rows.Scan(destinations...); err != nil {
		return nil, err
	}
	for i, value := range values {
		switch v := value.(type) {
		case time.Time:
			// El driver devuelve time.Time para columnas declaradas DATE/
			// DATETIME (p. ej. CURRENT_TIMESTAMP de triggers). Se escribe la
			// cadena simple YYYY-MM-DD para que Excel no la interprete como
			// fecha con hora.
			values[i] = v.Format("2006-01-02")
		case []byte:
			text := string(v)
			if match := exportDateTimeRE.FindStringSubmatch(text); match != nil {
				text = match[1]
			}
			values[i] = text
		}
	}
	return values, nil
}

func (h *TemplateHandler) handleExportarExcel(w http.ResponseWriter, r *http.Request) {
	h.app.mu.RLock()
	db := h.app.db
	if db == nil {
		h.app.mu.RUnlock()
		writeJSONError(w, "no hay base de datos abierta", http.StatusBadRequest)
		return
	}
	req, err := prepareExport(r, db)
	if err != nil {
		h.app.mu.RUnlock()
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	selected := make([]string, len(req.columns))
	for i, column := range req.columns {
		if req.expedienteFrentes {
			if expression := expedienteExportExpression(column); expression != "" {
				selected[i] = expression
				continue
			}
		}
		if req.recobroFechas {
			if expression := recobroFechasExpression(column); expression != "" {
				selected[i] = expression
				continue
			}
		}
		selected[i] = quoteExportIdentifier(column)
	}
	query := `SELECT ` + strings.Join(selected, ",") + ` FROM ` + req.cfg.Vista + ` AS export_row` + req.where +
		` ORDER BY ` + quoteExportIdentifier(req.cfg.IDColumna) + ` DESC`

	rows, err := db.QueryContext(r.Context(), query, req.args...)
	// Rows retains its database connection; sql.DB.Close waits for it to close.
	h.app.mu.RUnlock()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	f := excelize.NewFile()
	defer f.Close()
	sheetName := req.cfg.Nombre
	if len([]rune(sheetName)) > 31 {
		sheetName = string([]rune(sheetName)[:31])
	}
	if err := f.SetSheetName(f.GetSheetName(0), sheetName); err != nil {
		rows.Close()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	stream, err := f.NewStreamWriter(sheetName)
	if err != nil {
		rows.Close()
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	styleID, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#0F766E"}},
	})
	if err == nil {
		header := make([]interface{}, len(req.columns))
		for i, column := range req.columns {
			label := exportLabel(column)
			if column == req.cfg.IDColumna {
				label = "N°"
			}
			header[i] = excelize.Cell{StyleID: styleID, Value: label}
			width := float64(utf8.RuneCountInString(label) + 4)
			if width < 16 {
				width = 16
			}
			_ = stream.SetColWidth(i+1, i+1, width)
		}
		_ = stream.SetPanes(&excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
		err = stream.SetRow("A1", header)
	}
	rowNumber := 2
	for err == nil && rows.Next() {
		var values []interface{}
		values, err = scanExportRow(rows, len(req.columns))
		if err != nil {
			break
		}
		cell, _ := excelize.CoordinatesToCellName(1, rowNumber)
		err = stream.SetRow(cell, values)
		rowNumber++
	}
	if err == nil {
		err = rows.Err()
	}
	closeErr := rows.Close()
	if err == nil {
		err = closeErr
	}
	if err == nil && rowNumber == 2 {
		http.Error(w, "No hay datos para exportar con los filtros aplicados", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	endCell, _ := excelize.CoordinatesToCellName(len(req.columns), rowNumber-1)
	// Set worksheet metadata before Flush serializes the streamed sheet.
	if err = f.AutoFilter(sheetName, "A1:"+endCell, []excelize.AutoFilterOptions{}); err == nil {
		err = stream.Flush()
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	filename := req.cfg.Nombre + "_" + time.Now().Format("2006-01-02") + ".xlsx"
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	if err := f.Write(w); err != nil {
		log.Printf("exportar-excel: error escribiendo: %v", err)
	}
}
