package cli

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/assets"
)

func TestExecute_ShouldDispatchTheCommand(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantExit   int
		wantOut    string
		wantErrOut string
	}{
		{
			name:       "should reject a missing command",
			args:       nil,
			wantExit:   exitUsage,
			wantErrOut: "go-gates: a command is required",
		},
		{
			name:       "should reject a command it does not know",
			args:       []string{"nope"},
			wantExit:   exitUsage,
			wantErrOut: `go-gates: unknown command "nope"`,
		},
		{
			name:       "should reject arguments the config command does not take",
			args:       []string{"golangci-config", "extra"},
			wantExit:   exitUsage,
			wantErrOut: "golangci-config takes no arguments",
		},
		{
			name:     "should print the usage on help",
			args:     []string{"--help"},
			wantExit: exitOK,
			wantOut:  usageText(),
		},
		{
			name:     "should print the embedded config",
			args:     []string{"golangci-config"},
			wantExit: exitOK,
			wantOut:  assets.KitGolangci,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer

			code := Execute(t.Context(), tt.args, Streams{
				Out: &out,
				Err: &errOut,
			})

			require.Equal(t, tt.wantExit, code)
			require.Equal(t, tt.wantOut, out.String())
			require.Contains(t, errOut.String(), tt.wantErrOut)
		})
	}
}
