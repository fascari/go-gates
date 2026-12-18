//go:build unix

package gates

import (
	"os/exec"
	"syscall"
)

// A project check may start processes of its own, which would outlive go-gates unless the group dies.
func inOwnGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
	cmd.Cancel = func() error {
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}
}
