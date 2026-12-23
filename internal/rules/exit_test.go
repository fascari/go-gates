package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestExitOutsideMain_ShouldReportExitsOutsideMain(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), exitOutsideMain(), "exitoutsidemain")
}
