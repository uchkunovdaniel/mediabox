package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const appA, appB = "fklnhlgfamfeknafaldenkmoeccpkmmf", "dnfpoenibinnbbckgbhendmlljoobcfg"

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func drawIcon(t *testing.T, path string, at func(x, y int) color.Color) {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	for y := range 100 {
		for x := range 100 {
			img.Set(x, y, at(x, y))
		}
	}
	write(t, path, "")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}

func TestInstalledApps(t *testing.T) {
	data := t.TempDir()
	menu := func(name, text string) { write(t, filepath.Join(data, "applications", name+".desktop"), text) }
	menu("chrome-"+appA+"-Default", "[Desktop Entry]\nName=Squoosh\nExec=\"/opt/my chrome/chrome\" \"--user-data-dir=/home/a b/apps\" --profile-directory=Default --app-id="+appA+" %U\nIcon=chrome-a\n\n[Desktop Action New]\nName=New\nExec=other\n")
	menu("chrome-"+appB+"-Default", "[Desktop Entry]\nName=netflix\nExec=/usr/bin/chromium --app-id="+appB+"\n")
	menu("editor", "[Desktop Entry]\nName=Editor\nExec=editor %F\n")
	menu("hidden", "[Desktop Entry]\nName=Gone\nNoDisplay=true\nExec=chrome --app-id="+strings.Repeat("a", 32)+"\n")
	icon := filepath.Join(data, "icons/hicolor/128x128/apps/chrome-a.png")
	drawIcon(t, icon, func(x, y int) color.Color { return color.NRGBA{200, 30, 30, 255} })

	c := &Config{Apps: []App{{ID: "netflix", Name: "Netflix"}}}
	withInstalled(c, data)
	if len(c.Apps) != 2 { // the installed Netflix is listed already
		t.Fatalf("%+v", c.Apps)
	}
	a := c.Apps[1]
	if a.ID != "installed-"+appA || a.Name != "Squoosh" || a.iconFile != icon {
		t.Errorf("%+v", a)
	}
	paint(c.Apps)
	if c.Apps[1].Background != "#c81e1e" {
		t.Error(c.Apps[1].Background)
	}
	if want := []string{"/opt/my chrome/chrome", "--user-data-dir=/home/a b/apps", "--profile-directory=Default", "--app-id=" + appA}; !slices.Equal(a.launcher, want) {
		t.Errorf("%q", a.launcher)
	}
	// Media Box's own profile needs its usual flags; anyone else's is left as it is.
	ours, other := installedFlags("/home/a b/apps", a, []string{"--extra"}, false), installedFlags("/x", a, []string{"--extra"}, true)
	if !slices.Contains(ours, "--password-store=basic") || !slices.Contains(ours, "--extra") || !slices.Contains(ours, "--kiosk") {
		t.Error(ours)
	}
	if slices.Contains(other, "--password-store=basic") || slices.Contains(other, "--extra") || !slices.Contains(other, "--start-maximized") {
		t.Error(other)
	}

	off := false
	c = &Config{InstalledApps: &off}
	if withInstalled(c, data); len(c.Apps) != 0 {
		t.Error("shown although turned off")
	}
}

func TestIconGround(t *testing.T) {
	round := func(x, y int) bool { return (x-50)*(x-50)+(y-50)*(y-50) < 48*48 }
	green, white, black, none := color.NRGBA{20, 180, 60, 255}, color.NRGBA{255, 255, 255, 255}, color.NRGBA{10, 10, 10, 255}, color.NRGBA{}
	bar := func(c color.Color) func(x, y int) color.Color { // a loose logo, no background
		return func(x, y int) color.Color {
			if (x+y)%50 < 15 {
				return c
			}
			return none
		}
	}
	for name, c := range map[string]struct {
		at   func(x, y int) color.Color
		want string
	}{
		"circle": {func(x, y int) color.Color {
			if x > 40 && x < 60 && y > 40 && y < 60 {
				return white
			}
			if round(x, y) {
				return green
			}
			return none
		}, "#14b43c"},
		"bright logo": {bar(white), "#2d2d2d"},
		"dark logo":   {bar(black), "#e1e1e1"},
		"empty":       {func(x, y int) color.Color { return none }, ""},
	} {
		p := filepath.Join(t.TempDir(), "i.png")
		drawIcon(t, p, c.at)
		if got := iconGround(p); got != c.want {
			t.Errorf("%s: %s, want %s", name, got, c.want)
		}
	}
}
