package gates

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	modulesReadonly = "--modules-download-mode=readonly"
	withIntegration = "--build-tags=integration"
	textToStdout    = "--output.text.path=stdout"
)

func TestChecker_GolangciArgs_ShouldScopeTheRun(t *testing.T) {
	tests := []struct {
		name      string
		opts      options
		cfg       golangciConfig
		wantFlags []string
	}{
		{
			name:      "should lint only the change since HEAD when no base was given",
			wantFlags: []string{"--new-from-merge-base", "HEAD"},
		},
		{
			name:      "should lint the change since the base when one was given",
			opts:      options{base: "release"},
			wantFlags: []string{"--new-from-merge-base", "release"},
		},
		{
			name:      "should lint everything when all was asked",
			opts:      options{all: true},
			wantFlags: nil,
		},
		{
			name:      "should print absolute paths when golangci-lint supports it",
			opts:      options{all: true},
			cfg:       golangciConfig{help: "      --path-mode string   Path mode to use"},
			wantFlags: []string{"--path-mode", "abs"},
		},
		{
			name:      "should lift the limits of golangci-lint when it supports it",
			opts:      options{all: true},
			cfg:       golangciConfig{help: "--max-issues-per-linter int\n--max-same-issues int"},
			wantFlags: []string{"--max-issues-per-linter=0", "--max-same-issues=0"},
		},
		{
			name: "should pass the config and disable each waived linter",
			opts: options{
				all:   true,
				waive: waivers{"S7", "unparam", waiveWholeGolangci},
			},
			cfg:       golangciConfig{args: []string{"-c", "kit.yml"}},
			wantFlags: []string{"-c", "kit.yml", "-D", "unparam"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{
				opts: tt.opts,
				root: t.TempDir(),
				pkgs: []string{"./pkg"},
			}

			got := c.golangciArgs(tt.cfg)

			want := slices.Concat([]string{"run", "--fix=false", modulesReadonly, withIntegration}, tt.wantFlags, c.pkgs)
			require.Equal(t, want, got)
		})
	}
}

func TestUserGolangciPath_ShouldNameTheConfigInTheUserDirectory(t *testing.T) {
	tests := []struct {
		name string
		dir  string
		home string
		want string
	}{
		{
			name: "should use the skills config directory when it is set",
			dir:  "/skills",
			home: "/home/u",
			want: "/skills/golangci.yml",
		},
		{
			name: "should use the home directory when no skills config directory is set",
			home: "/home/u",
			want: "/home/u/.config/agent-skills/golangci.yml",
		},
		{
			name: "should name no config when the home directory is unknown",
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AGENT_SKILLS_CONFIG_DIR", tt.dir)
			t.Setenv("HOME", tt.home)

			require.Equal(t, tt.want, userGolangciPath())
		})
	}
}

func TestChecker_GolangciArgs_ShouldNotLetTheProjectConfigWriteToTheProject(t *testing.T) {
	const help = "--output.json.path stdout\n--output.checkstyle.path stdout\n--output.text.path stdout\n"
	vendored := t.TempDir()
	writeFile(t, filepath.Join(vendored, "vendor", "modules.txt"), "# example.com/dep v1.0.0\n")
	tests := []struct {
		name      string
		root      string
		cfg       golangciConfig
		wantFlags []string
	}{
		{
			name: "should silence each report format the release lists but text",
			root: t.TempDir(),
			cfg:  golangciConfig{help: help},
			wantFlags: []string{
				modulesReadonly, withIntegration, textToStdout,
				"--output.checkstyle.path=" + os.DevNull, "--output.json.path=" + os.DevNull,
			},
		},
		{
			name:      "should pass no report flag a release does not list",
			root:      t.TempDir(),
			cfg:       golangciConfig{help: "--output.text.path stdout\n"},
			wantFlags: []string{modulesReadonly, withIntegration, textToStdout},
		},
		{
			name:      "should read the vendor directory when the project has one",
			root:      vendored,
			cfg:       golangciConfig{},
			wantFlags: []string{"--modules-download-mode=vendor", withIntegration},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{
				opts: options{all: true},
				root: tt.root,
			}

			got := c.golangciArgs(tt.cfg)

			require.Equal(t, slices.Concat([]string{"run", "--fix=false"}, tt.wantFlags), got)
		})
	}
}
