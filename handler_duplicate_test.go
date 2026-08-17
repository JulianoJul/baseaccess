package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
)

func TestBuscarDuplicadoEndpointCamposClave(t *testing.T) {
	app := testAppExpedienteFrentes(t)
	id, err := app.GuardarFila("expedientes", map[string]interface{}{
		"solped":             "INSTANT-001",
		"nro_proceso":        "PROC-001",
		"nro_contrato_sicac": "SICAC-001",
		"nro_contrato_sap":   "SAP-001",
		"nro_resolucion_jd":  "JD-001",
		"id_estatus":         1,
		"id_empresa":         1,
	})
	if err != nil {
		t.Fatalf("crear expediente: %v", err)
	}

	h := &TemplateHandler{app: app}
	tests := []struct {
		campo    string
		valor    string
		etiqueta string
	}{
		{campo: "solped", valor: "INSTANT-001", etiqueta: "SOLPED"},
		{campo: "nro_proceso", valor: "PROC-001", etiqueta: "N° de Proceso"},
		{campo: "nro_contrato_sicac", valor: "SICAC-001", etiqueta: "N° SICAC"},
		{campo: "nro_contrato_sap", valor: "SAP-001", etiqueta: "N° SAP"},
	}
	for _, tc := range tests {
		t.Run(tc.campo, func(t *testing.T) {
			query := url.Values{
				"modulo": {"expedientes"},
				"campo":  {tc.campo},
				"valor":  {tc.valor},
			}
			r := httptest.NewRequest(http.MethodGet, "/api/buscar-duplicado?"+query.Encode(), nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != http.StatusOK {
				t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
			}
			var response struct {
				Duplicado *struct {
					ID       int64  `json:"id"`
					Etiqueta string `json:"etiqueta"`
					Valor    string `json:"valor"`
				} `json:"duplicado"`
			}
			if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
				t.Fatalf("respuesta JSON inválida: %v", err)
			}
			if response.Duplicado == nil {
				t.Fatalf("no devolvió duplicado: %s", w.Body.String())
			}
			if response.Duplicado.ID != id || response.Duplicado.Etiqueta != tc.etiqueta || response.Duplicado.Valor != tc.valor {
				t.Fatalf("duplicado = %+v, want id=%d etiqueta=%q valor=%q", response.Duplicado, id, tc.etiqueta, tc.valor)
			}
		})
	}

	query := url.Values{
		"modulo": {"expedientes"},
		"campo":  {"solped"},
		"valor":  {"INSTANT-001"},
		"id":     {strconv.FormatInt(id, 10)},
	}
	r := httptest.NewRequest(http.MethodGet, "/api/buscar-duplicado?"+query.Encode(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusOK || string(w.Body.Bytes()) != "{\"success\":true}\n" {
		t.Fatalf("excluir registro actual: status=%d body=%s", w.Code, w.Body.String())
	}
}

func TestBuscarDuplicadoEndpointRechazaResolucionJD(t *testing.T) {
	app := testAppExpedienteFrentes(t)
	h := &TemplateHandler{app: app}
	query := url.Values{
		"modulo": {"expedientes"},
		"campo":  {"nro_resolucion_jd"},
		"valor":  {"JD-001"},
	}
	r := httptest.NewRequest(http.MethodGet, "/api/buscar-duplicado?"+query.Encode(), nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d; body=%s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}
