package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestLogWithoutError_ShouldReportAFailureLogThatLosesTheCause(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), logWithoutError(), "logwithouterror")
}
