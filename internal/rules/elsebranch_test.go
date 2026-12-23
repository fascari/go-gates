package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestElseBranch_ShouldReportEveryElse(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), elseBranch(), "elsebranch")
}
