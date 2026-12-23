//go:build integration && unix

package clitest

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	binary string
)

type (
	Command struct {
		Args  []string
		Env   []string
		Stdin string
	}

	Result struct {
		Stdout string
		Stderr string
		Exit   int
	}
)

// Main builds go-gates once for the tests of a package, and returns the exit code for TestMain.
func Main(m *testing.M) int {
	dir, err := os.MkdirTemp("", "clitest.*")
	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()
	binary = filepath.Join(dir, "go-gates")
	build := exec.CommandContext(context.Background(), "go", "build", "-o", binary, "github.com/fascari/go-gates/cmd/go-gates")
	if out, err := build.CombinedOutput(); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "building go-gates: %v\n%s", err, out)
		return 1
	}
	return m.Run()
}

func Run(t *testing.T, in Command) Result {
	t.Helper()
	cmd := Prepare(t, in)
	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if _, exited := errors.AsType[*exec.ExitError](err); !exited {
		require.NoError(t, err)
	}
	return Result{
		Stdout: stdout.String(),
		Stderr: stderr.String(),
		Exit:   cmd.ProcessState.ExitCode(),
	}
}

// Prepare returns the command without starting it, for a test that signals the process.
func Prepare(t *testing.T, in Command) *exec.Cmd {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), binary, in.Args...)
	cmd.Env = slices.Concat(os.Environ(), isolation(t), in.Env)
	cmd.Stdin = strings.NewReader(in.Stdin)
	return cmd
}

// WithoutGolangci leaves on PATH only the tools the gates need, since golangci-lint may share a directory with go.
func WithoutGolangci(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"go", "gofmt", "git", "bash"} {
		path, err := exec.LookPath(name)
		require.NoError(t, err)
		require.NoError(t, os.Symlink(path, filepath.Join(dir, name)))
	}
	return "PATH=" + strings.Join([]string{dir, "/usr/bin", "/bin"}, string(os.PathListSeparator))
}

func GoEnv(t *testing.T, name string) string {
	t.Helper()
	out, err := exec.CommandContext(t.Context(), "go", "env", name).Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(out))
}

// isolation hides what the machine or an enclosing go-gates run would change in the result.
func isolation(t *testing.T) []string {
	t.Helper()
	return []string{
		"AGENT_SKILLS_CONFIG_DIR=" + t.TempDir(),
		"GIT_CONFIG_GLOBAL=" + os.DevNull,
		"GIT_CONFIG_NOSYSTEM=1",
		"GOFLAGS=",
		"GOROOT=",
		"GO_GATES_NESTED=",
		"TMPDIR=" + t.TempDir(),
	}
}
