package rules_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/fascari/go-gates/internal/rules"
)

func TestGoroutineRecover_ShouldReportGoroutinesThatCannotContainAPanic(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rules.GoroutineRecover(), "s18", "s18tests", "main")
}
