package main

import (
	"encoding/binary"
	"os"
	"regexp"
	"slices"
	"testing"
	"time"
)

// Needs permission to use /dev/uinput; run it as root on a real machine.
func TestUinput(t *testing.T) {
	dev, err := openInput()
	if err != nil {
		t.Skip(err)
	}
	time.Sleep(300 * time.Millisecond)
	list, _ := os.ReadFile("/proc/bus/input/devices")
	m := regexp.MustCompile(`(?s)Media Box phone remote.*?Handlers=[^\n]*(event\d+)`).FindSubmatch(list)
	if m == nil {
		t.Fatalf("the device did not appear:\n%s", list)
	}
	f, err := os.Open("/dev/input/" + string(m[1]))
	if err != nil {
		t.Skip(err)
	}
	defer f.Close()
	t.Setenv("DISPLAY", "")
	for _, err := range []error{dev.Key("volup"), dev.Move(7, -3), dev.Scroll(0, 2), dev.Click(false), dev.Text("a?")} {
		if err != nil {
			t.Error(err)
		}
	}
	if dev.Text("č") == nil {
		t.Error("a letter that isn't on the keyboard must be reported, not skipped")
	}
	got := make(chan []event, 1)
	go func() {
		var evs []event
		for len(evs) < 15 {
			b := make([]byte, 24)
			if _, err := f.Read(b); err != nil {
				break
			}
			e := event{binary.NativeEndian.Uint16(b[16:]), binary.NativeEndian.Uint16(b[18:]), int32(binary.NativeEndian.Uint32(b[20:]))}
			if e.kind == evKey || e.kind == evRel && e.code <= relWheel {
				evs = append(evs, e)
			}
		}
		got <- evs
	}()
	want := []event{{1, 115, 1}, {1, 115, 0}, {2, 0, 7}, {2, 1, -3}, {2, 8, -2}, {1, btnLeft, 1}, {1, btnLeft, 0},
		{1, 30, 1}, {1, 30, 0}, {1, 42, 1}, {1, 53, 1}, {1, 53, 0}, {1, 42, 0}}
	select {
	case evs := <-got:
		t.Error("more events than sent:", evs)
	case <-time.After(700 * time.Millisecond):
	}
	_ = dev.Key("mute") // two more, so the reader finishes
	select {
	case evs := <-got:
		if !slices.Equal(evs[:len(want)], want) {
			t.Errorf("got  %v\nwant %v", evs, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("events are missing")
	}
}

// TestTypeX11 types into whichever window is in front. TYPE_X11 is the text.
func TestTypeX11(t *testing.T) {
	s := os.Getenv("TYPE_X11")
	if s == "" {
		t.Skip("set TYPE_X11")
	}
	if err := (&uinput{}).Text(s); err != nil {
		t.Fatal(err)
	}
}
