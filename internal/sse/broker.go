package sse

import (
	"fmt"
	"log"
	"net/http"
	"strings"
)

type Broker struct {
	clients     map[chan string]bool
	newClients  chan chan string
	deadClients chan chan string
	messages    chan string
}

func NewBroker() *Broker {
	return &Broker{
		clients:     make(map[chan string]bool),
		newClients:  make(chan chan string),
		deadClients: make(chan chan string),
		messages:    make(chan string, 10),
	}
}

func (b *Broker) Start() {
	log.Println("SSE broker started")
	for {
		select {
		case client := <-b.newClients:
			b.clients[client] = true
			log.Printf("Client connected. Total: %d", len(b.clients))

		case client := <-b.deadClients:
			delete(b.clients, client)
			close(client)
			log.Printf("Client disconnected. Total: %d", len(b.clients))

		case message := <-b.messages:
			for client := range b.clients {
				select {
				case client <- message:
				default:
					// Client channel full, skip this message
				}
			}
		}
	}
}

func (b *Broker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	clientChan := make(chan string)
	b.newClients <- clientChan

	defer func() {
		b.deadClients <- clientChan
	}()

	notify := r.Context().Done()

	for {
		select {
		case <-notify:
			return
		case message := <-clientChan:
			// Format multi-line messages: each line must be prefixed with "data: "
			lines := strings.Split(message, "\n")
			for _, line := range lines {
				fmt.Fprintf(w, "data: %s\n", line)
			}
			fmt.Fprintf(w, "\n")
			flusher.Flush()
		}
	}
}

func (b *Broker) Broadcast(message string) {
	b.messages <- message
}
