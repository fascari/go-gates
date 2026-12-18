package gates

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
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
				pkgs: []string{"./pkg"},
			}

			got := c.golangciArgs(tt.cfg)

			require.Equal(t, slices.Concat([]string{"run", "--path-mode", "abs"}, tt.wantFlags, c.pkgs), got)
		})
	}
}
