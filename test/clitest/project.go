//go:build integration && unix

package clitest

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	Project struct {
		Root string
	}
)

// Copy starts a project from testdata/<fixture> of the package that runs the test.
func Copy(t *testing.T, fixture string) Project {
	t.Helper()
	p := Project{
		Root: t.TempDir(),
	}
	p.Overlay(t, fixture)
	return p
}

// Changed commits testdata/<fixture>/before and leaves testdata/<fixture>/after as the uncommitted change.
func Changed(t *testing.T, fixture string) Project {
	t.Helper()
	p := Copy(t, filepath.Join(fixture, "before"))
	p.Git(t, "init", "-q", "-b", "main")
	p.Git(t, "remote", "add", "origin", "git@example.com:acme/widgets.git")
	p.Commit(t)
	p.Overlay(t, filepath.Join(fixture, "after"))
	return p
}

// RecordedConfig installs testdata/repoconfig/<name> as the config of the origin of Changed.
func RecordedConfig(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	text, err := os.ReadFile(filepath.Join("testdata", "repoconfig", name))
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Join(dir, "repos"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "repos", "acme-widgets.md"), text, 0o600))
	return "AGENT_SKILLS_CONFIG_DIR=" + dir
}

func (p Project) Commit(t *testing.T) {
	t.Helper()
	p.Git(t, "add", "-A")
	p.Git(t, "commit", "-q", "-m", "change")
}

func (p Project) Git(t *testing.T, args ...string) {
	t.Helper()
	identity := []string{"-c", "user.name=test", "-c", "user.email=test@example.com"}
	cmd := exec.CommandContext(t.Context(), "git", slices.Concat(identity, args)...)
	cmd.Dir = p.Root
	cmd.Env = slices.Concat(os.Environ(), isolation(t))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

// Overlay copies testdata/<fixture> over the project. os.CopyFS refuses to replace a file.
func (p Project) Overlay(t *testing.T, fixture string) {
	t.Helper()
	source := filepath.Join("testdata", fixture)
	out, err := exec.CommandContext(t.Context(), "cp", "-R", source+"/.", p.Root).CombinedOutput()
	require.NoError(t, err, string(out))
}

func (p Project) Snapshot(t *testing.T) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(p.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		files[path] = string(content)
		return err
	})
	require.NoError(t, err)
	return files
}
