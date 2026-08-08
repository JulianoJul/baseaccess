package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
)

//go:embed docs/manual/*.md docs/manual/img/*.png docs/manual/img/light/*.png
var manualFS embed.FS

type manualRenderer struct {
	markdown goldmark.Markdown
	files    map[string]string
	images   map[string]string
}

type manualPageData struct {
	Title    string
	Content  template.HTML
	Previous *manualNavigation
	Next     *manualNavigation
}

type manualNavigation struct {
	Title string
	Href  string
}

func manualHref(page string) string {
	if page == "index.md" {
		return "/manual/"
	}
	return "/manual/" + page
}

var manualChapterOrder = []string{
	"index.md", "conceptos-basicos.md", "inicio.md", "operaciones-comunes.md",
	"expedientes.md", "requisiciones.md", "memorandums.md", "recobros.md",
	"valuaciones.md",
	"aprobacion-jd.md", "certificacion-bdu.md", "vacaciones.md",
	"reposos-medicos.md", "deshacer-rehacer.md", "ruta-procesos.md", "catalogos.md",
	"exportacion.md", "copias-seguridad.md", "problemas-frecuentes.md",
}

var manualChapterTitles = map[string]string{
	"index.md":                "Manual de usuario de BaseAccess",
	"conceptos-basicos.md":    "Conceptos básicos",
	"inicio.md":               "Inicio",
	"operaciones-comunes.md":  "Operaciones comunes",
	"deshacer-rehacer.md":     "Deshacer y rehacer",
	"expedientes.md":          "Control Docs. Presidencia",
	"requisiciones.md":        "Requisición de Materiales",
	"memorandums.md":          "Memorándums",
	"recobros.md":             "Recobros",
	"valuaciones.md":          "Valuaciones",
	"aprobacion-jd.md":        "Aprobación JD",
	"certificacion-bdu.md":    "Certificación BDU",
	"vacaciones.md":           "Vacaciones",
	"reposos-medicos.md":      "Reposos Médicos",
	"ruta-procesos.md":        "Ruta de Procesos",
	"catalogos.md":            "Catálogos",
	"exportacion.md":          "Exportación a Excel",
	"copias-seguridad.md":     "Copias de seguridad",
	"problemas-frecuentes.md": "Problemas frecuentes",
}

func newManualRenderer() (*manualRenderer, error) {
	paths, err := fs.Glob(manualFS, "docs/manual/*.md")
	if err != nil {
		return nil, fmt.Errorf("listar manual embebido: %w", err)
	}

	files := make(map[string]string, len(paths))
	for _, path := range paths {
		name := strings.TrimPrefix(path, "docs/manual/")
		files[name] = path
	}
	if _, ok := files["index.md"]; !ok {
		return nil, fmt.Errorf("el manual embebido no contiene index.md")
	}
	if err := validateManualChapterOrder(files); err != nil {
		return nil, err
	}
	imagePaths, err := fs.Glob(manualFS, "docs/manual/img/*.png")
	if err != nil {
		return nil, fmt.Errorf("listar imágenes del manual embebido: %w", err)
	}
	images := make(map[string]string, len(imagePaths))
	for _, path := range imagePaths {
		name := strings.TrimPrefix(path, "docs/manual/")
		images[name] = path
	}
	// Variante clara de las capturas (tema claro del usuario). La canónica
	// en img/ es oscura; handleManualImage cae a ella si falta una variante.
	lightPaths, err := fs.Glob(manualFS, "docs/manual/img/light/*.png")
	if err != nil {
		return nil, fmt.Errorf("listar imágenes claras del manual embebido: %w", err)
	}
	for _, path := range lightPaths {
		name := strings.TrimPrefix(path, "docs/manual/")
		images[name] = path
	}

	return &manualRenderer{
		markdown: goldmark.New(
			goldmark.WithExtensions(extension.GFM),
			goldmark.WithParserOptions(parser.WithAutoHeadingID()),
			goldmark.WithRendererOptions(html.WithUnsafe()),
		),
		files:  files,
		images: images,
	}, nil
}

// validateManualChapterOrder prevents a newly embedded page from silently
// receiving navigation for the wrong chapter.
func validateManualChapterOrder(files map[string]string) error {
	seen := make(map[string]bool, len(manualChapterOrder))
	for _, page := range manualChapterOrder {
		if seen[page] {
			return fmt.Errorf("orden del manual contiene una página duplicada: %s", page)
		}
		seen[page] = true
		if _, ok := files[page]; !ok {
			return fmt.Errorf("orden del manual referencia una página ausente: %s", page)
		}
	}
	if len(seen) != len(files) {
		for page := range files {
			if !seen[page] {
				return fmt.Errorf("página del manual fuera del orden canónico: %s", page)
			}
		}
	}
	return nil
}

func (h *TemplateHandler) handleManual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "método no permitido", http.StatusMethodNotAllowed)
		return
	}
	if h.manual == nil {
		http.NotFound(w, r)
		return
	}

	name := strings.TrimPrefix(r.URL.Path, "/manual/")
	if name == "" {
		name = "index.md"
	}
	if strings.HasPrefix(name, "img/") {
		h.handleManualImage(w, r, name)
		return
	}
	sourcePath, ok := h.manual.files[name]
	if !ok {
		http.NotFound(w, r)
		return
	}

	source, err := manualFS.ReadFile(sourcePath)
	if err != nil {
		http.Error(w, "no se pudo leer el manual", http.StatusInternalServerError)
		return
	}
	var rendered bytes.Buffer
	if err := h.manual.markdown.Convert(source, &rendered); err != nil {
		http.Error(w, "no se pudo renderizar el manual", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	chapter := 0
	for i, page := range manualChapterOrder {
		if page == name {
			chapter = i
			break
		}
	}
	var previous, next *manualNavigation
	if chapter > 0 {
		previousPage := manualChapterOrder[chapter-1]
		previous = &manualNavigation{Title: manualChapterTitles[previousPage], Href: manualHref(previousPage)}
	}
	if chapter < len(manualChapterOrder)-1 {
		nextPage := manualChapterOrder[chapter+1]
		next = &manualNavigation{Title: manualChapterTitles[nextPage], Href: manualHref(nextPage)}
	}
	h.renderTemplate(w, "manual.html", manualPageData{
		Title:    "Manual de usuario",
		Content:  template.HTML(rendered.String()),
		Previous: previous,
		Next:     next,
	})
}

func (h *TemplateHandler) handleManualImage(w http.ResponseWriter, r *http.Request, name string) {
	sourcePath, ok := h.manual.images[name]
	if !ok && strings.HasPrefix(name, "img/light/") {
		// Variante clara ausente: se sirve la captura oscura canónica para
		// que el manual nunca muestre una imagen rota.
		sourcePath, ok = h.manual.images["img/"+strings.TrimPrefix(name, "img/light/")]
	}
	if !ok {
		http.NotFound(w, r)
		return
	}
	content, err := manualFS.ReadFile(sourcePath)
	if err != nil {
		http.Error(w, "no se pudo leer la imagen del manual", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(content)
}
