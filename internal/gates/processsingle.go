//go:build !unix

package gates

import (
	"os/exec"
)

func inOwnGroup(*exec.Cmd) {}
