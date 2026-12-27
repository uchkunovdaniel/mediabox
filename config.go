package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
)

//go:embed apps.json
var defaultConfig []byte

// App is one tile on the home screen.
type App struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	URL        string   `json:"url,omitempty"`
	Command    []string `json:"command,omitempty"` // preferred over URL when the program is installed
	Tabs       bool     `json:"tabs,omitempty"`    // open as a normal browser with tabs and address bar
	Label      string   `json:"label,omitempty"`
	Color      string   `json:"color,omitempty"`
	Background string   `json:"background,omitempty"`
	Image      string   `json:"image,omitempty"` // file name inside the "art" folder
	Dark       *Look    `json:"dark,omitempty"`  // replaces color and background in the dark theme

	// Only for web apps installed from the browser (see installed.go).
	Icon     string `json:"icon,omitempty"`
	iconFile string
	launcher []string

	Hidden bool `json:"hidden,omitempty"` // by Arrange Apps on the home screen (see layout.go)
}

type Look struct {
	Color      string `json:"color,omitempty"`
	Background string `json:"background,omitempty"`
}

type Config struct {
	Browser      string   `json:"browser,omitempty"`      // full path, when auto-detection is wrong
	BrowserFlags []string `json:"browserFlags,omitempty"` // extra flags for streaming apps
	Apps         []App    `json:"apps"`

	InstalledApps *bool `json:"installedApps,omitempty"` // false: don't show web apps installed from the browser

	all []App // with the hidden ones
}

func (c *Config) find(id string) (App, bool) {
	for _, a := range c.Apps {
		if a.ID == id {
			return a, true
		}
	}
	return App{}, false
}

func parseConfig(b []byte) (*Config, error) {
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if len(c.Apps) == 0 {
		return nil, errors.New("no apps listed")
	}
	seen := map[string]bool{}
	for i, a := range c.Apps {
		if a.ID == "" || a.Name == "" {
			return nil, fmt.Errorf("app %d needs an id and a name", i+1)
		}
		if seen[a.ID] {
			return nil, fmt.Errorf("two apps share the id %q", a.ID)
		}
		seen[a.ID] = true
		if a.URL == "" && len(a.Command) == 0 {
			return nil, fmt.Errorf("%s needs a url or a command", a.Name)
		}
		if a.URL != "" {
			u, err := url.Parse(a.URL)
			if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
				return nil, fmt.Errorf("%s: url must start with https://", a.Name)
			}
		}
	}
	return &c, nil
}

// firstLooks holds the tile backgrounds of 0.1.4 and older (normal, dark), which
// were copied into the user's apps.json when it was created.
var firstLooks = map[string][2]string{
	"netflix":     {"linear-gradient(160deg,#1c1c1e,#000)", ""},
	"hbomax":      {"linear-gradient(150deg,#3a3d46,#0b0c10 70%)", ""},
	"skyshowtime": {"linear-gradient(120deg,#5b1fb8,#a0249c 55%,#e8443a)", "linear-gradient(120deg,#26104f,#431341 60%,#5a1d1c)"},
	"youtube":     {"linear-gradient(180deg,#ffffff,#e9e9ee)", "linear-gradient(180deg,#2a2a2d,#161618)"},
	"disney":      {"linear-gradient(140deg,#0a2a66,#04102f 60%,#0b6f86)", "linear-gradient(140deg,#071a3f,#030a1e 60%,#07404d)"},
	"prime":       {"linear-gradient(160deg,#2a8bff,#0a4fd6)", "linear-gradient(160deg,#10284a,#081427)"},
	"appletv":     {"linear-gradient(160deg,#48484c,#111113)", ""},
	"applemusic":  {"linear-gradient(160deg,#fb5c74,#fa233b)", "linear-gradient(160deg,#3d1119,#1d070b)"},
	"spotify":     {"linear-gradient(160deg,#3be477,#17a34a)", "linear-gradient(160deg,#14301f,#0a1810)"},
	"twitch":      {"linear-gradient(160deg,#a970ff,#6a2fe0)", "linear-gradient(160deg,#2a1b4a,#150d28)"},
	"web":         {"linear-gradient(180deg,#f4faff,#b9dcf8)", "linear-gradient(180deg,#1d2c3b,#0e161f)"},
}

// refreshLooks clears those colours, unless the user changed them, so the app's poster shows in its own.
func refreshLooks(c *Config) {
	for i := range c.Apps {
		a := &c.Apps[i]
		dark := ""
		if a.Dark != nil {
			dark = a.Dark.Background
		}
		if first, ok := firstLooks[a.ID]; ok && first == [2]string{a.Background, dark} {
			a.Label, a.Color, a.Background, a.Dark = "", "", "", nil
		}
	}
}

// loadConfig reads apps.json, creating it on first run. If the user's file is
// broken the built-in list is returned with the error, so the TV still works.
func loadConfig(dir string) (*Config, error) {
	path := filepath.Join(dir, "apps.json")
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Join(dir, "art"), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(path, defaultConfig, 0o644); err != nil {
			return nil, err
		}
		b = defaultConfig
	} else if err != nil {
		return nil, err
	}
	c, err := parseConfig(b)
	if err != nil {
		fallback, _ := parseConfig(defaultConfig)
		_ = finish(fallback, dir)
		return fallback, fmt.Errorf("apps.json has a mistake (%w). Showing the standard apps", err)
	}
	refreshLooks(c)
	return c, finish(c, dir)
}

// finish adds what isn't in apps.json, then applies the changes made on screen.
func finish(c *Config, dir string) error {
	l, err := readLayout(dir)
	l.add(c)
	withInstalled(c, dataDir())
	l.arrange(c)
	return err
}
