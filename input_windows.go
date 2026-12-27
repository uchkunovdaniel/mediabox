package main

import (
	"syscall"
	"unicode/utf16"
	"unsafe"
)

type sendInput struct{ call *syscall.LazyProc }

// winInput is the Win32 INPUT struct on 64-bit Windows, for mouse or keyboard.
type winInput struct {
	kind uint32
	_    uint32
	data [32]byte
}

type winMouse struct {
	dx, dy      int32
	data, flags uint32
	time        uint32
	extra       uintptr
}

type winKey struct {
	vk, scan    uint16
	flags, time uint32
	extra       uintptr
}

var windowsKeys = map[string]uint16{"up": 0x26, "down": 0x28, "left": 0x25, "right": 0x27, "enter": 0x0D, "back": 0xA6,
	"play": 0x20, "fullscreen": 'F', "delete": 0x08, "tab": 0x09, "volup": 0xAF, "voldown": 0xAE, "mute": 0xAD}

func openInput() (input, error) {
	p := syscall.NewLazyDLL("user32.dll").NewProc("SendInput")
	return sendInput{p}, p.Find()
}

func mouse(dx, dy int, data int32, flags uint32) winInput {
	i := winInput{kind: 0}
	*(*winMouse)(unsafe.Pointer(&i.data)) = winMouse{dx: int32(dx), dy: int32(dy), data: uint32(data), flags: flags}
	return i
}

func key(vk, scan uint16, flags uint32) winInput {
	i := winInput{kind: 1}
	*(*winKey)(unsafe.Pointer(&i.data)) = winKey{vk: vk, scan: scan, flags: flags}
	return i
}

func (s sendInput) send(in ...winInput) error {
	if len(in) == 0 {
		return nil
	}
	n, _, err := s.call.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
	if int(n) != len(in) {
		return err
	}
	return nil
}

func (s sendInput) Key(name string) error {
	var ext uint32
	switch name {
	case "up", "down", "left", "right", "back", "volup", "voldown", "mute":
		ext = 1 // KEYEVENTF_EXTENDEDKEY
	}
	vk := windowsKeys[name]
	return s.send(key(vk, 0, ext), key(vk, 0, ext|2))
}

func (s sendInput) Text(t string) error {
	var in []winInput
	for _, u := range utf16.Encode([]rune(t)) {
		in = append(in, key(0, u, 4), key(0, u, 4|2)) // KEYEVENTF_UNICODE
	}
	return s.send(in...)
}

func (s sendInput) Move(dx, dy int) error { return s.send(mouse(dx, dy, 0, 1)) }

func (s sendInput) Scroll(dx, dy int) error {
	return s.send(mouse(0, 0, int32(-dy*120), 0x0800), mouse(0, 0, int32(dx*120), 0x1000))
}

func (s sendInput) Click(right bool) error {
	if right {
		return s.send(mouse(0, 0, 0, 8), mouse(0, 0, 0, 16))
	}
	return s.send(mouse(0, 0, 0, 2), mouse(0, 0, 0, 4))
}
