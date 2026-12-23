package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestHandWrittenDouble_ShouldReportDoublesInTests(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), handWrittenDouble(), "handwrittendouble")
}
