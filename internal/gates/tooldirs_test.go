package gates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	workingTool = "#!/bin/sh\nexit 0\n"
	unsetMise   = "#!/bin/sh\necho 'mise ERROR No version is set for shim: golangci-lint' >&2\nexit 1\n"
	unsetAsdf   = "#!/bin/sh\necho 'No version is set for command golangci-lint'\nexit 126\n"
	miseShims   = ".local/share/mise/shims"
	asdfShims   = ".asdf/shims"
	userBin     = "bin"
	goBin       = "go/bin"
	customBin   = "gobin"
	shortPath   = "PATH=/bin"
)

func TestWithToolDirs_ShouldAppendTheDirectoriesThatExist(t *testing.T) {
	tests := []struct {
		name string
		dirs []string
		path []string
		env  map[string]string
		want []string
	}{
		{
			name: "should append the default places in order",
			dirs: []string{userBin, miseShims, asdfShims, goBin, "system"},
			path: []string{userBin},
			want: []string{userBin, miseShims, asdfShims, goBin, "system"},
		},
		{
			name: "should leave out what does not exist",
			dirs: []string{userBin, goBin},
			path: []string{userBin},
			want: []string{userBin, goBin},
		},
		{
			name: "should keep the place of a directory that is there already",
			dirs: []string{userBin, miseShims, goBin},
			path: []string{goBin, userBin},
			want: []string{goBin, userBin, miseShims},
		},
		{
			name: "should fill an empty PATH",
			dirs: []string{goBin},
			want: []string{goBin},
		},
		{
			name: "should follow the variables of each tool",
			dirs: []string{userBin, miseShims, asdfShims, goBin, "mise/shims", "asdf/shims", customBin},
			path: []string{userBin},
			env: map[string]string{
				"MISE_DATA_DIR": "mise",
				"ASDF_DATA_DIR": "asdf",
				"GOBIN":         customBin,
			},
			want: []string{userBin, "mise/shims", "asdf/shims", customBin},
		},
		{
			name: "should find the mise shims under XDG_DATA_HOME",
			dirs: []string{userBin, miseShims, "data/mise/shims"},
			path: []string{userBin},
			env: map[string]string{
				"XDG_DATA_HOME": "data",
			},
			want: []string{userBin, "data/mise/shims"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			for _, dir := range tt.dirs {
				require.NoError(t, os.MkdirAll(filepath.Join(home, dir), 0o750))
			}
			environ := []string{"HOME=" + home, pathOf(home, tt.path...)}
			for name, dir := range tt.env {
				environ = append(environ, name+"="+filepath.Join(home, dir))
			}

			got := withToolDirs(environ, []string{filepath.Join(home, "system")})

			require.Equal(t, pathOf(home, tt.want...), "PATH="+envValue(got, "PATH"))
		})
	}
}

func TestWithToolDirs_ShouldAppendTheBinOfEveryGopathEntry(t *testing.T) {
	home := t.TempDir()
	for _, dir := range []string{"one/bin", "two/bin", goBin} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, dir), 0o750))
	}
	gopath := strings.Replace(pathOf(home, "one", "two"), "PATH=", "GOPATH=", 1)

	got := withToolDirs([]string{"HOME=" + home, shortPath, gopath}, nil)

	require.Equal(t, strings.Replace(pathOf(home, "one/bin", "two/bin"), "PATH=", "/bin:", 1), envValue(got, "PATH"))
}

func TestWithToolDirs_ShouldAddNothingWithoutAHome(t *testing.T) {
	environ := []string{shortPath}

	require.Equal(t, environ, withToolDirs(environ, nil))
}

func TestChecker_FindGolangci_ShouldPreferThePathOfTheUser(t *testing.T) {
	tests := []struct {
		name    string
		tools   map[string]string
		want    string
		wantErr string
	}{
		{
			name: "should find a tool that only the mise shims hold",
			tools: map[string]string{
				miseShims: workingTool,
			},
			want: miseShims,
		},
		{
			name: "should take the one on PATH when the mise shims hold it too",
			tools: map[string]string{
				userBin:   workingTool,
				miseShims: workingTool,
			},
			want: userBin,
		},
		{
			name: "should pass over a shim with no version when go install left a copy",
			tools: map[string]string{
				miseShims: unsetMise,
				goBin:     workingTool,
			},
			want: goBin,
		},
		{
			name: "should say where it looked when the tool is nowhere",
			wantErr: "golangci-lint was not found on PATH or in the mise shims, the asdf shims, the go install directory, " +
				"/opt/homebrew/bin or /usr/local/bin; " +
				"install it with: go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest",
		},
		{
			name: "should name the cause when the mise shim has no version",
			tools: map[string]string{
				miseShims: unsetMise,
			},
			wantErr: "golangci-lint was not found: its mise or asdf shim exists, but no version is set for this directory",
		},
		{
			name: "should name the cause when the asdf shim has no version",
			tools: map[string]string{
				asdfShims: unsetAsdf,
			},
			wantErr: "golangci-lint was not found: its mise or asdf shim exists, but no version is set for this directory",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := t.TempDir()
			for dir, script := range tt.tools {
				writeTool(t, filepath.Join(home, dir, "golangci-lint"), script)
			}
			c := &checker{
				root: home,
				env:  withToolDirs([]string{"HOME=" + home, pathOf(home, userBin)}, nil),
			}

			got, err := c.findGolangci(t.Context())

			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, filepath.Join(home, tt.want, "golangci-lint"), got)
		})
	}
}

func TestChecker_ProjectChecks_ShouldNameTheToolThatIsMissing(t *testing.T) {
	tests := []struct {
		name    string
		command string
		want    string
	}{
		{
			name:    "should name a command the shell does not know",
			command: "no-such-tool ./...",
			want:    "no-such-tool was not found on PATH or in the mise shims",
		},
		{
			name:    "should name a shim with no version",
			command: "echo 'mise ERROR No version is set for shim: task' >&2; exit 1",
			want:    "task was not found: its mise or asdf shim exists, but no version is set for this directory",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rep, out := newTestReport(t)
			c := &checker{
				root: t.TempDir(),
				env:  []string{"PATH=/bin:/usr/bin"},
				rep:  rep,
				opts: options{
					repoLints: stringList{tt.command},
				},
			}

			c.projectChecks(t.Context())

			require.Contains(t, out.String(), tt.want)
			require.Empty(t, rep.failures)
			require.Len(t, rep.unchecked, 1)
		})
	}
}

func pathOf(home string, dirs ...string) string {
	full := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		full = append(full, filepath.Join(home, dir))
	}
	return "PATH=" + strings.Join(full, string(os.PathListSeparator))
}

func writeTool(t *testing.T, path, script string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o750))
	writeFile(t, path, script)
	require.NoError(t, os.Chmod(path, 0o700))
}
