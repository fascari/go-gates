package rules

import (
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestDomainImport_ShouldReportADomainThatImportsAnother(t *testing.T) {
	analyzer := domainImport()
	require.NoError(t, analyzer.Flags.Set(domainsFlag, "internal/loan,internal/catalog"))

	analysistest.Run(t, analysistest.TestData(), analyzer,
		"domainimport/listed/internal/loan", "domainimport/listed/internal/desktop")
}

func TestDomainImport_ShouldFindTheDomainsOfTheServiceLayout(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), domainImport(), "domainimport/layout/internal/app/loan/usecase/renew")
}
