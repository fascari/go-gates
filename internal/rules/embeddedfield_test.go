package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestEmbeddedField_ShouldReportAnExportedStructThatEmbeds(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), embeddedField(), "embeddedfield")
}
