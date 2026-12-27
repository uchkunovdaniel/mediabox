package main

import (
	"errors"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"
)

func browserCandidates() []string {
	switch runtime.GOOS {
	case "windows":
		var out []string
		// Edge first: always installed, and gets Netflix's best quality on Windows.
		for _, rel := range []string{`Microsoft\Edge\Application\msedge.exe`, `Google\Chrome\Application\chrome.exe`} {
			for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles", "LocalAppData"} {
				if base := os.Getenv(env); base != "" {
					out = append(out, filepath.Join(base, rel))
				}
			}
		}
		return out
	case "darwin":
		return []string{"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"}
	}
	// Chrome and Edge ship the DRM module that Netflix and others need.
	return []string{"google-chrome-stable", "google-chrome", "microsoft-edge-stable", "chromium", "chromium-browser"}
}

func findBrowser(override string) (string, error) {
	list := browserCandidates()
	if override != "" {
		list = append([]string{override}, list...)
	}
	for _, c := range list {
		if p, err := exec.LookPath(c); err == nil {
			return p, nil
		}
	}
	return "", errors.New("Google Chrome is not installed")
}

func baseFlags(profile string) []string {
	return []string{
		"--user-data-dir=" + profile,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-background-mode",
		"--disable-session-crashed-bubble",
		"--hide-crash-restore-bubble",
		"--password-store=basic", // no keyring prompt on a box that signs in by itself
	}
}

func homeFlags(profile, url string, windowed bool) []string {
	f := append(baseFlags(profile), "--app="+url)
	if !windowed {
		f = append(f, "--kiosk")
	}
	return f
}

// In a window, a streaming app keeps its close button: that is the way home on a normal desktop.
func appFlags(profile string, a App, extra []string, windowed bool) []string {
	f := append(baseFlags(profile), extra...)
	if a.Tabs {
		return append(f, "--start-maximized", a.URL)
	}
	return append(f, showFlag(windowed), "--autoplay-policy=no-user-gesture-required", "--app="+a.URL)
}

func showFlag(windowed bool) string {
	if windowed {
		return "--start-maximized"
	}
	return "--kiosk"
}

// installedFlags starts a web app the way its menu entry does, so it keeps the
// sign-ins of the browser profile it was installed in.
func installedFlags(profile string, a App, extra []string, windowed bool) []string {
	f := slices.Clone(a.launcher[1:])
	if slices.Contains(f, "--user-data-dir="+profile) { // installed from the Browser tile
		f = append(f, baseFlags(profile)[1:]...)
		f = append(f, extra...)
	}
	return append(f, showFlag(windowed), "--autoplay-policy=no-user-gesture-required")
}

// Runner keeps at most one streaming app open, which matters on old hardware.
type Runner struct {
	browser  string
	profile  string
	extra    []string
	notify   func(id string)
	windowed bool

	launch sync.Mutex // serialises Open and Close
	mu     sync.Mutex
	id     string
	cmd    *exec.Cmd
	native bool
	done   chan struct{}
}

func (r *Runner) Running() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.id
}

func (r *Runner) Open(a App) error { return r.open(a, false) }

// open starts an app. With again, it does so even if that app is open already, for a page sent to it.
func (r *Runner) open(a App, again bool) error {
	r.launch.Lock()
	defer r.launch.Unlock()
	if r.Running() == a.ID && !again {
		return nil
	}
	r.stop()

	var cmd *exec.Cmd
	native := false
	if len(a.Command) > 0 {
		if p, err := exec.LookPath(a.Command[0]); err == nil {
			cmd, native = exec.Command(p, a.Command[1:]...), true
		}
	}
	if len(a.launcher) > 0 {
		cmd = exec.Command(a.launcher[0], installedFlags(r.profile, a, r.extra, r.windowed)...)
	}
	if cmd == nil {
		if a.URL == "" {
			return errors.New(a.Name + " is not installed")
		}
		if r.browser == "" {
			return errors.New("Google Chrome is not installed")
		}
		cmd = exec.Command(r.browser, appFlags(r.profile, a, r.extra, r.windowed)...)
	}
	ownGroup(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan struct{})
	r.mu.Lock()
	r.id, r.cmd, r.native, r.done = a.ID, cmd, native, done
	r.mu.Unlock()
	r.notify(a.ID)

	go func() {
		if err := cmd.Wait(); err != nil {
			log.Printf("%s closed: %v", a.ID, err)
		}
		r.mu.Lock()
		r.id, r.cmd = "", nil
		r.mu.Unlock()
		close(done)
		r.notify("")
	}()
	return nil
}

// Close returns to the home screen.
func (r *Runner) Close() {
	r.launch.Lock()
	defer r.launch.Unlock()
	r.stop()
}

func (r *Runner) stop() {
	r.mu.Lock()
	cmd, native, done := r.cmd, r.native, r.done
	r.mu.Unlock()
	if cmd == nil {
		return
	}
	askToQuit(cmd, native) // politely, so the browser saves your sign-ins
	select {
	case <-done:
		return
	case <-time.After(5 * time.Second):
	}
	forceQuit(cmd)
	<-done
}
