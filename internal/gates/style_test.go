package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCountLevels_ShouldCountHardAndSoftFindings(t *testing.T) {
	tests := []struct {
		name     string
		lines    []string
		wantHard int
		wantSoft int
	}{
		{
			name:     "should count nothing when there are no findings",
			lines:    nil,
			wantHard: 0,
			wantSoft: 0,
		},
		{
			name:     "should count each level apart when findings are mixed",
			lines:    []string{"HARD  S2 a.go", "WARN  S5 b.go", "HARD  S3 c.go"},
			wantHard: 2,
			wantSoft: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hard, soft := countLevels(tt.lines)

			require.Equal(t, tt.wantHard, hard)
			require.Equal(t, tt.wantSoft, soft)
		})
	}
}

func TestDropVendor_ShouldRemoveVendoredPaths(t *testing.T) {
	got := dropVendor("a.go\nvendor/x/y.go\nb.go")

	require.Equal(t, "a.go\nb.go", got)
}
