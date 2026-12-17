package rules_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/fascari/go-gates/internal/rules"
)

func TestNestedAppend_ShouldRespectTheGoVersion(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), rules.NestedAppend(), "s15", "old")
}
