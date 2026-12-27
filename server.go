package main

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

//go:embed VERSION
var versionFile string

//go:embed ui
var uiFiles embed.FS

const guardHeader = "X-Mediabox"

type Server struct {
	dir    string
	host   string
	runner *Runner
	quit   func()
	power  func(string) error
	remote *Remote

	pictures string // the folder the screensaver may show
	update   *Updater

	canUpdate bool

	trial  trial
	layout sync.Mutex

	mu   sync.Mutex
	subs map[*sub]bool
}

// sub is one listener: a home screen or a phone.
type sub struct {
	id   chan string    // the open app, "" at home; only the latest matters
	news chan [2]string // a kind and a value, for home screens
}

func (s *Server) subscribe() (*sub, func()) {
	c := &sub{make(chan string, 1), make(chan [2]string, 32)}
	s.mu.Lock()
	c.id <- s.runner.Running()
	s.subs[c] = true
	s.mu.Unlock()
	return c, func() {
		s.mu.Lock()
		delete(s.subs, c)
		s.mu.Unlock()
	}
}

func (s *Server) announce(kind, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.subs {
		select {
		case c.news <- [2]string{kind, value}:
		default: // not reading: a late key press would be worse than none
		}
	}
}

func (s *Server) broadcast(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for c := range s.subs {
		select { // keep only the latest state for a slow reader
		case <-c.id:
		default:
		}
		c.id <- id
	}
}

func (s *Server) handler() http.Handler {
	ui, _ := fs.Sub(uiFiles, "ui")
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(ui))
	mux.Handle("GET /art/", http.StripPrefix("/art/", http.FileServer(http.Dir(filepath.Join(s.dir, "art")))))
	mux.HandleFunc("GET /api/config", s.config)
	mux.HandleFunc("GET /api/icon/{id}", s.icon)
	mux.HandleFunc("GET /api/events", s.events)
	mux.HandleFunc("POST /api/open/{id}", func(w http.ResponseWriter, r *http.Request) { reply(w, s.openApp(r.PathValue("id"))) })
	mux.HandleFunc("POST /api/remote/{action}", s.phones)
	mux.HandleFunc("POST /api/home", func(w http.ResponseWriter, _ *http.Request) {
		s.runner.Close()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/power/{action}", func(w http.ResponseWriter, r *http.Request) {
		action := r.PathValue("action")
		if action == "exit" {
			reply(w, s.exit())
			return
		}
		reply(w, s.power(action))
	})
	mux.HandleFunc("GET /api/apps", func(w http.ResponseWriter, _ *http.Request) {
		c, err := loadConfig(s.dir)
		if c == nil {
			reply(w, err)
			return
		}
		paint(c.all)
		send(w, c.all)
	})
	mux.HandleFunc("POST /api/apps", func(w http.ResponseWriter, r *http.Request) {
		var m arrangement
		if !read(w, r, &m) {
			return
		}
		id, err := s.change(m)
		if err != nil {
			reply(w, err)
			return
		}
		send(w, id)
	})
	mux.HandleFunc("POST /api/site-name", func(w http.ResponseWriter, r *http.Request) {
		var m arrangement
		if !read(w, r, &m) {
			return
		}
		address, err := typedAddress(m.URL)
		if err != nil {
			reply(w, err)
			return
		}
		send(w, siteName(address))
	})
	mux.HandleFunc("GET /api/photos", s.photoList)
	mux.HandleFunc("POST /api/photos/{choice}", s.photoChoice)
	mux.HandleFunc("GET /photos/{name...}", s.photo)
	mux.HandleFunc("GET /api/update", func(w http.ResponseWriter, r *http.Request) {
		n, err := s.update.News(r.URL.Query().Has("now"))
		if err != nil && n.State == "" {
			n.Message = err.Error()
		}
		send(w, n)
	})
	mux.HandleFunc("POST /api/update", func(w http.ResponseWriter, _ *http.Request) {
		s.update.Start()
		w.WriteHeader(http.StatusNoContent)
	})
	if kiosk() {
		s.tvRoutes(mux)
	}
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
		code := http.StatusInternalServerError
		if errors.Is(err, errNoApp) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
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
	paint(c.Apps)
	out := map[string]any{"apps": c.Apps, "kiosk": kiosk(), "canSleep": canSleep(), "version": strings.TrimSpace(versionFile), "can": s.can(),
		"closeToReturn": s.runner.windowed && runtime.GOOS != "windows"} // no Home key on a normal Linux desktop
	if err != nil {
		out["warning"] = err.Error()
	}
	send(w, out)
}

// can lists the menu's extra pages that work here.
func (s *Server) can() map[string]bool {
	tv := kiosk()
	return map[string]bool{"wifi": tv && has("nmcli"), "sound": tv && has("pactl"), "picture": tv && has("xrandr"),
		"terminal": tv && has("xterm"), "update": s.canUpdate}
}

// tvRoutes serves what only makes sense when Media Box is the whole session.
func (s *Server) tvRoutes(mux *http.ServeMux) {
	get := func(path string, f func(*http.Request) (any, error)) {
		mux.HandleFunc("GET /api/"+path, func(w http.ResponseWriter, r *http.Request) {
			v, err := f(r)
			if err != nil {
				reply(w, err)
				return
			}
			send(w, v)
		})
	}
	type choice struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Password string `json:"password"`
		Volume   int    `json:"volume"`
	}
	post := func(path string, f func(choice) error) {
		mux.HandleFunc("POST /api/"+path, func(w http.ResponseWriter, r *http.Request) {
			var m choice
			if read(w, r, &m) {
				reply(w, f(m))
			}
		})
	}
	get("wifi", func(r *http.Request) (any, error) { return wifi(r.URL.Query().Has("scan")) })
	post("wifi/on", func(choice) error { return wifiOn() })
	post("wifi/join", func(m choice) error { return joinWifi(m.Name, m.Password) })
	get("sound", func(*http.Request) (any, error) { return sound() })
	post("sound", func(m choice) error { return s.chooseSound(m.ID) })
	post("volume", func(m choice) error { return setVolume(m.Volume) })
	get("picture", func(*http.Request) (any, error) { return picture() })
	post("picture", func(m choice) error { return s.trial.try(m.ID) })
	post("picture/keep", func(choice) error { return s.trial.keep(s.dir) })
	post("picture/laptop", func(m choice) error { return setLaptop(s.dir, m.ID) })
	post("picture/undo", func(choice) error { return s.trial.undo() })
	post("terminal", func(choice) error { return s.runner.Open(terminalApp()) })
}

func send(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

// read takes a small JSON request. An empty one is fine.
func read(w http.ResponseWriter, r *http.Request, v any) bool {
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(v)
	if err != nil && !errors.Is(err, io.EOF) {
		http.Error(w, "that request can't be read", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Server) icon(w http.ResponseWriter, r *http.Request) {
	if c, _ := loadConfig(s.dir); c != nil {
		for _, a := range c.all {
			if a.ID == r.PathValue("id") && a.iconFile != "" {
				http.ServeFile(w, r, a.iconFile)
				return
			}
		}
	}
	http.NotFound(w, r)
}

var errNoApp = errors.New("that app is not in apps.json")

func (s *Server) openApp(id string) error {
	c, err := loadConfig(s.dir)
	if c == nil {
		return err
	}
	a, ok := c.find(id)
	if !ok {
		return errNoApp
	}
	return s.runner.Open(a)
}

// openLink opens a page sent from a phone.
func (s *Server) openLink(address string) error {
	if err := webAddress(address); err != nil {
		return err
	}
	c, err := loadConfig(s.dir)
	if c == nil {
		return err
	}
	a := c.linkApp(address)
	s.announce("link", a.Name)
	return s.runner.open(a, true)
}

// phones serves the Phone Remote page of the menu.
func (s *Server) phones(w http.ResponseWriter, r *http.Request) {
	switch r.PathValue("action") {
	case "pair":
		link, err := s.remote.StartPairing()
		if err != nil {
			reply(w, err)
			return
		}
		code, err := qrCode(link)
		if err != nil {
			reply(w, err)
			return
		}
		rows := make([]string, len(code))
		for y, row := range code {
			b := make([]byte, len(row))
			for x, dark := range row {
				b[x] = '0'
				if dark {
					b[x] = '1'
				}
			}
			rows[y] = string(b)
		}
		send(w, map[string]any{"code": rows, "phones": s.remote.Phones()})
	case "cancel":
		s.remote.endPairing("")
		w.WriteHeader(http.StatusNoContent)
	case "forget":
		reply(w, s.remote.Forget())
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "no streaming", http.StatusInternalServerError)
		return
	}
	c, done := s.subscribe()
	defer done()
	w.Header().Set("Content-Type", "text/event-stream")
	for {
		select {
		case n := <-c.news:
			b, _ := json.Marshal(n[1])
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", n[0], b)
			flusher.Flush()
		case id := <-c.id:
			b, _ := json.Marshal(id)
			fmt.Fprintf(w, "data: %s\n\n", b)
			flusher.Flush()
		case <-r.Context().Done():
			return
		}
	}
}
