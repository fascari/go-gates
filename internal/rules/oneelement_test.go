package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestOneElement_ShouldReportALengthWithOneField(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), oneElement(), "oneelement")
}
