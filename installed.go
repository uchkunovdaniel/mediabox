package main

import (
	"bufio"
	"cmp"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
)

var webAppID = regexp.MustCompile(`^--app-id=([a-p]{32})$`)

// On Linux, Chrome and browsers built on it write a menu entry for every web app
// you install. dataDir is where those entries and their icons live.
func dataDir() string {
	if runtime.GOOS != "linux" {
		return ""
	}
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share")
}

// installedApps lists the web apps installed from the browser, by name.
func installedApps(data string) []App {
	if data == "" {
		return nil
	}
	files, _ := filepath.Glob(filepath.Join(data, "applications", "*.desktop"))
	var apps []App
	for _, f := range files {
		a, ok := readWebApp(f, data)
		if ok && !slices.ContainsFunc(apps, func(b App) bool { return a.ID == b.ID }) {
			apps = append(apps, a)
		}
	}
	slices.SortStableFunc(apps, func(a, b App) int {
		return cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return apps
}

func readWebApp(file, data string) (App, bool) {
	f, err := os.Open(file)
	if err != nil {
		return App{}, false
	}
	defer f.Close()
	entry, inEntry := map[string]string{}, false
	for in := bufio.NewScanner(f); in.Scan(); {
		line := strings.TrimSpace(in.Text())
		if strings.HasPrefix(line, "[") {
			inEntry = line == "[Desktop Entry]" // the sections after it are the app's shortcuts
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && inEntry {
			entry[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	if entry["Name"] == "" || entry["Hidden"] == "true" || entry["NoDisplay"] == "true" {
		return App{}, false
	}
	a := App{Name: entry["Name"], launcher: splitExec(entry["Exec"])}
	for _, arg := range a.launcher {
		if m := webAppID.FindStringSubmatch(arg); m != nil {
			a.ID = "installed-" + m[1]
		}
	}
	if a.ID == "" {
		return App{}, false // some other program
	}
	if a.iconFile = findIcon(entry["Icon"], data); a.iconFile != "" {
		a.Icon = "/api/icon/" + a.ID
	}
	return a, true
}

// splitExec reads the Exec line of a menu entry, leaving out placeholders such as %U.
func splitExec(s string) []string {
	var out []string
	var word strings.Builder
	started, quoted := false, false
	end := func() {
		w := word.String()
		if started && !(len(w) == 2 && w[0] == '%') {
			out = append(out, strings.ReplaceAll(w, "%%", "%"))
		}
		word.Reset()
		started = false
	}
	for i := 0; i < len(s); i++ {
		switch c := s[i]; {
		case c == '\\' && i+1 < len(s):
			i++
			word.WriteByte(s[i])
			started = true
		case c == '"':
			quoted, started = !quoted, true
		case c == ' ' && !quoted:
			end()
		default:
			word.WriteByte(c)
			started = true
		}
	}
	end()
	return out
}

// findIcon takes a path or, from older browsers, only a name.
func findIcon(icon, data string) string {
	tries := []string{icon}
	if icon != "" && !filepath.IsAbs(icon) {
		tries = nil
		for _, size := range []int{512, 256, 192, 128, 96, 64, 48, 32} {
			tries = append(tries, filepath.Join(data, "icons", "hicolor", fmt.Sprintf("%dx%[1]d", size), "apps", filepath.Base(icon)+".png"))
		}
	}
	for _, p := range tries {
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() && strings.HasSuffix(p, ".png") {
			return p
		}
	}
	return ""
}

// iconGround picks a tile colour that suits an icon: the icon's own background when
// it has one, so its edge disappears, or else a dark or light one that shows it up.
func iconGround(file string) string {
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	size, _, err := image.DecodeConfig(f)
	if err != nil || size.Width > 1024 || size.Height > 1024 {
		return ""
	}
	if _, err := f.Seek(0, 0); err != nil {
		return ""
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return ""
	}
	type rgb [3]int
	at := func(x, y int) (rgb, bool) { // false where the icon is see-through
		r, g, b, a := img.At(x, y).RGBA()
		if a < 0xe000 {
			return rgb{}, false
		}
		return rgb{int(r * 255 / a), int(g * 255 / a), int(b * 255 / a)}, true
	}
	box, sum, n := image.Rectangle{}, rgb{}, 0
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if c, ok := at(x, y); ok {
				box = box.Union(image.Rect(x, y, x+1, y+1))
				sum, n = rgb{sum[0] + c[0], sum[1] + c[1], sum[2] + c[2]}, n+1
			}
		}
	}
	if n == 0 {
		return ""
	}
	// Look just inside the middle of each side, which works for squares and circles alike.
	groups, seen, solid := map[rgb][]rgb{}, 0, 0
	for i := 30; i <= 70; i += 2 {
		x, y := box.Min.X+box.Dx()*i/100, box.Min.Y+box.Dy()*i/100
		dx, dy := box.Dx()*6/100, box.Dy()*6/100
		for _, p := range []image.Point{{x, box.Min.Y + dy}, {x, box.Max.Y - 1 - dy}, {box.Min.X + dx, y}, {box.Max.X - 1 - dx, y}} {
			seen++
			if c, ok := at(p.X, p.Y); ok {
				solid++
				k := rgb{c[0] / 32, c[1] / 32, c[2] / 32}
				groups[k] = append(groups[k], c)
			}
		}
	}
	mean := func(cs []rgb) (m rgb) {
		for _, c := range cs {
			m = rgb{m[0] + c[0], m[1] + c[1], m[2] + c[2]}
		}
		return rgb{m[0] / len(cs), m[1] / len(cs), m[2] / len(cs)}
	}
	var ground rgb
	if solid*10 >= seen*9 {
		var most []rgb
		for _, g := range groups {
			if len(g) > len(most) || (len(g) == len(most) && slices.Compare(g[0][:], most[0][:]) < 0) {
				most = g
			}
		}
		ground = mean(most)
	} else {
		c := rgb{sum[0] / n, sum[1] / n, sum[2] / n}
		to, share := 255, 88 // a dark logo gets a pale tint of itself
		if c[0]*3+c[1]*6+c[2] > 1100 {
			to, share = 0, 82 // and a bright one a deep shade
		}
		for i := range ground {
			ground[i] = (c[i]*(100-share) + to*share) / 100
		}
	}
	return fmt.Sprintf("#%02x%02x%02x", ground[0], ground[1], ground[2])
}

// withInstalled adds the web apps installed from the browser after the listed ones,
// leaving out any that are listed already.
func withInstalled(c *Config, data string) {
	if c.InstalledApps != nil && !*c.InstalledApps {
		return
	}
	listed := slices.Clone(c.Apps)
	for _, a := range installedApps(data) {
		if !slices.ContainsFunc(listed, func(b App) bool { return strings.EqualFold(a.Name, b.Name) }) {
			c.Apps = append(c.Apps, a)
		}
	}
}

// paint gives installed apps their tile colours. It reads the icons, so only screens that show them ask.
func paint(apps []App) {
	for i := range apps {
		if apps[i].iconFile != "" {
			apps[i].Background = iconGround(apps[i].iconFile)
		}
	}
}
