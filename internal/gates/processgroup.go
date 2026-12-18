//go:build unix

package gates

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
	"time"
)

const (
	groupPollInterval = 50 * time.Millisecond
)

// A project check may start processes of its own, which would outlive go-gates unless the group dies.
// SIGTERM goes first so that a check that starts containers can remove them before SIGKILL ends the group.
func inOwnGroup(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setpgid: true,
	}
	cmd.Cancel = func() error {
		group := -cmd.Process.Pid
		if err := syscall.Kill(group, syscall.SIGTERM); err != nil {
			if errors.Is(err, syscall.ESRCH) {
				return os.ErrProcessDone
			}
			return err
		}
		deadline := time.Now().Add(waitDelay)
		for time.Now().Before(deadline) && syscall.Kill(group, 0) == nil {
			time.Sleep(groupPollInterval)
		}
		_ = syscall.Kill(group, syscall.SIGKILL)
		return nil
	}
}
