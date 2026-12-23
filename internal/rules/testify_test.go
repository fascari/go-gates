package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTestifyAssert_ShouldReportAssertCallsInTests(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testifyAssert(), "testifyassert")
}
