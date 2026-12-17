package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChildEnv_ShouldKeepProjectFilesReadOnly(t *testing.T) {
	tests := []struct {
		name    string
		environ []string
		want    []string
	}{
		{
			name:    "should select readonly when GOFLAGS selects mod mode",
			environ: []string{"PATH=/bin", "GOFLAGS=-mod=mod"},
			want:    []string{"PATH=/bin", "GOFLAGS=-mod=readonly"},
		},
		{
			name:    "should keep the other flags when GOFLAGS selects mod mode",
			environ: []string{"GOFLAGS=-v -mod=mod -race"},
			want:    []string{"GOFLAGS=-v -race -mod=readonly"},
		},
		{
			name:    "should leave vendor mode alone when GOFLAGS selects it",
			environ: []string{"GOFLAGS=-mod=vendor"},
			want:    []string{"GOFLAGS=-mod=vendor"},
		},
		{
			name:    "should add nothing when GOFLAGS is not set",
			environ: []string{"HOME=/h"},
			want:    []string{"HOME=/h"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, childEnv(tt.environ))
		})
	}
}
