package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestManualSmokeReadinessToken(t *testing.T) {
	t.Setenv("MANUAL_SMOKE_TOKEN", "smoke-token")
	h := withManualSmokeReadiness(http.NotFoundHandler())
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, manualSmokeReadyPath, nil))
	if w.Code != http.StatusOK || w.Body.String() != "smoke-token" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("readiness response = %d, %q, cache=%q", w.Code, w.Body, w.Header().Get("Cache-Control"))
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, manualSmokeReadyPath+"/wrong", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("wrong path status = %d", w.Code)
	}
}

func TestManualSmokeReadinessDisabledAndWrongPath(t *testing.T) {
	t.Setenv("MANUAL_SMOKE_TOKEN", "")
	h := withManualSmokeReadiness(http.NotFoundHandler())
	for _, target := range []string{manualSmokeReadyPath, manualSmokeReadyPath + "/wrong"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, target, nil))
		if w.Code != http.StatusNotFound {
			t.Errorf("%s status = %d", target, w.Code)
		}
	}
}

func testManualHandler(t *testing.T) *TemplateHandler {
	t.Helper()
	h, err := NewTemplateHandler(NewApp())
	if err != nil {
		t.Fatalf("NewTemplateHandler: %v", err)
	}
	return h
}

func requestManual(t *testing.T, h *TemplateHandler, target string) *httptest.ResponseRecorder {
	t.Helper()
	return requestManualMethod(t, h, http.MethodGet, target)
}

func requestManualMethod(t *testing.T, h *TemplateHandler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, target, nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestManualServesEmbeddedPNG(t *testing.T) {
	h := testManualHandler(t)
	w := requestManual(t, h, "/manual/img/inicio-aplicacion-completa.png")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q", got)
	}
	if got := w.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q", got)
	}
	if got := w.Header().Get("Cache-Control"); got != "public, max-age=86400" {
		t.Errorf("Cache-Control = %q", got)
	}
	want, err := manualFS.ReadFile("docs/manual/img/inicio-aplicacion-completa.png")
	if err != nil {
		t.Fatalf("read embedded PNG: %v", err)
	}
	if !bytes.Equal(w.Body.Bytes(), want) {
		t.Error("served PNG differs from embedded content")
	}
}

func TestManualImageRejectsUnsupportedMethod(t *testing.T) {
	h := testManualHandler(t)
	w := requestManualMethod(t, h, http.MethodPost, "/manual/img/inicio-aplicacion-completa.png")
	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusMethodNotAllowed)
	}
	if got := w.Header().Get("Allow"); got != http.MethodGet {
		t.Errorf("Allow = %q", got)
	}
}

func TestManualIndexRendersMarkdownAsHTML(t *testing.T) {
	w := requestManual(t, testManualHandler(t), "/manual/")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if contentType := w.Header().Get("Content-Type"); !strings.HasPrefix(contentType, "text/html") {
		t.Errorf("Content-Type = %q", contentType)
	}
	body := w.Body.String()
	for _, expected := range []string{
		`<h1 id="manual-de-usuario-de-baseaccess">Manual de usuario de BaseAccess</h1>`,
		`href="/manual/conceptos-basicos.md"`,
		`aria-label="Navegación del manual"`,
		`href="/manual.css"`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("index does not contain %q", expected)
		}
	}
	if strings.Contains(body, "window.print") || strings.Contains(body, "Imprimir") {
		t.Error("manual exposes a print button")
	}
	if strings.Contains(body, "# Manual de usuario") {
		t.Error("raw Markdown heading was returned instead of HTML")
	}
}

func TestManualChapterOrderMatchesEmbeddedPages(t *testing.T) {
	renderer, err := newManualRenderer()
	if err != nil {
		t.Fatalf("newManualRenderer: %v", err)
	}
	if err := validateManualChapterOrder(renderer.files); err != nil {
		t.Fatal(err)
	}
}

func TestManualNavigationBoundaries(t *testing.T) {
	h := testManualHandler(t)
	first := requestManual(t, h, "/manual/index.md").Body.String()
	if strings.Contains(first, `aria-label="Anterior:`) || !strings.Contains(first, `href="/manual/conceptos-basicos.md" aria-label="Siguiente: Conceptos básicos"`) || strings.Count(first, `aria-disabled="true"`) != 1 {
		t.Error("first manual page has incorrect navigation")
	}
	concepts := requestManual(t, h, "/manual/conceptos-basicos.md").Body.String()
	if !strings.Contains(concepts, `href="/manual/" aria-label="Anterior: Manual de usuario de BaseAccess"`) || !strings.Contains(concepts, `href="/manual/inicio.md" aria-label="Siguiente: Inicio"`) {
		t.Error("concepts manual page has incorrect navigation")
	}
	start := requestManual(t, h, "/manual/inicio.md").Body.String()
	if !strings.Contains(start, `href="/manual/conceptos-basicos.md" aria-label="Anterior: Conceptos básicos"`) || !strings.Contains(start, `href="/manual/operaciones-comunes.md" aria-label="Siguiente: Operaciones comunes"`) {
		t.Error("start manual page has incorrect navigation")
	}
	last := requestManual(t, h, "/manual/problemas-frecuentes.md").Body.String()
	if strings.Contains(last, `aria-label="Siguiente:`) || !strings.Contains(last, `href="/manual/copias-seguridad.md" aria-label="Anterior: Copias de seguridad"`) || strings.Count(last, `aria-disabled="true"`) != 1 {
		t.Error("last manual page has incorrect navigation")
	}
}

func TestManualPageRendersRichHTML(t *testing.T) {
	w := requestManual(t, testManualHandler(t), "/manual/conceptos-basicos.md")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	body := w.Body.String()
	for _, expected := range []string{
		`<h1 id="`,
		`>Conceptos básicos</h1>`,
		`<img src="img/inicio-menu-lateral.png"`,
		`>Pendientes</strong>`,
	} {
		if !strings.Contains(body, expected) {
			t.Errorf("page does not contain rendered HTML %q", expected)
		}
	}
}

func TestManualIndexRelativeLinksResolve(t *testing.T) {
	h := testManualHandler(t)
	index := requestManual(t, h, "/manual/")
	links := regexp.MustCompile(`href="([a-z0-9-]+\.md)"`).FindAllStringSubmatch(index.Body.String(), -1)
	if len(links) == 0 {
		t.Fatal("index has no relative Markdown links")
	}
	for _, match := range links {
		w := requestManual(t, h, "/manual/"+match[1])
		if w.Code != http.StatusOK {
			t.Errorf("link %q status = %d", match[1], w.Code)
		}
	}
	target := requestManual(t, h, "/manual/inicio.md")
	if !strings.Contains(target.Body.String(), `<h2 id="la-pantalla-principal">La pantalla principal</h2>`) {
		t.Error("relative link target anchor was not preserved")
	}
}

func TestApplicationExposesManualInInternalFrame(t *testing.T) {
	h := testManualHandler(t)
	w := requestManual(t, h, "/")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	for _, expected := range []string{
		`<span class="sidebar-label">Manual de usuario</span>`,
		`id="manual-modal"`,
		`id="manual-frame"`,
		`src="/manual/"`,
		`window.abrirManual()`,
	} {
		if !strings.Contains(w.Body.String(), expected) {
			t.Errorf("application does not contain %q", expected)
		}
	}
	for _, asset := range []string{"/vendor/tailwind.min.css", "/vendor/styles.css", "/vendor/alpine-app.js", "/vendor/alpine-directives.js", "/vendor/alpine.min.js", "/vendor/htmx.min.js"} {
		assetResponse := requestManual(t, h, asset)
		if assetResponse.Code != http.StatusOK {
			t.Errorf("asset %s status = %d", asset, assetResponse.Code)
		}
	}
}

func TestApplicationModuleHelpAllowlistAndWiring(t *testing.T) {
	js, err := frontendFS.ReadFile("web/static/vendor/alpine-app.js")
	if err != nil {
		t.Fatalf("read embedded Alpine app: %v", err)
	}
	templateSource, err := templateFS.ReadFile("web/templates/index.html")
	if err != nil {
		t.Fatalf("read embedded application template: %v", err)
	}
	jsBody := string(js)
	templateBody := string(templateSource)
	for _, mapping := range []string{
		"expedientes: 'expedientes.md'", "requisiciones: 'requisiciones.md'",
		"memorandums: 'memorandums.md'", "recobros: 'recobros.md'",
		"valuaciones: 'valuaciones.md'", "aprobacion_jd: 'aprobacion-jd.md'",
		"certificacion_bdu: 'certificacion-bdu.md'", "vacaciones: 'vacaciones.md'",
		"reposos_medicos: 'reposos-medicos.md'",
	} {
		if !strings.Contains(jsBody, mapping) {
			t.Errorf("missing module help mapping %q", mapping)
		}
	}
	for _, wiring := range []string{`data-module="{{$key}}"`, `abrirAyudaModulo`, `window.abrirManual()`} {
		if !strings.Contains(templateBody, wiring) && !strings.Contains(jsBody, wiring) {
			t.Errorf("missing contextual manual wiring %q", wiring)
		}
	}
	for _, semantic := range []string{`role="dialog"`, `aria-modal="true"`, `aria-labelledby="manual-modal-title"`, `id="manual-modal-title"`, `data-manual-close`, `cerrarManual`} {
		if !strings.Contains(templateBody, semantic) && !strings.Contains(jsBody, semantic) {
			t.Errorf("missing manual accessibility wiring %q", semantic)
		}
	}
	for _, focusWiring := range []string{"contentDocument", "addEventListener('keydown'", "event.key === 'Escape'", "enfocarManual", "@focusin.window", "@keydown.shift.tab"} {
		if !strings.Contains(templateBody, focusWiring) && !strings.Contains(jsBody, focusWiring) {
			t.Errorf("missing iframe focus containment wiring %q", focusWiring)
		}
	}
	if strings.Count(templateBody, `src="/manual/"`) != 1 {
		t.Error("global manual frame wiring was duplicated")
	}
	if strings.Contains(templateBody, "# Manual de usuario") {
		t.Error("manual content was duplicated in application template")
	}
}

func TestManualRejectsPathsOutsideEmbeddedAllowlist(t *testing.T) {
	h := testManualHandler(t)
	for _, target := range []string{
		"/manual/no-existe.md",
		"/manual/../handler.go",
		"/manual/%2e%2e/handler.go",
		"/manual/inicio.md/extra",
		"/manual/stylesheets/extra.css",
	} {
		t.Run(target, func(t *testing.T) {
			w := requestManual(t, h, target)
			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
			}
		})
	}
}

func TestManualServesLightVariant(t *testing.T) {
	h := testManualHandler(t)
	w := requestManual(t, h, "/manual/img/light/inicio-menu-lateral.png")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if got := w.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("Content-Type = %q", got)
	}
	want, err := manualFS.ReadFile("docs/manual/img/light/inicio-menu-lateral.png")
	if err != nil {
		t.Fatalf("read embedded light PNG: %v", err)
	}
	if !bytes.Equal(w.Body.Bytes(), want) {
		t.Error("served light PNG differs from embedded content")
	}
}

func TestManualLightVariantFallbackOnlyForKnownBase(t *testing.T) {
	h := testManualHandler(t)
	// Nombre desconocido sin base oscura: 404, no un fallback ciego.
	if w := requestManual(t, h, "/manual/img/light/inexistente.png"); w.Code != http.StatusNotFound {
		t.Errorf("unknown light name status = %d, want %d", w.Code, http.StatusNotFound)
	}
	// Traversal dentro de la ruta clara sigue bloqueado.
	for _, target := range []string{
		"/manual/img/light/../../index.md",
		"/manual/img/light/%2e%2e/index.md",
	} {
		if w := requestManual(t, h, target); w.Code != http.StatusNotFound {
			t.Errorf("%s status = %d, want %d", target, w.Code, http.StatusNotFound)
		}
	}
}

func TestManualRejectsInvalidImagePaths(t *testing.T) {
	h := testManualHandler(t)
	for _, target := range []string{
		"/manual/img/no-existe.png",
		"/manual/img/../index.md",
		"/manual/img/%2e%2e/index.md",
		"/manual/img/subdirectorio/ruta-procesos.png",
		"/manual/img/ruta-procesos.png/extra",
	} {
		t.Run(target, func(t *testing.T) {
			w := requestManual(t, h, target)
			if w.Code != http.StatusNotFound {
				t.Errorf("status = %d, want %d", w.Code, http.StatusNotFound)
			}
		})
	}
}
