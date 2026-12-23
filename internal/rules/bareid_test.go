package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestBareIntegerKey_ShouldReportIDKeysSetToLiterals(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), bareIntegerKey(), "bareintegerkey")
}
