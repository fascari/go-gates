package gates

import (
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"time"
)

const (
	flagModMod      = "-mod=mod"
	flagModReadonly = "-mod=readonly"
	waitDelay       = 5 * time.Second
)

func (c *checker) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: runs the commands the project's recorded config names
	cmd.Dir = c.root
	cmd.Env = childEnv(os.Environ())
	cmd.WaitDelay = waitDelay
	inOwnGroup(cmd)
	return cmd
}

func (c *checker) capture(ctx context.Context, name string, args ...string) (string, error) {
	out, err := c.command(ctx, name, args...).CombinedOutput()
	return strings.TrimRight(string(out), "\n"), err
}

// -mod=mod lets go commands rewrite the analyzed project's go.mod and go.sum.
func childEnv(environ []string) []string {
	const prefix = "GOFLAGS="
	env := make([]string, 0, len(environ))
	for _, entry := range environ {
		flags, isGoFlags := strings.CutPrefix(entry, prefix)
		if !isGoFlags {
			env = append(env, entry)
			continue
		}
		fields := strings.Fields(flags)
		kept := slices.DeleteFunc(slices.Clone(fields), isModMod)
		if len(kept) != len(fields) {
			kept = append(kept, flagModReadonly)
		}
		env = append(env, prefix+strings.Join(kept, " "))
	}
	return env
}

func isModMod(flag string) bool {
	return flag == flagModMod
}

func withError(output string, err error) string {
	if output == "" {
		return err.Error()
	}
	return output
}
