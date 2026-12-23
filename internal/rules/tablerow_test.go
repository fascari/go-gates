package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestOneLineRow_ShouldReportTableRowsOnOneLine(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), oneLineRow(), "onelinerow")
}
