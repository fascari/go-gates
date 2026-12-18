package gates

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWaivers_Linters_ShouldKeepOnlyGolangciLinterNames(t *testing.T) {
	w := &waivers{"S7", "gocyclo", waiveWholeGolangci, "S11", "gosec"}

	require.Equal(t, []string{"gocyclo", "gosec"}, w.linters())
}
