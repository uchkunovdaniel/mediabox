package main

import (
	"fmt"
	"log"
	"os/exec"
	"runtime"
	"strconv"
	"syscall"
	"unsafe"
)

const createNoWindow = 0x08000000

func hidden(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: createNoWindow}
	return c
}

func ownGroup(*exec.Cmd) {}

func askToQuit(cmd *exec.Cmd, _ bool) {
	_ = hidden("taskkill", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
}

func forceQuit(cmd *exec.Cmd) {
	_ = hidden("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	_ = cmd.Process.Kill()
}

func canSleep() bool { return true }

func power(action string) error {
	switch action {
	case "sleep":
		r, _, err := syscall.NewLazyDLL("powrprof.dll").NewProc("SetSuspendState").Call(0, 0, 0)
		if r == 0 {
			return fmt.Errorf("could not sleep: %v", err)
		}
		return nil
	case "restart":
		return hidden("shutdown", "/r", "/t", "0").Run()
	case "shutdown":
		return hidden("shutdown", "/s", "/t", "0").Run()
	}
	return fmt.Errorf("unknown action %q", action)
}

type winMsg struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	x, y           int32
	private        uint32
}

// watchHomeKey registers F9, Ctrl+Alt+H and the remote's Home button system-wide.
func watchHomeKey(home func()) {
	go func() {
		runtime.LockOSThread()
		user32 := syscall.NewLazyDLL("user32.dll")
		register := user32.NewProc("RegisterHotKey")
		getMessage := user32.NewProc("GetMessageW")
		const alt, ctrl, noRepeat, wmHotkey = 0x1, 0x2, 0x4000, 0x0312
		for i, k := range [][2]uintptr{{noRepeat, 0x78}, {alt | ctrl | noRepeat, 'H'}, {noRepeat, 0xAC}} {
			if r, _, err := register.Call(0, uintptr(i+1), k[0], k[1]); r == 0 {
				log.Printf("home key %d unavailable: %v", i+1, err)
			}
		}
		var m winMsg
		for {
			r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(r) <= 0 {
				return
			}
			if m.message == wmHotkey {
				go home()
			}
		}
	}()
}
