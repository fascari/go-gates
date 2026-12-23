package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestDiscardedResult_ShouldReportAnEntityLoadedOnlyToExist(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), discardedResult(), "discardedresult")
}
