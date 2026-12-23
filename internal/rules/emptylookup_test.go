package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestEmptyLookup_ShouldReportAnAbsenceReturnedAsSuccess(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), emptyLookup(), "emptylookup")
}
