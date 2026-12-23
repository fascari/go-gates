package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestPassThrough_ShouldReportAFunctionThatHidesNothing(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), passThrough(), "passthrough")
}
