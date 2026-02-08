package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/acorello/mermaid-viewer/internal/handlers"
	"github.com/acorello/mermaid-viewer/internal/sse"
	"github.com/acorello/mermaid-viewer/internal/watcher"
)

//go:embed templates/viewer.html
var templateFS embed.FS

//go:embed static/*
var staticFS embed.FS

func main() {
	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		args = []string{"test.mermaid"}
	}

	if len(args) != 1 {
		fmt.Fprintf(os.Stderr, "Usage: %s <diagram.mermaid>\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "\nExample:\n")
		fmt.Fprintf(os.Stderr, "  %s my-diagram.mermaid\n", os.Args[0])
		os.Exit(1)
	}

	filePath, err := filepath.Abs(args[0])
	if err != nil {
		log.Fatalf("Error resolving file path: %v", err)
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		log.Fatalf("File not found: %s", filePath)
	}

	broker := sse.NewBroker()
	go broker.Start()

	fileWatcher, err := watcher.NewWatcher(filePath, broker)
	if err != nil {
		log.Fatalf("Error creating watcher: %v", err)
	}

	if err := fileWatcher.Start(); err != nil {
		log.Fatalf("Error starting watcher: %v", err)
	}
	defer fileWatcher.Stop()

	htmlHandler, err := handlers.NewHTMLHandler(templateFS, fileWatcher)
	if err != nil {
		log.Fatalf("Error creating HTML handler: %v", err)
	}

	// Serve static files from embedded FS
	staticSubFS, err := fs.Sub(staticFS, "static")
	if err != nil {
		log.Fatalf("Error creating static sub-filesystem: %v", err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticSubFS))))
	http.Handle("/events", broker)
	http.Handle("/", htmlHandler)

	log.Printf("Watching: %s", filePath)
	log.Printf("Server running at: http://localhost:8080")
	log.Printf("Press Ctrl+C to stop")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
