package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestOneLineLiteral_ShouldReportStructLiteralsWithSeveralFieldsOnOneLine(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), oneLineLiteral(), "onelineliteral")
}
