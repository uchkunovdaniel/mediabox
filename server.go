package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

//go:embed ui
var uiFiles embed.FS

const guardHeader = "X-Mediabox"

type Server struct {
	dir    string
	host   string
	runner *Runner
	quit   func()
	power  func(string) error

	mu   sync.Mutex
	subs map[chan string]bool
}

func (s *Server) broadcast(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.subs {
		select { // keep only the latest state for a slow reader
		case <-c:
		default:
		}
		c <- id
	}
}

func (s *Server) handler() http.Handler {
	ui, _ := fs.Sub(uiFiles, "ui")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(ui))
	mux.Handle("GET /art/", http.StripPrefix("/art/", http.FileServer(http.Dir(filepath.Join(s.dir, "art")))))
	mux.HandleFunc("GET /api/config", s.config)
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("POST /api/open/{id}", s.open)
	mux.HandleFunc("POST /api/home", func(w http.ResponseWriter, _ *http.Request) {
		s.runner.Close()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/power/{action}", func(w http.ResponseWriter, r *http.Request) {
		action := r.PathValue("action")
		if action == "exit" {
			w.WriteHeader(http.StatusNoContent)
			go s.quit()
			return
		}
		reply(w, s.power(action))
	})
	return s.guard(mux)
}

// guard stops websites open in the browser from controlling the box: the Host
// check defeats DNS rebinding, and the custom header can't be sent cross-site.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != s.host || (r.Method != http.MethodGet && r.Header.Get(guardHeader) != "1") {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) config(w http.ResponseWriter, _ *http.Request) {
	c, err := loadConfig(s.dir)
	if c == nil {
		reply(w, err)
		return
	}
	out := map[string]any{"apps": c.Apps, "kiosk": os.Getenv("MEDIABOX_KIOSK") == "1",
		"closeToReturn": s.runner.windowed && runtime.GOOS != "windows"} // no Home key on a normal Linux desktop
	if err != nil {
		out["warning"] = err.Error()
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	c, err := loadConfig(s.dir)
	if c == nil {
		reply(w, err)
		return
	}
	a, ok := c.find(r.PathValue("id"))
	if !ok {
		http.Error(w, "that app is not in apps.json", http.StatusNotFound)
		return
	}
	reply(w, s.runner.Open(a))
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	c := make(chan string, 1)
	s.mu.Lock()
	c <- s.runner.Running()
	s.subs[c] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.subs, c)
		s.mu.Unlock()
	}()
	w.Header().Set("Content-Type", "text/event-stream")
	for {
		select {
		case id := <-c:
			b, _ := json.Marshal(id)
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
