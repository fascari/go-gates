package gates

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBeforeToolchainSwitch_ShouldRestoreTheGoTheUserHadOnlyWhenItIsRecoverable(t *testing.T) {
	switched := fakeGoDir(t)
	user := fakeGoDir(t)
	other := fakeGoDir(t)
	noGo := t.TempDir()
	runExe := filepath.Join(t.TempDir(), "go-build123", "b001", "exe", "go-gates")
	cachedExe := filepath.Join(t.TempDir(), "go-build", "34", "345d44-d", "go-gates")
	list := func(dirs ...string) string {
		return "PATH=" + strings.Join(dirs, string(os.PathListSeparator))
	}
	tests := []struct {
		name    string
		environ []string
		exe     string
		want    []string
	}{
		{
			name:    "should drop the toolchain directory and GOROOT when go run put another go first",
			environ: []string{"HOME=/home/b", "GOROOT=" + filepath.Dir(switched), list(switched, user, other)},
			exe:     runExe,
			want:    []string{"HOME=/home/b", list(user, other)},
		},
		{
			name:    "should drop the toolchain directory when go run left GOROOT unset",
			environ: []string{list(switched, user)},
			exe:     runExe,
			want:    []string{list(user)},
		},
		{
			name:    "should drop the toolchain directory when go run reused the binary from the build cache",
			environ: []string{list(switched, user)},
			exe:     cachedExe,
			want:    []string{list(user)},
		},
		{
			name:    "should keep PATH when the binary was not started by go run",
			environ: []string{list(switched, user)},
			exe:     filepath.Join(t.TempDir(), "go-gates"),
			want:    []string{list(switched, user)},
		},
		{
			name:    "should keep PATH when the go behind the first directory is the same one",
			environ: []string{list(switched, switched, other)},
			exe:     runExe,
			want:    []string{list(switched, switched, other)},
		},
		{
			name:    "should keep PATH when no go follows the first directory",
			environ: []string{list(switched, noGo)},
			exe:     runExe,
			want:    []string{list(switched, noGo)},
		},
		{
			name:    "should keep PATH when GOROOT names a toolchain whose bin is not first",
			environ: []string{"GOROOT=" + filepath.Dir(user), list(switched, user)},
			exe:     runExe,
			want:    []string{"GOROOT=" + filepath.Dir(user), list(switched, user)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ElementsMatch(t, tt.want, beforeToolchainSwitch(tt.environ, tt.exe))
		})
	}
}

func fakeGoDir(t *testing.T) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "bin")
	writeFile(t, filepath.Join(dir, "go"), "#!/bin/sh\n")
	require.NoError(t, os.Chmod(filepath.Join(dir, "go"), 0o700))
	return dir
}
