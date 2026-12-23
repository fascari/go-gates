package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCollapsedBody_ShouldFlagOnlyABodyOnTheSignatureLine(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{
			name: "should report a function and a closure with a statement on the line of the brace",
			pkg:  "collapsedbody/collapsed",
		},
		{
			name: "should accept an empty body and a body with one statement per line",
			pkg:  "collapsedbody/expanded",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), collapsedBody(), tt.pkg)
		})
	}
}
