//go:build !windows

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"syscall"
)

func ownGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func askToQuit(cmd *exec.Cmd, group bool) {
	pid := cmd.Process.Pid
	if group {
		pid = -pid
	}
	_ = syscall.Kill(pid, syscall.SIGTERM)
}

func forceQuit(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

// install.sh --stay-awake writes this file, which stops systemd from ever sleeping.
var stayAwakeFile = "/etc/systemd/sleep.conf.d/60-mediabox.conf"

func canSleep() bool {
	_, err := os.Stat(stayAwakeFile)
	return err != nil
}

func power(action string) error {
	verb := map[string]string{"sleep": "suspend", "restart": "reboot", "shutdown": "poweroff"}[action]
	if verb == "" {
		return fmt.Errorf("unknown action %q", action)
	}
	if runtime.GOOS != "linux" {
		return fmt.Errorf("%s only works on the media box itself", action)
	}
	if action == "sleep" && !canSleep() {
		return errors.New("sleep is turned off on this laptop")
	}
	if out, err := exec.Command("systemctl", verb).CombinedOutput(); err != nil {
		return fmt.Errorf("could not %s: %s", action, out)
	}
	return nil
}

// On Linux the window manager owns the Home button (see linux/rc.xml).
func watchHomeKey(func()) {}
