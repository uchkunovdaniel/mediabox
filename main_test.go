package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func testServer(t *testing.T) (*Server, http.Handler) {
	t.Helper()
	r := &Runner{}
	s := &Server{dir: t.TempDir(), host: "127.0.0.1:1", runner: r, subs: map[*sub]bool{}, quit: func() {}, power: func(string) error { return nil }}
	r.notify = s.broadcast
	s.remote = newRemote(s, s.dir, 0)
	return s, s.handler()
}

func do(h http.Handler, method, host, path string, header bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.Host = host
	if header {
		req.Header.Set(guardHeader, "1")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestGuard(t *testing.T) {
	_, h := testServer(t)
	for _, c := range []struct {
		method, host, path string
		header             bool
		want               int
	}{
		{"GET", "127.0.0.1:1", "/", false, 200},
		{"GET", "evil.example", "/", false, 403},
		{"POST", "127.0.0.1:1", "/api/power/shutdown", false, 403},
		{"POST", "evil.example", "/api/power/shutdown", true, 403},
		{"POST", "127.0.0.1:1", "/api/power/shutdown", true, 204},
		{"POST", "127.0.0.1:1", "/api/open/nope", true, 404},
	} {
		if got := do(h, c.method, c.host, c.path, c.header).Code; got != c.want {
			t.Errorf("%+v: got %d", c, got)
		}
	}
}

func TestConfig(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir()) // not the web apps of whoever runs this
	dir := t.TempDir()
	c, err := loadConfig(dir)
	if err != nil || len(c.Apps) != 11 {
		t.Fatalf("first run: %v %v", c, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "apps.json")); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{`{`, `{"apps":[]}`, `{"apps":[{"id":"a","name":"A","url":"javascript:alert(1)"}]}`,
		`{"apps":[{"id":"a","name":"A","url":"https://a.b"},{"id":"a","name":"B","url":"https://a.b"}]}`} {
		os.WriteFile(filepath.Join(dir, "apps.json"), []byte(bad), 0o644)
		c, err := loadConfig(dir)
		if err == nil || c == nil || len(c.Apps) != 11 {
			t.Errorf("%s: want fallback with a warning, got %v", bad, err)
		}
	}
}

func TestFlags(t *testing.T) {
	a := App{URL: "https://x.tv"}
	if f := appFlags("p", a, []string{"--extra"}, false); !slices.Contains(f, "--app=https://x.tv") || !slices.Contains(f, "--kiosk") || !slices.Contains(f, "--extra") {
		t.Error(f)
	}
	if f := appFlags("p", a, nil, true); slices.Contains(f, "--kiosk") || !slices.Contains(f, "--start-maximized") || !slices.Contains(f, "--app=https://x.tv") {
		t.Error(f)
	}
	a.Tabs = true
	if f := strings.Join(appFlags("p", a, nil, false), " "); strings.Contains(f, "--kiosk") || strings.Contains(f, "--app=") {
		t.Error(f)
	}
}

func TestRunner(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sleep")
	}
	events := make(chan string, 10)
	r := &Runner{notify: func(id string) { events <- id }}
	expect := func(want string) {
		t.Helper()
		select {
		case got := <-events:
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		case <-time.After(3 * time.Second):
			t.Fatalf("no event, want %q", want)
		}
	}
	if err := r.Open(App{ID: "a", Name: "A", Command: []string{"sleep", "60"}}); err != nil {
		t.Fatal(err)
	}
	expect("a")
	if err := r.Open(App{ID: "b", Name: "B", Command: []string{"sleep", "0.2"}}); err != nil {
		t.Fatal(err)
	}
	expect("") // a closed before b opened
	expect("b")
	expect("") // b ended by itself
	if r.Running() != "" {
		t.Fatal("still running")
	}
	r.Close() // harmless when nothing is open
	if err := r.Open(App{ID: "c", Name: "C", Command: []string{"no-such-program"}}); err == nil {
		t.Fatal("missing program should fail")
	}
}

// Every font named in themes.css must be built into the program.
func TestFonts(t *testing.T) {
	css, err := uiFiles.ReadFile("ui/themes.css")
	if err != nil {
		t.Fatal(err)
	}
	refs := regexp.MustCompile(`url\((fonts/[^)]+)\)`).FindAllSubmatch(css, -1)
	if len(refs) != 16 {
		t.Errorf("themes.css names %d font files, want 16", len(refs))
	}
	for _, r := range refs {
		if b, err := uiFiles.ReadFile("ui/" + string(r[1])); err != nil || !bytes.HasPrefix(b, []byte("wOF2")) {
			t.Errorf("%s: missing or not a font (%v)", r[1], err)
		}
	}
}

func TestRefreshLooks(t *testing.T) {
	dir := t.TempDir()
	old := `{"apps":[
		{"id":"netflix","name":"My Netflix","url":"https://a.example","label":"NETFLIX","color":"#e50914","background":"linear-gradient(160deg,#1c1c1e,#000)"},
		{"id":"spotify","name":"Spotify","url":"https://b.example","label":"S","color":"#111","background":"#abcdef"},
		{"id":"twitch","name":"Twitch","url":"https://c.example","background":"linear-gradient(160deg,#a970ff,#6a2fe0)","dark":{"background":"#123456"}},
		{"id":"plex","name":"Plex","url":"https://d.example"}]}`
	path := filepath.Join(dir, "apps.json")
	os.WriteFile(path, []byte(old), 0o644)
	c, err := loadConfig(dir)
	if err != nil {
		t.Fatal(err)
	}
	if a := c.Apps[0]; a.Background != "" || a.Color != "" || a.Label != "" || a.Name != "My Netflix" || a.URL != "https://a.example" {
		t.Errorf("an untouched tile should lose its old colours and keep the rest: %+v", a)
	}
	if a := c.Apps[1]; a.Background != "#abcdef" || a.Label != "S" {
		t.Errorf("changed colours should stay: %+v", a)
	}
	if a := c.Apps[2]; a.Dark == nil || a.Dark.Background != "#123456" {
		t.Errorf("a changed dark colour should stay: %+v", a)
	}
	if b, _ := os.ReadFile(path); string(b) != old {
		t.Error("the user's file should not be rewritten")
	}
}
