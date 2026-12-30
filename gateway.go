package main

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"net/http"
	"slices"
	"sync"
	"time"
)

// maxBody is the largest request taken, in bytes.
const maxBody = 1 << 16

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Parse(pageHTML))

type message struct {
	To   string    `json:"to"`
	Text string    `json:"text"`
	At   time.Time `json:"at"`
}

// gateway keeps the messages in memory, the oldest first.
type gateway struct {
	mu       sync.Mutex
	messages []message
}

func (g *gateway) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /messages", g.take)
	mux.HandleFunc("GET /messages", g.list)
	mux.HandleFunc("DELETE /messages", g.forget)
	mux.HandleFunc("GET /{$}", g.show)
	return mux
}

func (g *gateway) take(w http.ResponseWriter, r *http.Request) {
	var m message
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&m)
	if err != nil || m.To == "" || m.Text == "" {
		http.Error(w, `want {"to": "...", "text": "..."}`, http.StatusBadRequest)
		return
	}
	m.At = time.Now().UTC()
	g.mu.Lock()
	g.messages = append(g.messages, m)
	g.mu.Unlock()
	w.WriteHeader(http.StatusCreated)
}

func (g *gateway) list(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(g.all())
}

func (g *gateway) forget(w http.ResponseWriter, _ *http.Request) {
	g.mu.Lock()
	g.messages = nil
	g.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (g *gateway) show(w http.ResponseWriter, _ *http.Request) {
	newest := g.all()
	slices.Reverse(newest)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = page.Execute(w, newest)
}

// all returns a copy, never nil: an empty list is [] in JSON.
func (g *gateway) all() []message {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]message{}, g.messages...)
}
