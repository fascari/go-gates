package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestRepeatedLiteral_ShouldReportValuesTheReaderCannotTellApart(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), repeatedLiteral(), "repeatedliteral")
}
