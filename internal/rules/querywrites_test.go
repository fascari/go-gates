package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestQueryWrites_ShouldReportAWriteBehindAQueryName(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), queryWrites(), "querywrites")
}
