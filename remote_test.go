package main

import (
	"bufio"
	"crypto/sha256"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

type fakeInput struct {
	mu  sync.Mutex
	got []string
}

func (f *fakeInput) add(s string, a ...any) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, fmt.Sprintf(s, a...))
	return nil
}
func (f *fakeInput) Key(n string) error     { return f.add("key %s", n) }
func (f *fakeInput) Text(s string) error    { return f.add("text %s", s) }
func (f *fakeInput) Move(x, y int) error    { return f.add("move %d %d", x, y) }
func (f *fakeInput) Scroll(x, y int) error  { return f.add("scroll %d %d", x, y) }
func (f *fakeInput) Click(right bool) error { return f.add("click %v", right) }

type testPhone struct {
	t *testing.T
	c *tls.Conn
	r *bufio.Reader
}

func dialPhone(t *testing.T, s *Server, key string) (*testPhone, map[string]any) {
	t.Helper()
	c, err := tls.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", s.remote.ln.Addr().(*net.TCPAddr).Port), &tls.Config{InsecureSkipVerify: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(5 * time.Second))
	p := &testPhone{t, c, bufio.NewReader(c)}
	p.send(`{"t":"hello","key":%q,"name":"Test\u0007 phone"}`, key)
	return p, p.read()
}

func (p *testPhone) send(f string, a ...any) { fmt.Fprintf(p.c, f+"\n", a...) }

func (p *testPhone) read() (m map[string]any) {
	b, _ := p.r.ReadBytes('\n')
	json.Unmarshal(b, &m)
	return m
}

// sync waits until everything sent before it has been handled.
func (p *testPhone) sync() (errs int) {
	p.send(`{"t":"ping"}`)
	for {
		switch m := p.read(); m["t"] {
		case "pong":
			return errs
		case "error":
			errs++
		case nil:
			p.t.Fatal("connection closed")
		}
	}
}

func TestRemote(t *testing.T) {
	s, _ := testServer(t)
	dev := &fakeInput{}
	s.remote.dev = dev
	home, done := s.subscribe()
	defer done()
	<-home.id
	link, err := s.remote.StartPairing()
	if err != nil {
		t.Skip("no network: ", err)
	}
	defer func() { s.remote.mu.Lock(); s.remote.stop(); s.remote.mu.Unlock() }()
	u, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()

	if _, m := dialPhone(t, s, "wrong"); m["t"] != "refused" {
		t.Fatalf("wrong key: %v", m)
	}
	p, m := dialPhone(t, s, q.Get("k"))
	lasting, _ := m["key"].(string)
	if m["t"] != "welcome" || lasting == "" || len(m["apps"].([]any)) != 11 || m["pointer"] != true {
		t.Fatalf("pairing: %v", m)
	}
	print := sha256.Sum256(p.c.ConnectionState().PeerCertificates[0].Raw)
	if q.Get("f") != base64.RawURLEncoding.EncodeToString(print[:]) {
		t.Error("the code has the wrong fingerprint")
	}
	if n := <-home.news; n != [2]string{"paired", "Test phone"} {
		t.Error(n)
	}
	if _, m := dialPhone(t, s, q.Get("k")); m["t"] != "refused" {
		t.Error("a pairing code worked twice")
	}
	if b, _ := os.ReadFile(s.remote.path); strings.Contains(string(b), lasting) {
		t.Error("the phone's key is stored in the clear")
	}
	if st, _ := os.Stat(s.remote.path); st.Mode().Perm()&0o077 != 0 && os.PathSeparator == '/' {
		t.Error("remote.json can be read by others")
	}

	// At home, arrows go to the home screen; everything else to the computer.
	p.send(`{"t":"key","id":"left"}`)
	p.send(`{"t":"key","id":"volup"}`)
	p.send(`{"t":"move","x":5,"y":-99999}`)
	p.send(`{"t":"text","s":"Čaj \"&; $(x)"}`)
	if e := p.sync(); e != 0 {
		t.Error("errors:", e)
	}
	if n := <-home.news; n != [2]string{"key", "left"} {
		t.Error(n)
	}
	s.runner.mu.Lock()
	s.runner.id = "netflix"
	s.runner.mu.Unlock()
	p.send(`{"t":"key","id":"left"}`)
	for _, bad := range []string{`{"t":"key","id":"f4"}`, `{"t":"text","s":"a\nb"}`, `{"t":"open","id":"../x"}`, `{"t":"nope"}`} {
		p.send("%s", bad)
	}
	if e := p.sync(); e != 4 {
		t.Error("bad messages refused:", e)
	}
	if got := strings.Join(dev.got, "|"); got != `key volup|move 5 -2000|text Čaj "&; $(x)|key left` {
		t.Error(got)
	}
	s.runner.mu.Lock()
	s.runner.id = ""
	s.runner.mu.Unlock()

	// A page sent to the TV.
	if browser, err := exec.LookPath("true"); err == nil {
		s.runner.browser = browser
		for _, bad := range []string{"file:///etc/passwd", "x", "https://a.b/ --flag"} {
			p.send(`{"t":"link","s":%q}`, bad)
			if m := p.read(); m["t"] != "error" {
				t.Error(bad, m)
			}
		}
		for len(home.news) > 0 {
			<-home.news
		}
		p.send(`{"t":"link","s":"https://www.netflix.com/title/1"}`)
		for m := p.read(); m["t"] != "opened"; m = p.read() {
			if m == nil || m["t"] == "error" {
				t.Fatal("link: ", m)
			}
		}
		if n := <-home.news; n != [2]string{"link", "Netflix"} {
			t.Error(n)
		}
		s.runner.Close()
	}

	if _, m := dialPhone(t, s, lasting); m["t"] != "welcome" || m["key"] != "" {
		t.Errorf("coming back: %v", m)
	}
	again := newRemote(s, s.dir, 0)
	if again.Phones() != 1 {
		t.Error("phones are not remembered")
	}
	if err := s.remote.Forget(); err != nil || s.remote.ln != nil {
		t.Error("forget must close the port", err)
	}
	m = p.read()
	for m["t"] == "state" { // from the page above
		m = p.read()
	}
	if m["t"] != "refused" {
		t.Error("a forgotten phone must be told", m)
	}
	if m := p.read(); m != nil {
		t.Error("a forgotten phone is still connected")
	}
}

func TestPairingEnds(t *testing.T) {
	s, _ := testServer(t)
	s.remote.dev = &fakeInput{}
	if s.remote.Resume(); s.remote.ln != nil {
		t.Fatal("listening before anyone asked")
	}
	if _, err := s.remote.StartPairing(); err != nil {
		t.Skip(err)
	}
	s.remote.endPairing("another code")
	if s.remote.ln == nil {
		t.Error("an old code ended the new one")
	}
	s.remote.endPairing("")
	if s.remote.ln != nil {
		t.Error("still listening with no phones")
	}
}

func TestLeave(t *testing.T) {
	s, _ := testServer(t)
	s.remote.dev = &fakeInput{}
	link, err := s.remote.StartPairing()
	if err != nil {
		t.Skip(err)
	}
	u, _ := url.Parse(link)
	p, _ := dialPhone(t, s, u.Query().Get("k"))
	p.sync()
	p.send(`{"t":"leave"}`)
	for p.read() != nil {
	}
	if s.remote.Phones() != 0 {
		t.Error("the phone is still paired")
	}
}

func TestQR(t *testing.T) {
	for _, n := range []int{1, 14, 60, 106, 152, 153, 213} {
		c, err := qrCode(strings.Repeat("m", n))
		if err != nil || len(c) != len(c[0]) || (len(c)-17)%4 != 0 {
			t.Error(n, err)
		}
	}
	if _, err := qrCode(strings.Repeat("m", 214)); err == nil {
		t.Error("too long must fail")
	}
	if p := os.Getenv("QR_OUT"); p != "" { // read back with another program
		for _, n := range []int{10, 40, 60, 80, 100, 120, 140, 175, 205} {
			text := strings.Repeat("mediabox://pair?h=10.0.0.1~x_-", 8)[:n]
			c, _ := qrCode(text)
			var b strings.Builder
			fmt.Fprintf(&b, "P1\n%d %d\n", (len(c)+8)*6, (len(c)+8)*6)
			for y := 0; y < (len(c)+8)*6; y++ {
				for x := 0; x < (len(c)+8)*6; x++ {
					r, k := y/6-4, x/6-4
					if r >= 0 && k >= 0 && r < len(c) && k < len(c) && c[r][k] {
						b.WriteString("1 ")
					} else {
						b.WriteString("0 ")
					}
				}
				b.WriteString("\n")
			}
			os.WriteFile(fmt.Sprintf("%s/%d.pbm", p, n), []byte(b.String()), 0o644)
		}
	}
}
