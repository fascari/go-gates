//go:build integration

package main

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

type (
	project struct {
		binary string
		root   string
	}
)

func TestCheck_ShouldGradeEachFixture(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		args       []string
		wantExit   int
		wantOutput []string
	}{
		{
			name:     "should pass when the project is clean",
			fixture:  "clean",
			wantExit: 0,
			wantOutput: []string{
				"PASS     format (gofmt)",
				"PASS     vet",
				"PASS     style rules (0 hard, 0 warn, 2 file(s) checked)",
			},
		},
		{
			name:     "should fail when the script rules find hard violations",
			fixture:  "violations",
			wantExit: 1,
			wantOutput: []string{
				"FAIL     style rules (5 hard, 8 warn, 6 file(s) checked)",
				"HARD  S2   export_test.go",
				"HARD  S3   rules_test.go:23",
				"HARD  S6   rules_test.go:20",
				"HARD  S13  lib.go:18",
				"HARD  S17  rules_test.go:20",
			},
		},
		{
			name:     "should fail on a hard analyzer finding and only warn on a soft one",
			fixture:  "analyzers",
			wantExit: 1,
			wantOutput: []string{
				"FAIL     style rules (2 hard, 1 warn, 2 file(s) checked)",
				"HARD  S15  modern.go:15",
				"HARD  S17  modern.go:19",
				"WARN  S18  goroutine.go:8",
			},
		},
		{
			name:     "should pass and say so when the project waived the hard rules",
			fixture:  "analyzers",
			args:     []string{"--waive", "S15,S17"},
			wantExit: 0,
			wantOutput: []string{
				"PASS     style rules (0 hard, 3 warn, 2 file(s) checked)",
				"WARN  S15  modern.go:15  nested append; use slices.Concat (waived by the project)",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProject(t, copyFixture(t, tt.fixture))

			out, exit := p.check(t, nil, tt.args...)

			require.Equal(t, tt.wantExit, exit, out)
			for _, want := range tt.wantOutput {
				require.Contains(t, out, want)
			}
		})
	}
}

func TestCheck_ShouldHonorTheFlagsItIsGiven(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantOutput string
	}{
		{
			name:       "should fail when a project check fails",
			args:       []string{"--repo-lint", "echo broken; exit 3"},
			wantExit:   1,
			wantOutput: "FAIL     project check: echo broken; exit 3\n           broken",
		},
		{
			name:       "should pass when a project check passes",
			args:       []string{"--repo-lint", "true"},
			wantExit:   0,
			wantOutput: "PASS     project check: true",
		},
		{
			name:       "should run the gates when the last argument ends in cfg",
			args:       []string{"--ci-source", "ci.cfg"},
			wantExit:   0,
			wantOutput: "PASS     style rules (0 hard, 0 warn, 2 file(s) checked)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newProject(t, copyFixture(t, "clean"))

			out, exit := p.check(t, nil, tt.args...)

			require.Equal(t, tt.wantExit, exit, out)
			require.Contains(t, out, tt.wantOutput)
		})
	}
}

func TestCheck_ShouldNotChangeTheAnalyzedProject(t *testing.T) {
	tests := []struct {
		name    string
		goflags string
	}{
		{
			name:    "should leave the files as they were when GOFLAGS is not set",
			goflags: "",
		},
		{
			name:    "should leave the files as they were when GOFLAGS selects mod mode",
			goflags: "-mod=mod",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "go.mod"), "module example.com/nogo\n")
			writeFile(t, filepath.Join(root, "a.go"), "package nogo\n")
			p := newProject(t, root)
			before := snapshot(t, root)

			out, exit := p.check(t, []string{"GOFLAGS=" + tt.goflags})

			require.Equal(t, 0, exit, out)
			require.Equal(t, before, snapshot(t, root))
		})
	}
}

func TestExecute_ShouldExplainAUsageError(t *testing.T) {
	p := newProject(t, t.TempDir())

	out, err := exec.CommandContext(t.Context(), p.binary, "nope").CombinedOutput()

	exitErr, ok := errors.AsType[*exec.ExitError](err)
	require.True(t, ok)
	require.Equal(t, 2, exitErr.ExitCode())
	require.Contains(t, string(out), `unknown command "nope"`)
}

func newProject(t *testing.T, root string) project {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "go-gates")
	out, err := exec.CommandContext(t.Context(), "go", "build", "-o", binary, ".").CombinedOutput()
	require.NoError(t, err, string(out))
	return project{
		binary: binary,
		root:   root,
	}
}

func (p project) check(t *testing.T, env []string, args ...string) (string, int) {
	t.Helper()
	base := []string{"check", "--root", p.root, "--all", "--no-test", "--waive", "golangci-lint"}
	cmd := exec.CommandContext(t.Context(), p.binary, slices.Concat(base, args)...)
	cmd.Env = slices.Concat(os.Environ(), env)
	out, err := cmd.CombinedOutput()
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return string(out), exitErr.ExitCode()
	}
	require.NoError(t, err)
	return string(out), 0
}

func copyFixture(t *testing.T, name string) string {
	t.Helper()
	dst := t.TempDir()
	require.NoError(t, os.CopyFS(dst, os.DirFS(filepath.Join("..", "..", "testdata", "fixtures", name))))
	return dst
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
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

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}
