package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestAccessorPrefix_ShouldReportGetAndSetPrefixes(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), accessorPrefix(), "accessorprefix")
}
