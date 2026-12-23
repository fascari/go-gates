package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTimeNowInTest_ShouldReportTimeNowInTests(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), timeNowInTest(), "timenowintest")
}
