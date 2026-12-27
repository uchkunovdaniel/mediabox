package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The screensaver can show the pictures in your Pictures folder. They are only served after you choose that.
type settings struct {
	Photos bool `json:"photos"`
}

func (s *Server) settings() (v settings) {
	if b, err := os.ReadFile(filepath.Join(s.dir, "settings.json")); err == nil {
		_ = json.Unmarshal(b, &v)
	}
	return v
}

func picturesDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	if base, err := os.UserConfigDir(); err == nil { // Linux desktops translate the folder's name
		if f, err := os.Open(filepath.Join(base, "user-dirs.dirs")); err == nil {
			defer f.Close()
			for in := bufio.NewScanner(f); in.Scan(); {
				if v, ok := strings.CutPrefix(strings.TrimSpace(in.Text()), "XDG_PICTURES_DIR="); ok {
					v = strings.Replace(strings.Trim(v, `"`), "$HOME", home, 1)
					if filepath.IsAbs(v) && filepath.Clean(v) != filepath.Clean(home) {
						return v
					}
				}
			}
		}
	}
	return filepath.Join(home, "Pictures")
}

func isPhoto(name string) bool {
	return slices.Contains([]string{".jpg", ".jpeg", ".png", ".webp", ".avif"}, strings.ToLower(filepath.Ext(name)))
}

// photos lists up to 2000 pictures, folders inside included.
func photos(dir string) []string {
	out := []string{}
	if dir == "" {
		return out
	}
	_ = fs.WalkDir(os.DirFS(dir), ".", func(p string, d fs.DirEntry, err error) error {
		switch {
		case err != nil && d != nil && d.IsDir():
			return fs.SkipDir
		case err != nil:
			return nil
		case p != "." && strings.HasPrefix(d.Name(), "."):
			if d.IsDir() {
				return fs.SkipDir
			}
		case d.IsDir() && strings.Count(p, "/") >= 4:
			return fs.SkipDir
		case d.Type().IsRegular() && isPhoto(p):
			if out = append(out, p); len(out) >= 2000 {
				return fs.SkipAll
			}
		}
		return nil
	})
	return out
}

func (s *Server) photoList(w http.ResponseWriter, _ *http.Request) {
	list := photos(s.pictures)
	out := map[string]any{"on": s.settings().Photos, "count": len(list), "folder": filepath.Base(s.pictures)}
	if s.settings().Photos {
		out["photos"] = list
	}
	send(w, out)
}

func (s *Server) photoChoice(w http.ResponseWriter, r *http.Request) {
	v := s.settings()
	switch r.PathValue("choice") {
	case "on":
		if len(photos(s.pictures)) == 0 {
			reply(w, errors.New("there are no pictures in your "+filepath.Base(s.pictures)+" folder yet"))
			return
		}
		v.Photos = true
	case "off":
		v.Photos = false
	default:
		http.NotFound(w, r)
		return
	}
	reply(w, saveJSON(filepath.Join(s.dir, "settings.json"), v))
}

func (s *Server) photo(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !s.settings().Photos || !isPhoto(name) || !filepath.IsLocal(name) {
		http.NotFound(w, r)
		return
	}
	root, err := os.OpenRoot(s.pictures) // refuses links that lead out of the folder
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer root.Close()
	f, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	http.ServeContent(w, r, st.Name(), st.ModTime(), f)
}
