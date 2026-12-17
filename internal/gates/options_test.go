package gates

import (
	"bytes"
	"flag"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseOptions_ShouldCollectRepeatedFlagsAndWaivers(t *testing.T) {
	args := []string{
		"--root", "svc",
		"--base", "origin/main",
		"--repo-lint", "make lint",
		"--repo-lint", "make vet",
		"--ci-only", "image build",
		"--ci-source", "build.yml",
		"--config-date", "2026-12-17",
		"--waive", "S7,gochecknoglobals",
		"--waive", waiveWholeGolangci,
		"--all",
		"--no-test",
	}

	got, err := parseOptions(args, &bytes.Buffer{})

	require.NoError(t, err)
	require.Equal(t, options{
		root:       "svc",
		rootGiven:  true,
		base:       "origin/main",
		all:        true,
		noTest:     true,
		repoLints:  stringList{"make lint", "make vet"},
		ciOnly:     stringList{"image build"},
		ciSources:  stringList{"build.yml"},
		configDate: "2026-12-17",
		waive:      waivers{"S7", "gochecknoglobals", waiveWholeGolangci},
	}, got)
}

func TestParseOptions_ShouldRejectInvalidArguments(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{
			name:    "should reject a flag it does not know",
			args:    []string{"--nope"},
			wantErr: "flag provided but not defined",
		},
		{
			name:    "should reject a stray argument",
			args:    []string{"--all", "extra"},
			wantErr: "unknown argument: extra",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOptions(tt.args, &bytes.Buffer{})

			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestParseOptions_ShouldPrintUsageOnHelp(t *testing.T) {
	var out bytes.Buffer

	_, err := parseOptions([]string{"-h"}, &out)

	require.ErrorIs(t, err, flag.ErrHelp)
	require.Contains(t, out.String(), "Usage: go-gates check")
}
