package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// kiosk is true when Media Box is the whole session (see linux/session). There is no
// desktop around it then, so the menu offers Wi-Fi, sound, picture and a terminal.
func kiosk() bool { return os.Getenv("MEDIABOX_KIOSK") == "1" }

func has(program string) bool {
	_, err := exec.LookPath(program)
	return err == nil
}

// tool runs a system program and returns what it printed. Its error is the program's own message.
func tool(limit time.Duration, stdin, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	cmd.Stdin = strings.NewReader(stdin)
	cmd.WaitDelay = time.Second
	var out, bad strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &bad
	err := cmd.Run()
	if err == nil {
		return out.String(), nil
	}
	if ctx.Err() != nil {
		return out.String(), errors.New(name + " took too long")
	}
	if msg := strings.TrimSpace(bad.String()); msg != "" {
		return out.String(), errors.New(msg)
	}
	return out.String(), err
}

// terminalApp opens like any other app, so Home closes it.
func terminalApp() App {
	return App{ID: "terminal", Name: "Terminal", Command: []string{"xterm", "-fullscreen", "-fa", "Monospace", "-fs", "16",
		"-bg", "#17181a", "-fg", "#f2f2f2", "-title", "Terminal", "-e", "bash", "-c", `echo 'Type exit or press F9 to go back to Media Box.'; echo; exec bash`}}
}

type desktop struct{ id, names, exec string }

// findDesktop picks the normal desktop to exit to: Xfce or GNOME first, then any other.
func findDesktop(dir string) (desktop, bool) {
	files, _ := filepath.Glob(filepath.Join(dir, "*.desktop"))
	var found []desktop
	for _, f := range files {
		id := strings.TrimSuffix(filepath.Base(f), ".desktop")
		// Media Box itself, bare window managers, and LightDM's entry for "whatever is the default".
		if id == "mediabox" || strings.HasPrefix(id, "openbox") || id == "lightdm-xsession" {
			continue
		}
		e := desktopEntry(f)
		if e["Exec"] == "" || e["Hidden"] == "true" || e["NoDisplay"] == "true" || (e["TryExec"] != "" && !has(e["TryExec"])) {
			continue
		}
		found = append(found, desktop{id, strings.TrimSuffix(e["DesktopNames"], ";"), e["Exec"]})
	}
	rank := func(d desktop) int {
		switch {
		case strings.HasPrefix(strings.ToLower(d.id), "xfce"):
			return 0
		case strings.HasPrefix(strings.ToLower(d.id), "gnome"):
			return 1
		}
		return 2
	}
	slices.SortStableFunc(found, func(a, b desktop) int { return rank(a) - rank(b) })
	if len(found) == 0 {
		return desktop{}, false
	}
	return found[0], true
}

// desktopEntry reads the [Desktop Entry] part of a .desktop file.
func desktopEntry(path string) map[string]string {
	out := map[string]string{}
	f, err := os.Open(path)
	if err != nil {
		return out
	}
	defer f.Close()
	in, main := bufio.NewScanner(f), false
	for in.Scan() {
		line := strings.TrimSpace(in.Text())
		if strings.HasPrefix(line, "[") {
			main = line == "[Desktop Entry]"
		} else if k, v, ok := strings.Cut(line, "="); ok && main {
			out[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return out
}

// exit leaves the home screen. In the TV session it tells linux/session which desktop to start;
// without one, or in a session started by an older version, it goes to the sign-in screen.
func (s *Server) exit() error {
	if kiosk() {
		d, ok := findDesktop("/usr/share/xsessions")
		next := os.Getenv("MEDIABOX_NEXT")
		if !ok || next == "" {
			_, err := tool(5*time.Second, "", "openbox", "--exit")
			return err
		}
		if err := os.WriteFile(next, []byte(d.id+"\n"+d.names+"\n"+d.exec+"\n"), 0o600); err != nil {
			return err
		}
	}
	go s.quit()
	return nil
}
