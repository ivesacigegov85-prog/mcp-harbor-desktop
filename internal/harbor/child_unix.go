//go:build !windows

package harbor

import (
	"os/exec"
	"syscall"
)

func configureChild(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

func trackTree(cmd *exec.Cmd) func() {
	id := cmd.Process.Pid
	return func() {
		if id > 1 {
			_ = syscall.Kill(-id, syscall.SIGKILL)
		}
	}
}
