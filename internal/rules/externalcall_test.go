package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestExternalCallInTest_ShouldReportWhatLeavesTheMachine(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), externalCallInTest(), "externalcallintest")
}
