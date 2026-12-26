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
	Style      string   `json:"style,omitempty"`
	Color      string   `json:"color,omitempty"`
	Background string   `json:"background,omitempty"`
	Image      string   `json:"image,omitempty"` // file name inside the "art" folder
	Dark       *Look    `json:"dark,omitempty"`  // replaces color and background in the dark theme
}

type Look struct {
	Color      string `json:"color,omitempty"`
	Background string `json:"background,omitempty"`
}

type Config struct {
	Browser      string   `json:"browser,omitempty"`      // full path, when auto-detection is wrong
	BrowserFlags []string `json:"browserFlags,omitempty"` // extra flags for streaming apps
	Apps         []App    `json:"apps"`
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
		return fallback, fmt.Errorf("apps.json has a mistake (%w). Showing the standard apps", err)
	}
	return c, nil
}
