package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Changes made on screen with Arrange Apps. They live in layout.json, so
// apps.json stays exactly as its owner wrote it.
type Layout struct {
	Order  []string          `json:"order,omitempty"` // app ids; apps not named here follow in their usual order
	Hidden []string          `json:"hidden,omitempty"`
	Names  map[string]string `json:"names,omitempty"`
	Added  []App             `json:"added,omitempty"` // websites added on screen
}

const addedPrefix = "site-"

// An added website keeps its colour wherever it moves.
var addedColors = []string{"#1f5c4a", "#8a3b2a", "#2b4a86", "#7a5a12", "#6a2f5e", "#2c6470"}

func layoutPath(dir string) string { return filepath.Join(dir, "layout.json") }

func readLayout(dir string) (*Layout, error) {
	l := &Layout{}
	b, err := os.ReadFile(layoutPath(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return l, nil
	}
	if err == nil {
		err = json.Unmarshal(b, l)
	}
	if err != nil {
		return &Layout{}, fmt.Errorf("layout.json can't be read (%w)", err)
	}
	return l, nil
}

func saveJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".new"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// add puts in the websites added on screen. It runs before installed web apps join, so they aren't shown twice.
func (l *Layout) add(c *Config) {
	for _, a := range l.Added {
		if _, taken := c.find(a.ID); !taken && a.Name != "" && webAddress(a.URL) == nil {
			c.Apps = append(c.Apps, App{ID: a.ID, Name: a.Name, URL: a.URL, Background: a.Background})
		}
	}
}

// arrange renames, orders and hides.
func (l *Layout) arrange(c *Config) {
	for i := range c.Apps {
		if n := l.Names[c.Apps[i].ID]; n != "" && n != c.Apps[i].Name {
			c.Apps[i].Name, c.Apps[i].Label = n, n // the label replaces the logo, which would show the old name
		}
		c.Apps[i].Hidden = slices.Contains(l.Hidden, c.Apps[i].ID)
	}
	place := map[string]int{}
	for i, id := range l.Order {
		place[id] = i
	}
	at := func(a App) int {
		if i, ok := place[a.ID]; ok {
			return i
		}
		return len(l.Order)
	}
	slices.SortStableFunc(c.Apps, func(a, b App) int { return cmp.Compare(at(a), at(b)) })
	c.all = slices.Clone(c.Apps)
	if shown := slices.DeleteFunc(slices.Clone(c.Apps), func(a App) bool { return a.Hidden }); len(shown) > 0 {
		c.Apps = shown
	}
}

// webAddress says what is wrong with an address, or nil.
func webAddress(s string) error {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || len(s) > 2000 ||
		strings.ContainsFunc(s, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) {
		return errors.New("that isn't a web address")
	}
	return nil
}

// typedAddress completes an address the way a browser would: "plex.tv" becomes "https://plex.tv".
func typedAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	if err := webAddress(s); err != nil {
		return "", err
	}
	u, _ := url.Parse(s)
	if h := u.Hostname(); !strings.ContainsAny(h, ".:") && h != "localhost" {
		return "", errors.New("that isn't a complete web address. Try one like plex.tv")
	}
	return s, nil
}

// siteName guesses a name from an address: "https://app.plex.tv" is "Plex".
func siteName(address string) string {
	u, err := url.Parse(address)
	if err != nil {
		return ""
	}
	h := u.Hostname()
	if strings.Trim(h, "0123456789.") == "" || strings.Contains(h, ":") {
		return h // a number, such as a server at home
	}
	parts := strings.Split(h, ".")
	if len(parts) > 1 {
		parts = parts[:len(parts)-1]
	}
	if n := len(parts); n > 1 && len(parts[n-1]) <= 3 && slices.Contains([]string{"co", "com", "org", "net", "gov", "ac"}, parts[n-1]) { // bbc.co.uk
		parts = parts[:n-1]
	}
	r := []rune(parts[len(parts)-1])
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}

func tidyName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("type a name first")
	}
	if utf8.RuneCountInString(s) > 40 || !utf8.ValidString(s) || strings.ContainsFunc(s, unicode.IsControl) {
		return "", errors.New("that name is too long")
	}
	return s, nil
}

type arrangement struct {
	Do   string   `json:"do"`
	ID   string   `json:"id"`
	IDs  []string `json:"ids"`
	Name string   `json:"name"`
	URL  string   `json:"url"`
}

// change makes one change to the layout and saves it. It returns the id of a new app.
func (s *Server) change(m arrangement) (string, error) {
	s.layout.Lock()
	defer s.layout.Unlock()
	c, _ := loadConfig(s.dir)
	if c == nil {
		return "", errors.New("the app list can't be read")
	}
	l, err := readLayout(s.dir)
	if err != nil {
		return "", err
	}
	i := slices.IndexFunc(c.all, func(a App) bool { return a.ID == m.ID })
	if i < 0 && m.Do != "order" && m.Do != "add" {
		return "", errNoApp
	}
	without := func(ids []string) []string {
		return slices.DeleteFunc(ids, func(id string) bool { return id == m.ID })
	}
	switch m.Do {
	case "order":
		if len(m.IDs) == 0 || len(m.IDs) > 500 {
			return "", errors.New("nothing to put in order")
		}
		l.Order = m.IDs
	case "show":
		l.Hidden = without(l.Hidden)
	case "hide":
		if !slices.ContainsFunc(c.all, func(a App) bool { return !a.Hidden && a.ID != m.ID }) {
			return "", errors.New("one app has to stay on the home screen")
		}
		l.Hidden = append(without(l.Hidden), m.ID)
	case "rename":
		name, err := tidyName(m.Name)
		if err != nil {
			return "", err
		}
		if l.Names == nil {
			l.Names = map[string]string{}
		}
		l.Names[m.ID] = name
	case "add":
		address, err := typedAddress(m.URL)
		if err != nil {
			return "", err
		}
		name, err := tidyName(m.Name)
		if err != nil {
			return "", err
		}
		m.ID = addedPrefix + strings.ToLower(randomKey()[:8])
		l.Added = append(l.Added, App{ID: m.ID, Name: name, URL: address, Background: addedColors[len(l.Added)%len(addedColors)]})
		if len(l.Order) > 0 {
			l.Order = append(l.Order, m.ID)
		}
	case "remove":
		if !strings.HasPrefix(m.ID, addedPrefix) {
			return "", errors.New("only websites you added here can be removed. Hide this app instead")
		}
		if !slices.ContainsFunc(c.all, func(a App) bool { return !a.Hidden && a.ID != m.ID }) {
			return "", errors.New("one app has to stay on the home screen")
		}
		l.Added = slices.DeleteFunc(l.Added, func(a App) bool { return a.ID == m.ID })
		l.Hidden, l.Order = without(l.Hidden), without(l.Order)
		delete(l.Names, m.ID)
	default:
		return "", fmt.Errorf("unknown change %q", m.Do)
	}
	return m.ID, saveJSON(layoutPath(s.dir), l)
}

// linkApp is what opens for a page sent from a phone. A page of a listed service opens as that
// service, so the home screen and the phone show the right one.
func (c *Config) linkApp(address string) App {
	site := func(s string) string {
		u, err := url.Parse(s)
		if err != nil {
			return ""
		}
		return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	}
	host := site(address)
	for _, a := range c.all {
		if h := site(a.URL); h != "" && !a.Tabs && (h == host || strings.HasSuffix(host, "."+h)) {
			return App{ID: a.ID, Name: a.Name, URL: address}
		}
	}
	return App{ID: "link", Name: host, URL: address}
}
