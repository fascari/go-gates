package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestDefaultValue_ShouldReportAnIfThatCmpOrReplaces(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{
			name: "should report only what cmp.Or can replace when the file allows it",
			pkg:  "defaultvalue/current",
		},
		{
			name: "should accept the if when the file is older than Go 1.22",
			pkg:  "defaultvalue/older",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), defaultValue(), tt.pkg)
		})
	}
}
