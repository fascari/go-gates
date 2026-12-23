package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestNestedAppend_ShouldRespectTheGoVersion(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{
			name: "should report a nested append when the file allows slices.Concat",
			pkg:  "nestedappend/current",
		},
		{
			name: "should accept a nested append when the file is older than Go 1.22",
			pkg:  "nestedappend/older",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), nestedAppend(), tt.pkg)
		})
	}
}
