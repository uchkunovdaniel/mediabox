package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	releases   = "https://github.com/uchkunovdaniel/mediabox/releases"
	updateUnit = "mediabox-update.service"
	updateLog  = "/run/mediabox-update.log"
	setupTool  = "/usr/local/bin/mediabox-setup"
)

// Updater looks for a newer release and installs it. Media Box has no special rights:
// it can only ask the system to run mediabox-setup --update (see linux/install.sh).
type Updater struct {
	look    func() (string, error) // finds the newest version
	install func() error
	done    func() // runs once an update is in place

	mu      sync.Mutex
	latest  string
	checked time.Time
	state   string // "", "running", "done" or "failed"
	message string
}

type updateNews struct {
	Current string `json:"current"`
	Latest  string `json:"latest,omitempty"` // only when it is newer
	State   string `json:"state,omitempty"`
	Message string `json:"message,omitempty"`
}

func canUpdate() bool {
	me, err := os.Executable()
	if err != nil || me != "/usr/local/bin/mediabox" {
		return false
	}
	_, err = os.Stat(setupTool)
	return err == nil
}

var versionShape = regexp.MustCompile(`^[0-9]+(\.[0-9]+)+$`)

// newestRelease follows the "latest" link, as mediabox-setup does. Nothing about this computer is sent.
func newestRelease() (string, error) {
	res, err := (&http.Client{Timeout: 20 * time.Second}).Head(releases + "/latest")
	if err != nil {
		return "", errors.New("can't reach GitHub. Check the internet connection")
	}
	res.Body.Close()
	p := res.Request.URL.Path
	v := strings.TrimPrefix(p[strings.LastIndex(p, "/")+1:], "v")
	if res.StatusCode != http.StatusOK || !versionShape.MatchString(v) {
		return "", errors.New("GitHub gave an unexpected answer. Try again later")
	}
	return v, nil
}

func newer(a, b string) bool {
	x, y := strings.Split(strings.TrimSpace(a), "."), strings.Split(strings.TrimSpace(b), ".")
	for i := range max(len(x), len(y)) {
		var m, n int
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

// News says where things stand. It asks GitHub twice a day at most, or at once with now.
func (u *Updater) News(now bool) (updateNews, error) {
	u.mu.Lock()
	ask := now || time.Since(u.checked) > 12*time.Hour
	if ask {
		u.checked = time.Now()
	}
	u.mu.Unlock()
	var err error
	if ask {
		var v string
		v, err = u.look()
		u.mu.Lock()
		if err == nil {
			u.latest = v
		} else {
			u.checked = time.Now().Add(-11*time.Hour - 50*time.Minute) // the Wi-Fi may just not be up yet
		}
		u.mu.Unlock()
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	n := updateNews{Current: strings.TrimSpace(versionFile), State: u.state, Message: u.message}
	if newer(u.latest, n.Current) {
		n.Latest = u.latest
	}
	return n, err
}

func (u *Updater) Start() {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.state == "running" || u.state == "done" {
		return
	}
	u.state, u.message = "running", ""
	go func() {
		err := u.install()
		u.mu.Lock()
		u.state = "done"
		if err != nil {
			log.Print("update: ", err)
			u.state, u.message = "failed", err.Error()
		}
		u.mu.Unlock()
		if err == nil {
			u.done()
		}
	}()
}

func installUpdate() error {
	const limit = 20 * time.Minute
	started := time.Now()
	_, err := tool(limit, "", "systemctl", "--no-ask-password", "start", updateUnit)
	if err == nil {
		return nil
	}
	if st, e := os.Stat(updateLog); e == nil && st.ModTime().After(started.Add(-time.Second)) { // it ran, and failed
		b, _ := os.ReadFile(updateLog)
		return errors.New(whyStopped(string(b)))
	}
	// Live systems usually let their user run anything.
	if _, e := tool(10*time.Second, "", "sudo", "-n", "true"); e == nil {
		out, e := tool(limit, "", "sudo", "-n", setupTool, "--update")
		if e == nil {
			return nil
		}
		return errors.New(whyStopped(out + "\n" + e.Error()))
	}
	log.Print("update: ", err)
	return errors.New("this laptop doesn't allow updating from here. In a terminal, run: sudo mediabox-setup --update")
}

// whyStopped finds the reason in what mediabox-setup printed.
func whyStopped(out string) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if why, ok := strings.CutPrefix(lines[i], "Stopped: "); ok {
			return why
		}
	}
	return "the update didn't finish. Try again later"
}
