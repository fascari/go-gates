package rules

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestBareSentinel_ShouldReportOnlyDomainOperations(t *testing.T) {
	analyzer := bareSentinel()
	require.NoError(t, analyzer.Flags.Set(domainsFlag, "internal/loan"))

	analysistest.Run(t, analysistest.TestData(), analyzer,
		"baresentinel/internal/loan", "baresentinel/internal/database")
}
