// Media Box: a TV home screen for an old laptop.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"
)

func callHome(host string) error {
	req, err := http.NewRequest(http.MethodPost, "http://"+host+"/api/home", nil)
	if err != nil {
		return err
	}
	req.Header.Set(guardHeader, "1")
	res, err := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		return fmt.Errorf("unexpected reply: %s", res.Status)
	}
	return nil
}

func main() {
	port := flag.Int("port", 47800, "local port")
	windowed := flag.Bool("windowed", false, "run in windows on a normal desktop, instead of full screen")
	noBrowser := flag.Bool("no-browser", false, "only run the server (for development)")
	config := flag.String("config", "", "settings folder (default: your user settings folder)")
	version := flag.Bool("version", false, "print the version and stop")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "usage: mediabox [flags]        start the home screen\n       mediabox [flags] home   close the open app and go home")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *version {
		fmt.Print(versionFile)
		return
	}
	host := fmt.Sprintf("127.0.0.1:%d", *port)

	if flag.Arg(0) == "home" {
		if err := callHome(host); err != nil {
			log.Fatal(err)
		}
		return
	}

	dir := *config
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(base, "mediabox")
	}
	cfg, err := loadConfig(dir)
	if cfg == nil {
		log.Fatal(err)
	}
	if err != nil {
		log.Print(err)
	}

	ln, err := net.Listen("tcp", host)
	if err != nil {
		if callHome(host) == nil { // already running: just go home
			return
		}
		log.Fatal(err)
	}

	browser, err := findBrowser(cfg.Browser)
	if err != nil {
		log.Print(err)
	}
	runner := &Runner{browser: browser, profile: filepath.Join(dir, "profile-apps"), extra: cfg.BrowserFlags, windowed: *windowed}
	quit := make(chan struct{})
	var once sync.Once
	srv := &Server{dir: dir, host: host, runner: runner, power: power,
		quit: func() { once.Do(func() { close(quit) }) }, subs: map[*sub]bool{}}
	srv.remote = newRemote(srv, dir, *port+1)
	srv.pictures = picturesDir()
	srv.canUpdate = canUpdate()
	srv.update = &Updater{look: newestRelease, install: installUpdate, done: func() {
		if !kiosk() { // the menu says to open Media Box again
			return
		}
		for runner.Running() != "" { // don't interrupt a film
			time.Sleep(2 * time.Second)
		}
		_, _ = tool(5*time.Second, "", "openbox", "--reconfigure")
		srv.quit() // linux/session starts the new version
	}}
	runner.notify = srv.broadcast
	go func() { log.Fatal(http.Serve(ln, srv.handler())) }()
	watchHomeKey(runner.Close)
	srv.remote.Resume()

	var home *exec.Cmd
	if !*noBrowser {
		if browser == "" {
			log.Fatal("install Google Chrome, then start Media Box again")
		}
		home = exec.Command(browser, homeFlags(filepath.Join(dir, "profile-home"), "http://"+host+"/", *windowed)...)
		ownGroup(home)
		if err := home.Start(); err != nil {
			log.Fatal(err)
		}
		go func() { _ = home.Wait(); srv.quit() }()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case <-sig:
	case <-quit:
	}
	runner.Close()
	if home != nil {
		askToQuit(home, false)
		time.Sleep(500 * time.Millisecond)
	}
}
