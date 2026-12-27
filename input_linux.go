package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

// A virtual keyboard and mouse made with /dev/uinput, which works on X11 and
// Wayland alike. install.sh lets the signed-in user open it.
type uinput struct {
	mu sync.Mutex
	f  *os.File
}

var linuxKeys = map[string]uint16{"up": 103, "down": 108, "left": 105, "right": 106, "enter": 28, "back": 158,
	"play": 57, "fullscreen": 33, "delete": 14, "tab": 15, "volup": 115, "voldown": 114, "mute": 113}

const (
	evSyn, evKey, evRel                     = 0, 1, 2
	relX, relY, relHWheel, relWheel         = 0, 1, 6, 8
	btnLeft, btnRight, keyShift             = 0x110, 0x111, 42
	uiSetEv, uiSetKey, uiSetRel             = 0x40045564, 0x40045565, 0x40045566
	uiCreate                        uintptr = 0x5501
)

func openInput() (input, error) {
	f, err := os.OpenFile("/dev/uinput", os.O_WRONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	ctl := func(req, v uintptr) {
		if err == nil {
			if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), req, v); e != 0 {
				err = e
			}
		}
	}
	ctl(uiSetEv, evKey)
	ctl(uiSetEv, evRel)
	for k := uintptr(1); k < 128; k++ { // a full keyboard, so desktops treat it as one
		ctl(uiSetKey, k)
	}
	for _, k := range []uintptr{uintptr(linuxKeys["back"]), btnLeft, btnRight} {
		ctl(uiSetKey, k)
	}
	for _, a := range []uintptr{relX, relY, relHWheel, relWheel} {
		ctl(uiSetRel, a)
	}
	if err == nil {
		dev := make([]byte, 80+8+4+4*64*4) // struct uinput_user_dev
		copy(dev, "Media Box phone remote")
		binary.NativeEndian.PutUint16(dev[80:], 6) // BUS_VIRTUAL
		_, err = f.Write(dev)
	}
	ctl(uiCreate, 0)
	if err != nil {
		f.Close()
		return nil, fmt.Errorf("uinput: %w", err)
	}
	return &uinput{f: f}, nil
}

type event struct {
	kind, code uint16
	value      int32
}

func (u *uinput) send(evs ...event) error {
	var b bytes.Buffer
	for _, e := range append(evs, event{evSyn, 0, 0}) {
		_ = binary.Write(&b, binary.NativeEndian, struct {
			sec, usec  int64
			kind, code uint16
			value      int32
		}{0, 0, e.kind, e.code, e.value})
	}
	_, err := u.f.Write(b.Bytes())
	return err
}

func (u *uinput) tap(code uint16, shift bool) error {
	if shift {
		_ = u.send(event{evKey, keyShift, 1})
		defer u.send(event{evKey, keyShift, 0})
	}
	if err := u.send(event{evKey, code, 1}); err != nil {
		return err
	}
	time.Sleep(4 * time.Millisecond)
	return u.send(event{evKey, code, 0})
}

func (u *uinput) Key(name string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.tap(linuxKeys[name], false)
}

func (u *uinput) Move(dx, dy int) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.send(event{evRel, relX, int32(dx)}, event{evRel, relY, int32(dy)})
}

func (u *uinput) Scroll(dx, dy int) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.send(event{evRel, relHWheel, int32(dx)}, event{evRel, relWheel, int32(-dy)})
}

func (u *uinput) Click(right bool) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if right {
		return u.tap(btnRight, false)
	}
	return u.tap(btnLeft, false)
}

const plain, shifted = "\x00\x001234567890-=\x00\x00qwertyuiop[]\x00\x00asdfghjkl;'`\x00\\zxcvbnm,./", "\x00\x00!@#$%^&*()_+\x00\x00QWERTYUIOP{}\x00\x00ASDFGHJKL:\"~\x00|ZXCVBNM<>?"

// typingParts puts every letter outside ASCII on its own. xdotool borrows a spare
// key for a letter the keyboard lacks, and the browser needs a moment to notice
// before the same key is borrowed again.
func typingParts(s string) (parts []string) {
	start := 0
	for i, c := range s {
		if c >= utf8.RuneSelf {
			if i > start {
				parts = append(parts, s[start:i])
			}
			parts = append(parts, string(c))
			start = i + utf8.RuneLen(c)
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}

// Text uses xdotool on X11, which can type any letter whatever the keyboard
// layout. Wayland has no such thing, so there it presses US keyboard keys.
func (u *uinput) Text(s string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if os.Getenv("DISPLAY") != "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		if p, err := exec.LookPath("xdotool"); err == nil {
			ctx, stop := context.WithTimeout(context.Background(), 60*time.Second)
			defer stop()
			for _, part := range typingParts(s) {
				c := exec.CommandContext(ctx, p, "type", "--clearmodifiers", "--delay", "12", "--file", "-")
				c.Stdin = strings.NewReader(part) // not an argument: other users can read those
				if err := c.Run(); err != nil {
					return err
				}
				if part[0] >= utf8.RuneSelf {
					time.Sleep(120 * time.Millisecond)
				}
			}
			return nil
		}
	}
	type press struct {
		code  uint16
		shift bool
	}
	var keys []press
	for _, c := range s {
		if c == ' ' {
			keys = append(keys, press{57, false})
		} else if i := strings.IndexRune(plain, c); i > 0 {
			keys = append(keys, press{uint16(i), false})
		} else if i := strings.IndexRune(shifted, c); i > 0 {
			keys = append(keys, press{uint16(i), true})
		} else {
			return fmt.Errorf("%q can't be typed on this desktop", c)
		}
	}
	for _, k := range keys {
		if err := u.tap(k.code, k.shift); err != nil {
			return err
		}
		time.Sleep(6 * time.Millisecond)
	}
	return nil
}
