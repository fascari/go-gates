package cli

import (
	"bytes"
	"errors"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	commandConfig  = "golangci-config"
	commandRules   = "rules"
	commandVersion = "version"
	extraArgument  = "extra"
)

type (
	brokenWriter struct{}
)

func TestExecute_ShouldExitUsageWhenTheInvocationIsInvalid(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantErrOut string
	}{
		{
			name:       "should reject a missing command",
			args:       nil,
			wantErrOut: "go-gates: a command is required",
		},
		{
			name:       "should reject a command it does not know",
			args:       []string{"nope"},
			wantErrOut: `go-gates: unknown command "nope"`,
		},
		{
			name:       "should reject arguments the config command does not take",
			args:       []string{commandConfig, extraArgument},
			wantErrOut: "golangci-config takes no arguments",
		},
		{
			name:       "should reject arguments the rules command does not take",
			args:       []string{commandRules, extraArgument},
			wantErrOut: "rules takes no arguments",
		},
		{
			name:       "should reject arguments the version command does not take",
			args:       []string{commandVersion, extraArgument},
			wantErrOut: "version takes no arguments",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Execute(t.Context(), tt.args, Streams{
				Out: &out,
				Err: &errOut,
			})

			require.Equal(t, exitUsage, code)
			require.Empty(t, out.String())
			require.Contains(t, errOut.String(), tt.wantErrOut)
		})
	}
}

func TestExecute_ShouldListEveryCommandInTheHelp(t *testing.T) {
	var out bytes.Buffer

	code := Execute(t.Context(), []string{"help"}, Streams{
		Out: &out,
		Err: &bytes.Buffer{},
	})

	require.Equal(t, exitOK, code)
	for _, c := range commands() {
		require.Contains(t, out.String(), "  "+c.name+" ")
	}
	require.Contains(t, out.String(), "  help ")
}

func TestExecute_ShouldPrintTheUsageOfACommandThatTakesNoFlagsWhenAskedForHelp(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "should print the usage of golangci-config for -h",
			args: []string{commandConfig, "-h"},
			want: "Usage: go-gates golangci-config\n",
		},
		{
			name: "should print the usage of golangci-config for --help",
			args: []string{commandConfig, "--help"},
			want: "Usage: go-gates golangci-config\n",
		},
		{
			name: "should print the usage of rules for -h",
			args: []string{commandRules, "-h"},
			want: "Usage: go-gates rules\n",
		},
		{
			name: "should print the usage of version for -h",
			args: []string{commandVersion, "-h"},
			want: "Usage: go-gates version\n",
		},
		{
			name: "should print the usage of version for --help",
			args: []string{commandVersion, "--help"},
			want: "Usage: go-gates version\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Execute(t.Context(), tt.args, Streams{
				Out: &out,
				Err: &errOut,
			})

			require.Equal(t, exitOK, code)
			require.Contains(t, out.String(), tt.want)
			require.Empty(t, errOut.String())
		})
	}
}

func TestExecute_ShouldExitFailedWhenTheConfigCannotBePrinted(t *testing.T) {
	var errOut bytes.Buffer

	code := Execute(t.Context(), []string{commandConfig}, Streams{
		Out: brokenWriter{},
		Err: &errOut,
	})

	require.Equal(t, exitFailed, code)
	require.Contains(t, errOut.String(), "printing golangci-config")
}

func TestVersionLine_ShouldNameTheModuleVersionAndTheGoThatBuiltIt(t *testing.T) {
	tests := []struct {
		name string
		info *debug.BuildInfo
		want string
	}{
		{
			name: "should print the module version when the build recorded one",
			info: &debug.BuildInfo{
				GoVersion: "go1.27.5",
				Main: debug.Module{
					Version: "v1.2.3",
				},
			},
			want: "go-gates v1.2.3 built with go1.27.5",
		},
		{
			name: "should print devel when the build recorded no version",
			info: &debug.BuildInfo{
				GoVersion: "go1.27.5",
			},
			want: "go-gates (devel) built with go1.27.5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, versionLine(tt.info))
		})
	}
}

func (brokenWriter) Write([]byte) (int, error) {
	return 0, errors.New("disk full")
}
