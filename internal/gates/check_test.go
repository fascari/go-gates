package gates

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/gitdiff"
)

func TestRun_ShouldExitWithUsageErrorBeforeRunningAnyGate(t *testing.T) {
	notModule := t.TempDir()
	module := t.TempDir()
	writeFile(t, filepath.Join(module, "go.mod"), "module example.com/x\n\ngo 1.26\n")
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "should reject the root when it is not a module",
			args:    rootArgs(notModule),
			wantErr: "not a Go module root",
		},
		{
			name:    "should reject the root when it does not exist",
			args:    rootArgs(notModule + "/missing"),
			wantErr: "cannot use --root",
		},
		{
			name:    "should reject added-only when no base was given",
			args:    rootArgs(module, "--added-only"),
			wantErr: "--added-only needs --base",
		},
		{
			name:    "should reject a flag it does not know",
			args:    []string{"--nope"},
			wantErr: "flag provided but not defined",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Run(t.Context(), tt.args, Env{
				Stdout: &out,
				Stderr: &errOut,
			})

			require.Equal(t, exitUsage, code)
			require.Contains(t, errOut.String(), tt.wantErr)
			require.Empty(t, out.String())
		})
	}
}

func TestChecker_Prepare_ShouldResolveSymlinkedRoot(t *testing.T) {
	project := t.TempDir()
	writeFile(t, filepath.Join(project, "go.mod"), "module example.com/x\n\ngo 1.26\n")
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(project, link))
	t.Chdir(link)
	c := &checker{
		opts: options{
			root: ".",
			all:  true,
		},
	}

	require.NoError(t, c.prepare(t.Context()))

	want, err := filepath.EvalSymlinks(project)
	require.NoError(t, err)
	require.Equal(t, want, c.root)
}

func TestChecker_ExitCode_ShouldFailWhenAGateFailed(t *testing.T) {
	tests := []struct {
		name   string
		failed int
		want   int
	}{
		{
			name:   "should pass when no gate failed",
			failed: 0,
			want:   exitOK,
		},
		{
			name:   "should fail when a gate failed",
			failed: 2,
			want:   exitFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{rep: &report{failed: tt.failed}}

			require.Equal(t, tt.want, c.exitCode())
		})
	}
}

func TestChecker_ProjectChecks_ShouldFailWhenACheckFails(t *testing.T) {
	tests := []struct {
		name       string
		command    string
		wantFailed int
		wantLine   string
	}{
		{
			name:       "should pass when the command exits zero",
			command:    "true",
			wantFailed: 0,
			wantLine:   "PASS     project check: true\n",
		},
		{
			name:       "should fail when the command exits non-zero",
			command:    "echo broken; exit 3",
			wantFailed: 1,
			wantLine:   "FAIL     project check: echo broken; exit 3\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep, out := newTestReport(t)
			c := &checker{
				opts: options{repoLints: stringList{tt.command}},
				root: t.TempDir(),
				rep:  rep,
			}

			c.projectChecks(t.Context())

			require.Equal(t, tt.wantFailed, rep.failed)
			require.Contains(t, out.String(), tt.wantLine)
		})
	}
}

func TestChecker_WarnStaleCISources_ShouldWarnWhenASourceChangedAfterTheConfig(t *testing.T) {
	tests := []struct {
		name       string
		configDate string
		wantWarned bool
	}{
		{
			name:       "should warn when the source changed after the config date",
			configDate: "2000-01-01",
			wantWarned: true,
		},
		{
			name:       "should stay quiet when the config is newer than the source",
			configDate: "2999-01-01",
			wantWarned: false,
		},
		{
			name:       "should stay quiet when no config date was recorded",
			configDate: "",
			wantWarned: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := "ci.yml"
			dir := commitFile(t, source)
			rep, out := newTestReport(t)
			c := &checker{
				opts: options{
					ciSources:  stringList{source},
					configDate: tt.configDate,
				},
				repo: gitdiff.Open(dir),
				rep:  rep,
			}

			c.warnStaleCISources(t.Context())

			require.Equal(t, tt.wantWarned, bytes.Contains(out.Bytes(), []byte("WARN     CI file "+source+" changed on ")))
		})
	}
}

func rootArgs(root string, extra ...string) []string {
	return append([]string{"--root", root}, extra...)
}

func commitFile(t *testing.T, name string) string {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, name), "x: 1\n")
	steps := [][]string{
		{"init", "-q", "-b", "main"},
		{"add", "-A"},
		{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false", "commit", "-q", "-m", "init"},
	}
	for _, step := range steps {
		cmd := exec.CommandContext(t.Context(), "git", step...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
	}
	return dir
}
