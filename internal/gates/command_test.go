package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	readonlyGoflags = "GOFLAGS=-mod=readonly"
)

func TestChildEnv_ShouldKeepProjectFilesReadOnly(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		goflags string
		want    []string
	}{
		{
			name:    "should select readonly when GOFLAGS selects mod mode",
			environ: []string{"PATH=/bin", "GOFLAGS=-mod=mod"},
			goflags: "-mod=mod",
			want:    []string{"PATH=/bin", readonlyGoflags},
		},
		{
			name:    "should select readonly when only the go env file selects mod mode",
			environ: []string{"PATH=/usr/bin"},
			goflags: "-mod=mod",
			want:    []string{"PATH=/usr/bin", readonlyGoflags},
		},
		{
			name:    "should keep the other flags when GOFLAGS selects mod mode",
			environ: []string{"GOFLAGS=-v -mod=mod -race"},
			goflags: "-v -mod=mod -race",
			want:    []string{"GOFLAGS=-v -race -mod=readonly"},
		},
		{
			name:    "should select readonly when GOFLAGS selects mod mode with a double dash",
			environ: []string{"GOFLAGS=--mod=mod"},
			goflags: "--mod=mod",
			want:    []string{readonlyGoflags},
		},
		{
			name:    "should keep the other flags when GOFLAGS selects mod mode with a double dash",
			environ: []string{"GOFLAGS=-v --mod=mod"},
			goflags: "-v --mod=mod",
			want:    []string{"GOFLAGS=-v -mod=readonly"},
		},
		{
			name:    "should leave vendor mode alone when GOFLAGS selects it",
			environ: []string{"GOFLAGS=-mod=vendor"},
			goflags: "-mod=vendor",
			want:    []string{"GOFLAGS=-mod=vendor"},
		},
		{
			name:    "should set GOFLAGS explicitly when no flags are in effect",
			environ: []string{"HOME=/home/a"},
			goflags: "",
			want:    []string{"HOME=/home/a", "GOFLAGS="},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, childEnv(tt.environ, tt.goflags))
		})
	}
}

func TestChecker_BuildTags_ShouldKeepTheTagsOfGOFLAGS(t *testing.T) {
	c := &checker{
		env: []string{"GOFLAGS=-v -tags=e2e,docker"},
	}

	require.Equal(t, "integration,e2e,docker", c.buildTags())
}
