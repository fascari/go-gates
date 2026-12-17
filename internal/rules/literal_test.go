package rules_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/fascari/go-gates/internal/rules"
)

func TestOneLineLiteral_ShouldReportStructLiteralsWithSeveralFieldsOnOneLine(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rules.OneLineLiteral(), "s17")
}
