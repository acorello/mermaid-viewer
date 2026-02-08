package handlers

import (
	"embed"
	"html/template"
	"log"
	"net/http"

	"github.com/acorello/mermaid-viewer/internal/watcher"
)

type HTMLHandler struct {
	template *template.Template
	watcher  *watcher.Watcher
}

type ViewerData struct {
	InitialDiagram string
}

func NewHTMLHandler(templateFS embed.FS, w *watcher.Watcher) (*HTMLHandler, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/viewer.html")
	if err != nil {
		return nil, err
	}

	return &HTMLHandler{
		template: tmpl,
		watcher:  w,
	}, nil
}

func (h *HTMLHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Only handle exact root path
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	initialContent, err := h.watcher.GetInitialContent()
	if err != nil {
		log.Printf("Error getting initial content: %v", err)
		http.Error(w, "Could not read diagram file", http.StatusInternalServerError)
		return
	}

	data := ViewerData{
		InitialDiagram: initialContent,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.template.Execute(w, data); err != nil {
		log.Printf("Error executing template: %v", err)
		http.Error(w, "Template error", http.StatusInternalServerError)
	}
}
