package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestPartialCompare_ShouldReportAComparisonOfSomeFields(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), partialCompare(), "partialcompare")
}
