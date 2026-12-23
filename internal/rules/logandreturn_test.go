package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestLogAndReturn_ShouldReportAnErrorHandledTwice(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), logAndReturn(), "logandreturn")
}
