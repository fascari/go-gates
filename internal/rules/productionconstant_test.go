package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestProductionConstant_ShouldReportAnExpectationTakenFromTheCode(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), productionConstant(), "productionconstant")
}
