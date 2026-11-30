//go:build windows

package shell

import "os/exec"

// Windows has no process groups here: the shell executor is best-effort and only kills the shell itself.
func setProcessGroup(*exec.Cmd) {}

func signalGroup(cmd *exec.Cmd, _ bool) {
	if cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
