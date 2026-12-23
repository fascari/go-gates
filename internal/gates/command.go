package gates

import (
	"cmp"
	"context"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	modModValue     = "mod=mod"
	flagModReadonly = "-mod=readonly"
	integrationTag  = "integration"
	waitDelay       = 5 * time.Second
)

func (c *checker) command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.resolve(name), args...) //nolint:gosec // G204: runs what the project's config names
	cmd.Dir = c.root
	cmd.Env = c.env
	cmd.WaitDelay = waitDelay
	inOwnGroup(cmd)
	return cmd
}

func (c *checker) resolve(name string) string {
	dirs := filepath.SplitList(envValue(c.env, "PATH"))
	return cmp.Or(findIn(dirs, name), name)
}

func (c *checker) capture(ctx context.Context, name string, args ...string) (string, error) {
	out, err := c.command(ctx, name, args...).CombinedOutput()
	text := strings.TrimRight(string(out), "\n")
	return text, explainMissing(name, text, err)
}

// -mod=mod would let go commands rewrite the analyzed project's go.mod and go.sum.
// GOFLAGS set with go env -w lives in a file, not in the environment, so the effective value comes from go env.
func childEnv(environ []string, goflags string) []string {
	env := slices.DeleteFunc(slices.Clone(environ), func(entry string) bool {
		return strings.HasPrefix(entry, "GOFLAGS=")
	})
	fields := strings.Fields(goflags)
	kept := slices.DeleteFunc(slices.Clone(fields), isModMod)
	if len(kept) != len(fields) {
		kept = append(kept, flagModReadonly)
	}
	return append(env, "GOFLAGS="+strings.Join(kept, " "))
}

func (c *checker) prepareEnv(ctx context.Context) {
	c.env = append(childEnv(c.env, c.effectiveGoFlags(ctx)), nestedEnv+"="+nestedOn)
}

func (c *checker) effectiveGoFlags(ctx context.Context) string {
	cmd := c.command(ctx, "go", "env", "GOFLAGS")
	cmd.Env = slices.Concat(cmd.Env, []string{"GOTOOLCHAIN=local"})
	out, err := cmd.Output()
	if err != nil {
		return envValue(c.env, "GOFLAGS")
	}
	return strings.TrimSpace(string(out))
}

// buildTags makes every gate that only reads the code read the integration files too, whatever the tests run.
// A -tags flag replaces the tags of GOFLAGS, so those are repeated.
func (c *checker) buildTags() string {
	tags := []string{integrationTag}
	fields := strings.FieldsSeq(envValue(c.env, "GOFLAGS"))
	for field := range fields {
		if own, found := strings.CutPrefix(strings.TrimLeft(field, "-"), "tags="); found {
			tags = append(tags, own)
		}
	}
	return strings.Join(tags, ",")
}

func (c *checker) tagFlags() []string {
	return []string{"-tags", c.buildTags()}
}

func (c *checker) testTagFlags() []string {
	if !c.opts.integration {
		return nil
	}
	return c.tagFlags()
}

func isModMod(flag string) bool {
	return strings.TrimLeft(flag, "-") == modModValue
}

func exitedWith(err error, code int) bool {
	exit, isExit := errors.AsType[*exec.ExitError](err)
	return isExit && exit.ExitCode() == code
}

func exited(err error) bool {
	_, isExit := errors.AsType[*exec.ExitError](err)
	return isExit
}

func withError(output string, err error) string {
	if _, isMissing := errors.AsType[missingToolError](err); isMissing || output == "" {
		return err.Error()
	}
	return output
}
