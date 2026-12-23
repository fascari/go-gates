package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestEnumZero_ShouldReportAFirstMemberThatIsZero(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), enumZero(), "enumzero")
}
