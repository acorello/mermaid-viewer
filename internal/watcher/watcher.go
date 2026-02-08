package watcher

import (
	"log"
	"os"
	"time"

	"github.com/acorello/mermaid-viewer/internal/sse"
	"github.com/fsnotify/fsnotify"
)

type Watcher struct {
	filePath string
	watcher  *fsnotify.Watcher
	broker   *sse.Broker
	debounce *time.Timer
}

func NewWatcher(filePath string, broker *sse.Broker) (*Watcher, error) {
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, err
	}

	fsWatcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w := &Watcher{
		filePath: filePath,
		watcher:  fsWatcher,
		broker:   broker,
	}

	return w, nil
}

func (w *Watcher) Start() error {
	if err := w.watcher.Add(w.filePath); err != nil {
		return err
	}

	go w.watch()
	log.Printf("Watching file: %s", w.filePath)
	return nil
}

func (w *Watcher) watch() {
	for {
		select {
		case event, ok := <-w.watcher.Events:
			if !ok {
				return
			}
			if event.Op&fsnotify.Write == fsnotify.Write {
				log.Printf("File modified: %s", event.Name)
				w.debouncedReadAndBroadcast()
			}
		case err, ok := <-w.watcher.Errors:
			if !ok {
				return
			}
			log.Printf("Watcher error: %v", err)
		}
	}
}

func (w *Watcher) debouncedReadAndBroadcast() {
	if w.debounce != nil {
		w.debounce.Stop()
	}
	w.debounce = time.AfterFunc(100*time.Millisecond, func() {
		content, err := w.readFile()
		if err != nil {
			log.Printf("Error reading file: %v", err)
			w.broker.Broadcast("ERROR: Could not read file")
			return
		}
		w.broker.Broadcast(content)
	})
}

func (w *Watcher) readFile() (string, error) {
	content, err := os.ReadFile(w.filePath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func (w *Watcher) GetInitialContent() (string, error) {
	return w.readFile()
}

func (w *Watcher) Stop() {
	if w.debounce != nil {
		w.debounce.Stop()
	}
	w.watcher.Close()
	log.Println("Watcher stopped")
}
