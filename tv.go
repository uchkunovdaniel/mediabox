package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Wi-Fi, sound and picture for the TV session, through the tools every desktop
// uses underneath: nmcli, pactl and xrandr.

/* ---------- Wi-Fi ---------- */

type network struct {
	Name   string `json:"name"`
	Signal int    `json:"signal"`
	Locked bool   `json:"locked"`
	Work   bool   `json:"work,omitempty"` // needs a user name too, as at a company or school
	Saved  bool   `json:"saved"`
	On     bool   `json:"on"`
}

type wifiState struct {
	State    string    `json:"state"` // "on", "off" or "none"
	Networks []network `json:"networks"`
}

// terse splits a line of nmcli -t, where ":" separates and "\" protects.
func terse(line string) []string {
	out, b := []string{}, strings.Builder{}
	for i := 0; i < len(line); i++ {
		switch {
		case line[i] == '\\' && i+1 < len(line):
			i++
			b.WriteByte(line[i])
		case line[i] == ':':
			out = append(out, b.String())
			b.Reset()
		default:
			b.WriteByte(line[i])
		}
	}
	return append(out, b.String())
}

func parseNetworks(list string, saved []string) []network {
	out := []network{}
	for _, line := range strings.Split(list, "\n") {
		f := terse(line)
		if len(f) != 4 || f[1] == "" { // an empty name is a hidden network
			continue
		}
		signal, _ := strconv.Atoi(f[2])
		n := network{Name: f[1], Signal: signal, Locked: f[3] != "" && f[3] != "--" && f[3] != "OWE", Work: strings.Contains(f[3], "802.1X"),
			Saved: slices.Contains(saved, f[1]), On: f[0] == "*"}
		if i := slices.IndexFunc(out, func(o network) bool { return o.Name == n.Name }); i >= 0 { // the same network from another box
			n.On, n.Signal = n.On || out[i].On, max(n.Signal, out[i].Signal)
			out[i] = n
			continue
		}
		out = append(out, n)
	}
	rank := func(n network) int {
		r := n.Signal
		if n.Saved {
			r += 200
		}
		if n.On {
			r += 1000
		}
		return -r
	}
	slices.SortStableFunc(out, func(a, b network) int { return rank(a) - rank(b) })
	return out[:min(len(out), 20)]
}

// savedWifi maps each saved Wi-Fi profile to its network's name.
func savedWifi() map[string]string {
	out := map[string]string{}
	list, _ := tool(10*time.Second, "", "nmcli", "-t", "-f", "UUID,TYPE", "connection", "show")
	for _, line := range strings.Split(list, "\n") {
		if id, kind, _ := strings.Cut(line, ":"); kind == "802-11-wireless" {
			if name, err := tool(5*time.Second, "", "nmcli", "-e", "no", "-g", "802-11-wireless.ssid", "connection", "show", id); err == nil {
				out[id] = strings.TrimSuffix(name, "\n")
			}
		}
	}
	return out
}

func wifi(scan bool) (wifiState, error) {
	devices, err := tool(10*time.Second, "", "nmcli", "-t", "-f", "TYPE", "device")
	if err != nil {
		return wifiState{}, errors.New("the network service isn't running")
	}
	if !slices.Contains(strings.Split(devices, "\n"), "wifi") {
		return wifiState{State: "none", Networks: []network{}}, nil
	}
	if radio, _ := tool(5*time.Second, "", "nmcli", "radio", "wifi"); strings.TrimSpace(radio) == "disabled" {
		return wifiState{State: "off", Networks: []network{}}, nil
	}
	again := "no"
	if scan {
		again = "yes"
	}
	list, err := tool(25*time.Second, "", "nmcli", "-t", "-f", "IN-USE,SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", again)
	if err != nil {
		return wifiState{}, errors.New("couldn't look for networks. Try again")
	}
	saved := []string{}
	for _, name := range savedWifi() {
		saved = append(saved, name)
	}
	return wifiState{State: "on", Networks: parseNetworks(list, saved)}, nil
}

func wifiOn() error {
	if _, err := tool(10*time.Second, "", "nmcli", "radio", "wifi", "on"); err != nil {
		return errors.New("Wi-Fi couldn't be turned on. The laptop may have a switch or key for it")
	}
	return nil
}

func joinWifi(name, password string) error {
	if name == "" || strings.ContainsAny(password, "\r\n\x00") {
		return errors.New("that password can't be used")
	}
	before := savedWifi()
	if password != "" { // the saved one was wrong, or nmcli would use it again
		for id, n := range before {
			if n == name {
				_, _ = tool(10*time.Second, "", "nmcli", "connection", "delete", id)
			}
		}
	}
	args := []string{"--wait", "45", "device", "wifi", "connect", name}
	if password != "" { // nmcli --ask would keep it out of the list of running programs, but doesn't always pass it on
		args = append(args, "password", password)
	}
	out, err := tool(60*time.Second, "", "nmcli", args...)
	if err == nil && !strings.Contains(out, "Error:") { // some versions fail without saying so in the exit code
		return nil
	}
	for id, n := range savedWifi() { // don't keep a profile that never worked
		if _, old := before[id]; !old && n == name {
			_, _ = tool(10*time.Second, "", "nmcli", "connection", "delete", id)
		}
	}
	why := out
	if err != nil {
		why += err.Error()
	}
	return wifiError(why)
}

var errPassword = errors.New("that password didn't work")

func wifiError(why string) error {
	switch {
	case strings.Contains(why, "Secrets were required"), strings.Contains(why, "property is invalid"), strings.Contains(why, "802-11-wireless-security.psk"):
		return errPassword
	case strings.Contains(why, "No network with SSID"), strings.Contains(why, "could not be found"):
		return errors.New("that network is out of reach")
	case strings.Contains(why, "not authorized"), strings.Contains(why, "Insufficient privileges"):
		return errors.New("this laptop only lets an administrator change Wi-Fi")
	case strings.Contains(why, "IP configuration could not be reserved"):
		return errors.New("the network didn't give this laptop an address")
	}
	return errors.New("couldn't connect. Try again")
}

/* ---------- Sound ---------- */

type output struct {
	ID   string `json:"id"` // "card profile" or "sink"
	Name string `json:"name"`
	On   bool   `json:"on"`
}

type soundState struct {
	Outputs []output `json:"outputs"`
	Volume  int      `json:"volume"`
	Muted   bool     `json:"muted"`
}

var (
	profileLine = regexp.MustCompile(`^\t\t(\S+): (.*) \(sinks: (\d+),.*?(?:, available: (\w+))?\)$`)
	portLine    = regexp.MustCompile(`^\t\t(.+?): (.*) \(.*\)$`)
	percent     = regexp.MustCompile(`(\d+)%`)
	hdmiNumber  = regexp.MustCompile(`hdmi-stereo-extra(\d+)|HDMI ?(\d+)`)
)

// parseOutputs lists the places sound can go. Most sound cards offer one at a time, as
// "profiles"; newer laptops and USB or Bluetooth speakers offer them side by side, as "sinks".
func parseOutputs(cards, sinks, current string) []output {
	out := []output{}
	covered := []string{} // cards whose profiles are listed
	var card, kind string
	var list []output
	var active string
	flush := func() {
		for i := range list {
			_, p, _ := strings.Cut(list[i].ID, " ")
			base, _, _ := strings.Cut(active, "+input")
			list[i].On = p == base && strings.Contains(current, card[strings.Index(card, ".")+1:])
		}
		if len(list) > 0 {
			covered = append(covered, card[strings.Index(card, ".")+1:])
		}
		out, list, active, kind = append(out, list...), nil, "", ""
	}
	for _, line := range strings.Split(cards, "\n") {
		if v, ok := strings.CutPrefix(line, "\tName: "); ok {
			if card != "" {
				flush()
			}
			card = v
			continue
		}
		if v, ok := strings.CutPrefix(line, "\tActive Profile: "); ok {
			active = v
			continue
		}
		if strings.HasPrefix(line, "\t") && !strings.HasPrefix(line, "\t\t") {
			kind = strings.TrimSpace(line)
			continue
		}
		m := profileLine.FindStringSubmatch(line)
		if kind != "Profiles:" || m == nil || m[4] == "no" || strings.Contains(m[1], "+input") {
			continue
		}
		if m[1] == "output:analog-stereo" || m[1] == "output:iec958-stereo" || strings.HasPrefix(m[1], "output:hdmi-stereo") {
			list = append(list, output{ID: card + " " + m[1], Name: outputName(m[1], m[2], card)})
		}
	}
	if card != "" {
		flush()
	}

	var name, description, port string
	ports, inPorts := map[string]string{}, false
	add := func() {
		if name == "" || name == "auto_null" || strings.Contains(ports[port], "not available") ||
			slices.ContainsFunc(covered, func(c string) bool { return strings.Contains(name, c) }) {
			return
		}
		out = append(out, output{ID: name, Name: outputName(name, description, name), On: name == current})
	}
	for _, line := range strings.Split(sinks, "\n") {
		if v, ok := strings.CutPrefix(line, "\tName: "); ok {
			add()
			name, description, port, ports, inPorts = v, "", "", map[string]string{}, false
		} else if v, ok := strings.CutPrefix(line, "\tDescription: "); ok {
			description = v
		} else if v, ok := strings.CutPrefix(line, "\tActive Port: "); ok {
			port, inPorts = v, false
		} else if strings.HasPrefix(line, "\tPorts:") {
			inPorts = true
		} else if inPorts && portLine.MatchString(line) {
			ports[portLine.FindStringSubmatch(line)[1]] = line
		}
	}
	add()
	for i := range out { // two alike would be a guess
		same := 1
		for j := range out[:i] {
			if out[j].Name == out[i].Name || strings.HasPrefix(out[j].Name, out[i].Name+" ") {
				same++
			}
		}
		if same > 1 {
			out[i].Name = fmt.Sprintf("%s %d", out[i].Name, same)
		}
	}
	return out
}

func outputName(id, description, card string) string {
	low := strings.ToLower(id + " " + description)
	switch {
	case strings.Contains(low, "hdmi") || strings.Contains(low, "displayport"):
		if m := hdmiNumber.FindStringSubmatch(id); m != nil && m[2] != "" && m[2] != "1" {
			return "TV (HDMI " + m[2] + ")"
		} else if m != nil && m[1] != "" {
			n, _ := strconv.Atoi(m[1])
			return fmt.Sprintf("TV (HDMI %d)", n+1)
		}
		return "TV (HDMI)"
	case strings.Contains(card, ".usb-") || strings.HasPrefix(card, "bluez"):
		if strings.HasPrefix(id, "output:") {
			return "USB Speaker"
		}
		return description
	case strings.Contains(low, "headphone"):
		return "Headphones"
	case strings.Contains(low, "speaker"), strings.Contains(id, "analog-stereo"):
		return "Laptop Speakers"
	case strings.Contains(low, "iec958"):
		return "Digital Output"
	}
	return description
}

func sound() (soundState, error) {
	cards, err := tool(5*time.Second, "", "pactl", "list", "cards")
	if err != nil {
		return soundState{}, errors.New("the sound system isn't running")
	}
	sinks, _ := tool(5*time.Second, "", "pactl", "list", "sinks")
	current, _ := tool(5*time.Second, "", "pactl", "get-default-sink")
	s := soundState{Outputs: parseOutputs(cards, sinks, strings.TrimSpace(current))}
	level, _ := tool(5*time.Second, "", "pactl", "get-sink-volume", "@DEFAULT_SINK@")
	if m := percent.FindStringSubmatch(level); m != nil {
		s.Volume, _ = strconv.Atoi(m[1])
	}
	mute, _ := tool(5*time.Second, "", "pactl", "get-sink-mute", "@DEFAULT_SINK@")
	s.Muted = strings.Contains(mute, "yes")
	return s, nil
}

func (s *Server) chooseSound(id string) error {
	now, err := sound()
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(now.Outputs, func(o output) bool { return o.ID == id }) {
		return errors.New("that output isn't connected any more")
	}
	failed := errors.New("the sound couldn't be switched")
	card, profile, isProfile := strings.Cut(id, " ")
	if !isProfile {
		if _, err := tool(5*time.Second, "", "pactl", "set-default-sink", id); err != nil {
			return failed
		}
		return keepTV(s.dir, "sound", id)
	}
	if _, err := tool(5*time.Second, "", "pactl", "set-card-profile", card, profile); err != nil {
		return failed
	}
	// The card's output has a new name now. Make it the one that is used.
	device := card[strings.Index(card, ".")+1:]
	for range 10 {
		list, _ := tool(5*time.Second, "", "pactl", "list", "short", "sinks")
		for _, line := range strings.Split(list, "\n") {
			if f := strings.Split(line, "\t"); len(f) > 1 && strings.Contains(f[1], device) {
				_, _ = tool(5*time.Second, "", "pactl", "set-default-sink", f[1])
				return keepTV(s.dir, "sound", id)
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return failed
}

func setVolume(v int) error {
	v = max(0, min(100, v))
	if _, err := tool(5*time.Second, "", "pactl", "set-sink-volume", "@DEFAULT_SINK@", strconv.Itoa(v)+"%"); err != nil {
		return errors.New("the volume couldn't be changed")
	}
	if v > 0 {
		_, _ = tool(5*time.Second, "", "pactl", "set-sink-mute", "@DEFAULT_SINK@", "0")
	}
	return nil
}

/* ---------- Picture ---------- */

type pictureState struct {
	Screen string   `json:"screen"`
	Size   string   `json:"size"`
	Sizes  []string `json:"sizes"`
	Laptop string   `json:"laptop,omitempty"` // "on" or "off" for the laptop's own screen beside a TV
}

var (
	modeLine   = regexp.MustCompile(`^\s+(\d+)x(\d+)\s+(.*)$`)
	laptopLine = regexp.MustCompile(`(?m)^(?:eDP|LVDS|DSI)\S* connected (?:primary )?(\d+x\d+\+)?`)
	tvLine     = regexp.MustCompile(`(?m)^(\S+) connected`)
	screenLine = regexp.MustCompile(`^(\S+) connected (primary )?(\d+x\d+\+)?`)
)

// parsePicture reads xrandr: the screen in use, its size, and other sizes of the same shape.
func parsePicture(q string) pictureState {
	type mode struct{ w, h int }
	var p pictureState
	var modes []mode
	var native mode
	best, score := p, 0
	flush := func(rank int) {
		if rank <= score {
			return
		}
		p.Sizes = []string{}
		for _, m := range modes {
			// Within 3% of the screen's own shape, so nothing looks stretched, and big enough to read.
			if m.h >= 720 && native.h > 0 && abs(m.w*native.h-native.w*m.h)*100 <= 3*native.w*m.h {
				p.Sizes = append(p.Sizes, fmt.Sprintf("%dx%d", m.w, m.h))
			}
		}
		if p.Size != "" && !slices.Contains(p.Sizes, p.Size) {
			p.Sizes = append([]string{p.Size}, p.Sizes...)
		}
		p.Sizes = p.Sizes[:min(len(p.Sizes), 6)]
		best, score = p, rank
	}
	rank := 0
	for _, line := range strings.Split(q, "\n") {
		if m := modeLine.FindStringSubmatch(line); m != nil && rank > 0 {
			w, _ := strconv.Atoi(m[1])
			h, _ := strconv.Atoi(m[2])
			if !slices.Contains(modes, mode{w, h}) {
				modes = append(modes, mode{w, h})
			}
			if strings.Contains(m[3], "*") {
				p.Size = m[1] + "x" + m[2]
			}
			if strings.Contains(m[3], "+") || native.w == 0 {
				native = mode{w, h}
			}
			continue
		}
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		flush(rank)
		p, modes, native, rank = pictureState{}, nil, mode{}, 0
		if m := screenLine.FindStringSubmatch(line); m != nil && m[3] != "" { // connected and showing something
			p.Screen, rank = m[1], 1
			if m[2] != "" {
				rank = 2
			}
		}
	}
	flush(rank)
	return best
}

// laptopScreen says if the laptop's own screen is on, or "" when there's no TV beside it to choose for.
func laptopScreen(q string) string {
	m := laptopLine.FindStringSubmatch(q)
	if m == nil || len(tvLine.FindAllString(q, -1)) < 2 {
		return ""
	}
	if m[1] == "" {
		return "off"
	}
	return "on"
}

// tvSetup is the script that lays out the screens.
func tvSetup(args ...string) error {
	dir := os.Getenv("MEDIABOX_LIB")
	if dir == "" {
		dir = "/usr/local/lib/mediabox"
	}
	_, err := tool(15*time.Second, "", filepath.Join(dir, "tv-setup"), args...)
	return err
}

func setLaptop(dir, to string) error {
	if to != "on" && to != "off" {
		return errors.New("choose on or off")
	}
	if err := keepTV(dir, "laptop", to); err != nil {
		return err
	}
	if tvSetup("screens") != nil {
		return errors.New("the laptop screen couldn't be changed")
	}
	return nil
}

func abs(n int) int { return max(n, -n) }

func picture() (pictureState, error) {
	q, err := tool(5*time.Second, "", "xrandr", "--query")
	p := parsePicture(q)
	p.Laptop = laptopScreen(q)
	if err != nil || p.Screen == "" {
		return p, errors.New("the screen's sizes can't be read")
	}
	return p, nil
}

// trial is a new picture size that goes back by itself unless someone could see to keep it.
type trial struct {
	mu    sync.Mutex
	timer *time.Timer

	screen, before, size, laptop string
}

const trialTime = 15 * time.Second

func setPicture(screen, size, laptop string) error {
	var err error
	if laptop == "on" { // it has to be fitted to the new size too
		err = tvSetup("screens", screen, size)
	} else {
		_, err = tool(10*time.Second, "", "xrandr", "--output", screen, "--mode", size)
	}
	if err != nil {
		return errors.New("the TV didn't accept that size")
	}
	return nil
}

func (t *trial) try(size string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer != nil {
		return errors.New("first keep or undo the size you just chose")
	}
	p, err := picture()
	if err != nil {
		return err
	}
	if !slices.Contains(p.Sizes, size) {
		return errors.New("the TV doesn't offer that size")
	}
	if err := setPicture(p.Screen, size, p.Laptop); err != nil {
		return err
	}
	t.screen, t.before, t.size, t.laptop = p.Screen, p.Size, size, p.Laptop
	t.timer = time.AfterFunc(trialTime, func() { _ = t.undo() })
	return nil
}

func (t *trial) keep(dir string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer == nil || !t.timer.Stop() {
		return errors.New("too late, the old size is back")
	}
	t.timer = nil
	return keepTV(dir, "picture", t.screen+" "+t.size)
}

func (t *trial) undo() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.timer == nil {
		return nil
	}
	t.timer.Stop()
	t.timer = nil
	return setPicture(t.screen, t.before, t.laptop)
}

/* ---------- Remembering ---------- */

var tvFile sync.Mutex

// keepTV saves a choice in tv.conf, which linux/tv-setup reads at the next start.
func keepTV(dir, key, value string) error {
	tvFile.Lock()
	defer tvFile.Unlock()
	path := filepath.Join(dir, "tv.conf")
	b, _ := os.ReadFile(path)
	out := ""
	for _, line := range strings.Split(string(b), "\n") {
		if line != "" && !strings.HasPrefix(line, key+" ") {
			out += line + "\n"
		}
	}
	return os.WriteFile(path, []byte(out+key+" "+value+"\n"), 0o600)
}
