package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log"
	"math/big"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// The phone remote. Nothing listens on the network until someone chooses Phone
// Remote on the TV. The code shown there carries this box's certificate
// fingerprint and a one-time key, so the phone knows it reached the right box and
// the box knows the phone's owner could see the TV. All traffic is TLS.

// input types and points on this computer. Keys use the names in remoteKeys.
type input interface {
	Key(name string) error
	Text(s string) error
	Move(dx, dy int) error
	Scroll(dx, dy int) error
	Click(right bool) error
}

var remoteKeys = map[string]bool{"up": true, "down": true, "left": true, "right": true, "enter": true, "back": true,
	"play": true, "fullscreen": true, "delete": true, "tab": true, "volup": true, "voldown": true, "mute": true}

const pairingTime = 5 * time.Minute

type phone struct {
	Name string `json:"name"`
	Hash string `json:"hash"` // of its key; the key itself stays on the phone
}

type remoteFile struct {
	Cert   string  `json:"cert"`
	Key    string  `json:"key"`
	Phones []phone `json:"phones"`
}

type Remote struct {
	srv  *Server
	path string
	port int
	dev  input // nil when this computer can't be controlled

	mu      sync.Mutex
	file    remoteFile
	cert    tls.Certificate
	ln      net.Listener
	conns   map[net.Conn]bool
	byes    map[net.Conn]func() // tells a connected phone it was forgotten
	pairKey string
	pairEnd time.Time
}

type phoneMsg struct {
	T    string  `json:"t"`
	Key  string  `json:"key,omitempty"`
	Name string  `json:"name,omitempty"`
	ID   string  `json:"id,omitempty"`
	S    string  `json:"s,omitempty"`
	X    float64 `json:"x,omitempty"`
	Y    float64 `json:"y,omitempty"`
}

func newRemote(srv *Server, dir string, port int) *Remote {
	r := &Remote{srv: srv, path: filepath.Join(dir, "remote.json"), port: port, conns: map[net.Conn]bool{}, byes: map[net.Conn]func(){}}
	if b, err := os.ReadFile(r.path); err == nil {
		if err := json.Unmarshal(b, &r.file); err != nil {
			log.Print("remote.json: ", err)
		}
	}
	return r
}

// Resume listens again after a restart if a phone is already paired.
func (r *Remote) Resume() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.file.Phones) > 0 {
		if err := r.listen(); err != nil {
			log.Print("phone remote: ", err)
		}
	}
}

func (r *Remote) save() error {
	b, err := json.MarshalIndent(r.file, "", "  ")
	if err != nil {
		return err
	}
	tmp := r.path + ".new"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, r.path)
}

func (r *Remote) listen() error {
	if r.ln != nil {
		return nil
	}
	cert, err := tls.X509KeyPair([]byte(r.file.Cert), []byte(r.file.Key))
	if err != nil {
		if r.file.Cert, r.file.Key, err = newCert(); err != nil {
			return err
		}
		r.file.Phones = nil // they trust the old certificate
		if err = r.save(); err != nil {
			return err
		}
		if cert, err = tls.X509KeyPair([]byte(r.file.Cert), []byte(r.file.Key)); err != nil {
			return err
		}
	}
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", r.port))
	if err != nil {
		return err
	}
	if r.dev == nil {
		if r.dev, err = openInput(); err != nil {
			r.dev = nil
			log.Print("phone remote can't type or point: ", err)
		}
	}
	r.cert, r.ln = cert, ln
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			r.mu.Lock()
			full := len(r.conns) >= 16
			if !full {
				r.conns[c] = true
			}
			r.mu.Unlock()
			if full {
				c.Close()
				continue
			}
			go r.serve(c, cert)
		}
	}()
	return nil
}

// stop closes the network port and every connection. Callers hold mu.
func (r *Remote) stop() {
	if r.ln != nil {
		r.ln.Close()
		r.ln = nil
	}
	for c := range r.conns {
		c.Close()
	}
}

func newCert() (string, string, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	serial, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return "", "", err
	}
	t := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: "Media Box"},
		NotBefore: time.Now().Add(-24 * time.Hour), NotAfter: time.Now().AddDate(20, 0, 0)}
	der, err := x509.CreateCertificate(rand.Reader, t, t, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	pk, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", "", err
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})),
		string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pk})), nil
}

func randomKey() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails
	return base64.RawURLEncoding.EncodeToString(b)
}

func hashKey(k string) string {
	h := sha256.Sum256([]byte(k))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// StartPairing opens the network port and returns the link to show as a QR code.
func (r *Remote) StartPairing() (string, error) {
	hosts := localHosts()
	if len(hosts) == 0 {
		return "", errors.New("connect this computer to your network first")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if err := r.listen(); err != nil {
		return "", err
	}
	r.pairKey, r.pairEnd = randomKey(), time.Now().Add(pairingTime)
	key := r.pairKey
	time.AfterFunc(pairingTime, func() { r.endPairing(key) })
	print := sha256.Sum256(r.cert.Certificate[0])
	return fmt.Sprintf("mediabox://pair?h=%s&p=%d&f=%s&k=%s", url.QueryEscape(strings.Join(hosts, "~")), r.port,
		base64.RawURLEncoding.EncodeToString(print[:]), key), nil
}

// endPairing cancels one code, or whichever is showing when key is "".
func (r *Remote) endPairing(key string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if key != "" && key != r.pairKey {
		return
	}
	r.pairKey = ""
	if len(r.file.Phones) == 0 {
		r.stop()
	}
}

func (r *Remote) Phones() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.file.Phones)
}

// Forget unpairs every phone and closes the network port.
func (r *Remote) Forget() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.file.Phones, r.pairKey = nil, ""
	for c, bye := range r.byes { // so the phone can say what happened
		late := time.AfterFunc(time.Second, func() { c.Close() })
		bye()
		late.Stop()
	}
	r.stop()
	return r.save()
}

// admit checks a phone's key. A pairing key works once and is swapped for a lasting one.
func (r *Remote) admit(key, name string) (newKey string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if key == "" || r.ln == nil {
		return "", false
	}
	h := []byte(hashKey(key))
	for _, p := range r.file.Phones {
		if subtle.ConstantTimeCompare(h, []byte(p.Hash)) == 1 {
			return "", true
		}
	}
	if r.pairKey == "" || time.Now().After(r.pairEnd) || subtle.ConstantTimeCompare(h, []byte(hashKey(r.pairKey))) != 1 {
		return "", false
	}
	r.pairKey, newKey = "", randomKey()
	before := r.file.Phones
	r.file.Phones = append(before[:len(before):len(before)], phone{Name: name, Hash: hashKey(newKey)})
	if err := r.save(); err != nil {
		r.file.Phones = before
		log.Print("phone remote: ", err)
		return "", false
	}
	return newKey, true
}

func (r *Remote) serve(raw net.Conn, cert tls.Certificate) {
	defer func() {
		raw.Close()
		r.mu.Lock()
		delete(r.conns, raw)
		delete(r.byes, raw)
		r.mu.Unlock()
	}()
	c := tls.Server(raw, &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13})
	_ = c.SetDeadline(time.Now().Add(10 * time.Second))
	in := bufio.NewScanner(c)
	in.Buffer(make([]byte, 4096), 8192)
	next := func() (m phoneMsg, ok bool) {
		return m, in.Scan() && json.Unmarshal(in.Bytes(), &m) == nil
	}
	var wmu sync.Mutex
	send := func(v any) error {
		b, _ := json.Marshal(v)
		wmu.Lock()
		defer wmu.Unlock()
		_ = c.SetWriteDeadline(time.Now().Add(10 * time.Second))
		_, err := c.Write(append(b, '\n'))
		return err
	}

	hello, ok := next()
	if !ok || hello.T != "hello" {
		return
	}
	name := cleanName(hello.Name)
	newKey, ok := r.admit(hello.Key, name)
	if !ok {
		_ = send(map[string]any{"t": "refused"})
		return
	}
	if newKey != "" {
		r.srv.announce("paired", name)
	}
	cfg, _ := loadConfig(r.srv.dir)
	if cfg == nil {
		return
	}
	type app struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		Background string `json:"background,omitempty"`
		Label      string `json:"label,omitempty"`
	}
	paint(cfg.Apps)
	apps := []app{}
	for _, a := range cfg.Apps {
		apps = append(apps, app{a.ID, a.Name, a.Background, a.Label})
	}
	host, _ := os.Hostname()
	state, done := r.srv.subscribe()
	defer done()
	if send(map[string]any{"t": "welcome", "key": newKey, "name": strings.TrimSuffix(host, ".local"), "hosts": localHosts(),
		"apps": apps, "pointer": r.dev != nil, "sleep": canSleep(), "links": true}) != nil {
		return
	}
	r.mu.Lock()
	r.byes[raw] = func() { _ = send(map[string]any{"t": "refused"}) }
	r.mu.Unlock()
	closed := make(chan struct{})
	defer close(closed)
	go func() {
		for {
			select {
			case id := <-state.id:
				if send(map[string]any{"t": "state", "id": id}) != nil {
					raw.Close()
					return
				}
			case <-closed:
				return
			}
		}
	}()
	for {
		_ = c.SetReadDeadline(time.Now().Add(45 * time.Second)) // the phone pings every 15
		m, ok := next()
		if !ok {
			return
		}
		if m.T == "ping" {
			_ = send(map[string]any{"t": "pong"})
			continue
		}
		if m.T == "leave" { // unpaired on the phone
			key := hello.Key
			if newKey != "" {
				key = newKey
			}
			r.drop(hashKey(key))
			return
		}
		if err := r.do(m); err != nil {
			log.Print("phone remote: ", err)
			_ = send(map[string]any{"t": "error", "s": err.Error()})
		} else if m.T == "link" {
			_ = send(map[string]any{"t": "opened"})
		}
	}
}

func (r *Remote) drop(hash string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.file.Phones = slices.DeleteFunc(slices.Clone(r.file.Phones), func(p phone) bool { return p.Hash == hash })
	if err := r.save(); err != nil {
		log.Print("phone remote: ", err)
	}
	if len(r.file.Phones) == 0 && r.pairKey == "" {
		r.stop()
	}
}

func (r *Remote) do(m phoneMsg) error {
	s := r.srv
	switch m.T {
	case "open":
		return s.openApp(m.ID)
	case "link":
		return s.openLink(m.S)
	case "home":
		s.runner.Close()
		return nil
	case "power":
		return s.power(m.ID)
	case "key":
		if !remoteKeys[m.ID] {
			return fmt.Errorf("unknown key %q", m.ID)
		}
		// The home screen takes these itself, even when its window isn't in front.
		if s.runner.Running() == "" {
			switch m.ID {
			case "up", "down", "left", "right", "enter", "back":
				s.announce("key", m.ID)
				return nil
			}
		}
	}
	if r.dev == nil {
		return errors.New("this computer can't be controlled from the phone")
	}
	px := func(v float64) int { return int(max(-2000, min(2000, v))) }
	switch m.T {
	case "key":
		return r.dev.Key(m.ID)
	case "move":
		return r.dev.Move(px(m.X), px(m.Y))
	case "scroll":
		return r.dev.Scroll(px(m.X), px(m.Y))
	case "click":
		return r.dev.Click(m.ID == "right")
	case "text":
		if len(m.S) > 2000 || !utf8.ValidString(m.S) || strings.ContainsFunc(m.S, unicode.IsControl) {
			return errors.New("that text can't be typed")
		}
		return r.dev.Text(m.S)
	}
	return fmt.Errorf("unknown message %q", m.T)
}

func cleanName(s string) string {
	s = strings.TrimSpace(strings.Map(func(c rune) rune {
		if unicode.IsPrint(c) {
			return c
		}
		return -1
	}, s))
	if r := []rune(s); len(r) > 40 {
		s = string(r[:40])
	}
	if s == "" {
		return "Phone"
	}
	return s
}

// localHosts lists where a phone on the same network can find this computer:
// the address used for the internet, then its .local name in case that changes.
func localHosts() []string {
	var out []string
	if c, err := net.Dial("udp4", "192.0.2.1:9"); err == nil { // sends nothing, only picks a route
		if ip := c.LocalAddr().(*net.UDPAddr).IP; !ip.IsLoopback() {
			out = append(out, ip.String())
		}
		c.Close()
	}
	if len(out) == 0 { // a network without internet
		addrs, _ := net.InterfaceAddrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				out = append(out, n.IP.String())
				break
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	if h, err := os.Hostname(); err == nil && h != "" && h != "localhost" && len(h) <= 40 {
		out = append(out, strings.TrimSuffix(h, ".local")+".local")
	}
	return out
}
