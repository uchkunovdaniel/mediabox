package main

import (
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func featureServer(t *testing.T) *Server {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	s := &Server{dir: t.TempDir(), host: "box", runner: &Runner{notify: func(string) {}}, subs: map[*sub]bool{}, pictures: t.TempDir()}
	s.update = &Updater{look: func() (string, error) { return "99.0", nil }}
	s.remote = newRemote(s, s.dir, 0)
	return s
}

func ids(apps []App) (out []string) {
	for _, a := range apps {
		out = append(out, a.ID)
	}
	return out
}

func TestArrange(t *testing.T) {
	s := featureServer(t)
	do := func(m arrangement, wantErr bool) string {
		t.Helper()
		id, err := s.change(m)
		if (err != nil) != wantErr {
			t.Fatalf("%+v: %v", m, err)
		}
		return id
	}
	load := func() *Config {
		t.Helper()
		c, err := loadConfig(s.dir)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	first := ids(load().Apps)
	raw, _ := os.ReadFile(filepath.Join(s.dir, "apps.json"))

	site := do(arrangement{Do: "add", Name: " Plex ", URL: "plex.tv"}, false)
	do(arrangement{Do: "order", IDs: []string{"spotify", site, "gone"}}, false)
	do(arrangement{Do: "hide", ID: "netflix"}, false)
	do(arrangement{Do: "rename", ID: "hbomax", Name: "Max"}, false)
	c := load()
	if got := ids(c.Apps); got[0] != "spotify" || got[1] != site || slices.Contains(got, "netflix") || len(got) != len(first) {
		t.Error("order or hiding is wrong: ", got)
	}
	if a, _ := c.find(site); a.Name != "Plex" || a.URL != "https://plex.tv" || a.Background == "" {
		t.Errorf("added site is wrong: %+v", a)
	}
	if a, _ := c.find("hbomax"); a.Name != "Max" || a.Label != "Max" {
		t.Errorf("rename is wrong: %+v", a)
	}
	do(arrangement{Do: "remove", ID: "spotify"}, true)
	do(arrangement{Do: "hide", ID: "nope"}, true)
	do(arrangement{Do: "add", Name: "x", URL: "javascript:alert(1)"}, true)
	do(arrangement{Do: "add", Name: "", URL: "a.b"}, true)
	do(arrangement{Do: "wipe", ID: "spotify"}, true)
	do(arrangement{Do: "remove", ID: site}, false)
	do(arrangement{Do: "show", ID: "netflix"}, false)
	if got := ids(load().Apps); len(got) != len(first) || slices.Contains(got, site) {
		t.Error("not back to the first list: ", got)
	}
	for _, id := range first[1:] {
		do(arrangement{Do: "hide", ID: id}, false)
	}
	do(arrangement{Do: "hide", ID: first[0]}, true) // one stays
	if now, _ := os.ReadFile(filepath.Join(s.dir, "apps.json")); string(now) != string(raw) {
		t.Error("apps.json was changed")
	}
	if err := os.WriteFile(layoutPath(s.dir), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if c, err := loadConfig(s.dir); err == nil || len(c.Apps) != len(first) {
		t.Error("a broken layout.json should show the usual apps and say so")
	}
}

func TestAddresses(t *testing.T) {
	for in, want := range map[string]string{"plex.tv": "https://plex.tv", " http://192.168.1.5:8096/web ": "http://192.168.1.5:8096/web",
		"plex": "", "": "", "file:///etc/passwd": "", "https://": "", "a b.com": "", "javascript:alert(1)": "", "https://a.b/\n--flag": ""} {
		if got, err := typedAddress(in); got != want || (err == nil) != (want != "") {
			t.Errorf("%q: %q, %v", in, got, err)
		}
	}
	for in, want := range map[string]string{"https://app.plex.tv": "Plex", "https://www.bbc.co.uk/iplayer": "Bbc", "https://192.168.1.5:8096": "192.168.1.5", "http://localhost": "Localhost", "https://x.com": "X"} {
		if got := siteName(in); got != want {
			t.Errorf("%s: %q, want %q", in, got, want)
		}
	}
}

func TestLinkApp(t *testing.T) {
	c, _ := parseConfig(defaultConfig)
	c.all = c.Apps
	for in, want := range map[string]string{"https://www.netflix.com/title/1": "netflix", "https://m.youtube.com/watch?v=1": "youtube", "https://notnetflix.com": "link",
		"https://www.google.com/search?q=a": "link", "https://example.org/a": "link", "https://open.spotify.com/track/1": "spotify"} {
		if a := c.linkApp(in); a.ID != want || a.URL != in || a.Command != nil {
			t.Errorf("%s opens as %+v", in, a)
		}
	}
}

func TestPhotos(t *testing.T) {
	s := featureServer(t)
	secret := filepath.Join(t.TempDir(), "secret.jpg")
	for _, f := range []string{"a.jpg", "Trip/b #1.PNG", ".hidden/c.jpg", "notes.txt"} {
		f = filepath.Join(s.pictures, f)
		_ = os.MkdirAll(filepath.Dir(f), 0o755)
		_ = os.WriteFile(f, []byte("x"), 0o600)
	}
	_ = os.WriteFile(secret, []byte("s"), 0o600)
	_ = os.Symlink(secret, filepath.Join(s.pictures, "link.jpg"))
	if got := photos(s.pictures); !slices.Equal(got, []string{"Trip/b #1.PNG", "a.jpg"}) {
		t.Error("found ", got)
	}
	h := s.handler()
	code := func(method, path string) int {
		r := httptest.NewRequest(method, path, nil)
		r.Host = "box"
		r.Header.Set(guardHeader, "1")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if code("GET", "/photos/a.jpg") != 404 {
		t.Error("pictures are served before anyone chose that")
	}
	if code("POST", "/api/photos/on") != 204 || code("GET", "/photos/a.jpg") != 200 || code("GET", "/photos/Trip/b%20%231.PNG") != 200 {
		t.Error("pictures aren't served")
	}
	for _, p := range []string{"/photos/link.jpg", "/photos/notes.txt", "/photos/..%2fa.jpg", "/photos/.."} {
		if c := code("GET", p); c == 200 {
			t.Error(p, " was served")
		}
	}
	if code("GET", "/api/wifi") != 404 || code("POST", "/api/terminal") == 204 {
		t.Error("the TV's settings are open outside the TV session")
	}
}

func TestVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.1.14", "0.1.13", true}, {"0.1.9", "0.1.13", false}, {"0.2", "0.1.99", true}, {"0.1.13", "0.1.13\n", false}, {"1.0.0", "1.0", false}, {"", "0.1", false}} {
		if newer(c.a, c.b) != c.want {
			t.Errorf("newer(%q, %q) is wrong", c.a, c.b)
		}
	}
	if got := whyStopped("a\nStopped: the clock is wrong\n==> x\n"); got != "the clock is wrong" {
		t.Error(got)
	}
}

func TestUpdater(t *testing.T) {
	asked, fail := 0, true
	done := make(chan bool, 1)
	u := &Updater{look: func() (string, error) { asked++; return "99.1", nil }, done: func() { done <- true },
		install: func() error {
			if fail {
				return errors.New("no")
			}
			return nil
		}}
	for range 3 {
		if n, err := u.News(false); err != nil || n.Latest != "99.1" {
			t.Fatal(n, err)
		}
	}
	if asked != 1 {
		t.Error("asked GitHub ", asked, " times")
	}
	state := func(want string) {
		t.Helper()
		for range 100 {
			if n, _ := u.News(false); n.State == want {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("never ", want)
	}
	u.Start()
	state("failed")
	fail = false
	u.Start()
	state("done")
	<-done
}

func TestWifiList(t *testing.T) {
	got := parseNetworks("*:Home:80:WPA2\n :Home:95:WPA2\n :Caf\\: \\\\:60:\n ::50:WPA2\n :Old:20:WPA1 WPA2\n :Uni:90:WPA2 802.1X\n", []string{"Old"})
	want := []network{{Name: "Home", Signal: 95, Locked: true, On: true}, {Name: "Old", Signal: 20, Locked: true, Saved: true},
		{Name: "Uni", Signal: 90, Locked: true, Work: true}, {Name: `Caf: \`, Signal: 60}}
	if !slices.Equal(got, want) {
		t.Errorf("%+v", got)
	}
}

func TestSoundOutputs(t *testing.T) {
	// A newer laptop: one profile, an output for each socket.
	cards := "Card #1\n\tName: alsa_card.pci-0000_00_1f.3-platform-skl\n\tProfiles:\n\t\tHiFi: Play HiFi (sinks: 3, sources: 2, priority: 1, available: yes)\n\tActive Profile: HiFi\n"
	sink := func(name, port, state string) string {
		return "Sink #1\n\tName: alsa_output.pci-0000_00_1f.3-platform-skl.HiFi__" + name + "__sink\n\tDescription: Tiger Lake " + port + "\n\tPorts:\n\t\t[Out] " + name + ": " + port +
			" (type: X, priority: 100, " + state + ")\n\tActive Port: [Out] " + name + "\n\tFormats:\n\t\tpcm\n"
	}
	sinks := sink("Speaker", "Speaker", "availability unknown") + sink("HDMI1", "HDMI / DisplayPort 1", "not available") + sink("HDMI2", "HDMI / DisplayPort 2", "available")
	var got []string
	for _, o := range parseOutputs(cards, sinks, "alsa_output.pci-0000_00_1f.3-platform-skl.HiFi__HDMI2__sink") {
		got = append(got, o.Name)
		if o.On {
			got = append(got, "*")
		}
	}
	if strings.Join(got, ",") != "Laptop Speakers,TV (HDMI 2),*" {
		t.Error(got)
	}
}

func TestPicture(t *testing.T) {
	p := parsePicture("Screen 0\neDP-1 connected 1366x768+0+0 (normal)\n   1366x768 60.00*+\nHDMI-1 connected primary 1920x1080+0+0 (normal)\n   3840x2160 30.00 +\n   1920x1080 60.00* 50.00\n   1920x1080i 60.00\n   1280x720 60.00\n   1024x768 60.00\n   720x480 60.00\nDP-1 disconnected\n   640x480 60.00\n")
	if p.Screen != "HDMI-1" || p.Size != "1920x1080" || !slices.Equal(p.Sizes, []string{"3840x2160", "1920x1080", "1280x720"}) {
		t.Errorf("%+v", p)
	}
	if p := parsePicture("eDP-1 connected 1366x768+0+0 (normal)\n   1366x768 60.00*+\n   1280x720 60.00\n"); p.Screen != "eDP-1" || len(p.Sizes) != 2 {
		t.Errorf("laptop only: %+v", p)
	}
}

func TestLaptopScreen(t *testing.T) {
	tv := "HDMI-1 connected primary 1920x1080+0+0 (normal)\n   1920x1080 60.00*+\n"
	for q, want := range map[string]string{
		tv: "", "eDP-1 connected primary 1366x768+0+0 (normal)\nHDMI-1 disconnected\n": "",
		"eDP-1 connected (normal left)\n   1366x768 60.00 +\n" + tv: "off", "LVDS-1 connected 1920x1080+0+0 (normal)\n" + tv: "on",
	} {
		if got := laptopScreen(q); got != want {
			t.Errorf("%q: %q, want %q", q, got, want)
		}
	}
	if setLaptop(t.TempDir(), "x\npicture y") == nil {
		t.Error("accepted a wrong choice")
	}
}

func TestFindDesktop(t *testing.T) {
	dir := t.TempDir()
	put := func(name, body string) { _ = os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600) }
	put("mediabox.desktop", "[Desktop Entry]\nExec=x\n")
	put("openbox.desktop", "[Desktop Entry]\nExec=openbox-session\n")
	put("lightdm-xsession.desktop", "[Desktop Entry]\nExec=default\n")
	if _, ok := findDesktop(dir); ok {
		t.Error("none of those is a desktop")
	}
	put("LXDE.desktop", "[Desktop Entry]\nExec=startlxde\nTryExec=sh\n")
	put("aa.desktop", "[Desktop Entry]\nExec=aa\nTryExec=surely-not-installed\n")
	if d, _ := findDesktop(dir); d.id != "LXDE" {
		t.Error(d)
	}
	put("xfce.desktop", "[Desktop Entry]\nName=Xfce\nExec=startxfce4\nDesktopNames=XFCE;\n[Other]\nExec=no\n")
	if d, _ := findDesktop(dir); d != (desktop{"xfce", "XFCE", "startxfce4"}) {
		t.Error(d)
	}
}

func TestKeepTV(t *testing.T) {
	dir := t.TempDir()
	for _, v := range [][2]string{{"sound", "a b"}, {"picture", "HDMI-1 1280x720"}, {"sound", "c"}} {
		if err := keepTV(dir, v[0], v[1]); err != nil {
			t.Fatal(err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "tv.conf")); string(b) != "picture HDMI-1 1280x720\nsound c\n" {
		t.Errorf("%q", b)
	}
}
