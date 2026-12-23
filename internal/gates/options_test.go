package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	flagRoot     = "--root"
	flagConfig   = "--config"
	flagNoConfig = "--no-config"
	flagWaive    = "--waive"
	configFile   = "x.md"
)

func TestParseOptions_ShouldMarkTheChecksAsGivenWhenACheckFlagIsPresent(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should mark them when --repo-lint is present",
			args: []string{"--repo-lint", "true"},
		},
		{
			name: "should mark them when --ci-only is present",
			args: []string{"--ci-only", imageBuild},
		},
		{
			name: "should mark them when --ci-source is present",
			args: []string{"--ci-source", ciFile},
		},
		{
			name: "should mark them when --config-date is present",
			args: []string{"--config-date", oldDate},
		},
		{
			name: "should mark them when --waive is present, even with an empty list",
			args: []string{flagWaive, ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args)

			require.NoError(t, err)
			require.True(t, got.explicitChecks)
		})
	}
}

func TestParseOptions_ShouldNotMarkTheChecksAsGivenForOtherFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should not mark them when only scope flags are present",
			args: []string{flagRoot, ".", "--base", "main", "--all", "--race", "--integration", "--no-test"},
		},
		{
			name: "should not mark them when only --config is present",
			args: []string{flagConfig, configFile},
		},
		{
			name: "should not mark them when only --no-config is present",
			args: []string{flagNoConfig},
		},
		{
			name: "should not mark them when no flag is present",
			args: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args)

			require.NoError(t, err)
			require.False(t, got.explicitChecks)
		})
	}
}

func TestParseOptions_ShouldReadTheConfigFlags(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want options
	}{
		{
			name: "should read the file named by --config",
			args: []string{flagConfig, configFile},
			want: options{
				root:   ".",
				config: configFile,
			},
		},
		{
			name: "should read --no-config",
			args: []string{flagNoConfig},
			want: options{
				root:     ".",
				noConfig: true,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args)

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseOptions_ShouldRejectAConfigFileTogetherWithWhatReplacesIt(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{
			name: "should reject it when --no-config is present",
			args: []string{flagConfig, configFile, flagNoConfig},
		},
		{
			name: "should reject it when --repo-lint is present",
			args: []string{flagConfig, configFile, "--repo-lint", "true"},
		},
		{
			name: "should reject it when --ci-only is present",
			args: []string{"--ci-only", imageBuild, flagConfig, configFile},
		},
		{
			name: "should reject it when --ci-source is present",
			args: []string{flagConfig, configFile, "--ci-source", ciFile},
		},
		{
			name: "should reject it when --config-date is present",
			args: []string{flagConfig, configFile, "--config-date", oldDate},
		},
		{
			name: "should reject it when --waive is present, even with an empty list",
			args: []string{flagConfig, configFile, flagWaive, ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseOptions(tt.args)

			require.ErrorContains(t, err, "--config cannot be combined with")
		})
	}
}

func TestParseOptions_ShouldRejectAWaiverOfNoRule(t *testing.T) {
	_, err := parseOptions([]string{flagWaive, "S7,S34,S99,unparam"})

	require.EqualError(t, err, "--waive names no style rule of go-gates: S99")
}

func TestParseOptions_ShouldTellWhetherTheRootWasGiven(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantRoot string
		want     bool
	}{
		{
			name:     "should be given when --root is present",
			args:     []string{flagRoot, "/work"},
			wantRoot: "/work",
			want:     true,
		},
		{
			name:     "should not be given when --root is absent and the root is the current directory",
			args:     []string{"--all"},
			wantRoot: ".",
			want:     false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseOptions(tt.args)

			require.NoError(t, err)
			require.Equal(t, tt.wantRoot, got.root)
			require.Equal(t, tt.want, got.rootGiven)
		})
	}
}
