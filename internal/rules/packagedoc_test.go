package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestPackageDoc_ShouldFlagOnlyAPackageDocComment(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{
			name: "should report a doc comment that starts with Package",
			pkg:  "packagedoc/documented",
		},
		{
			name: "should accept a package without one, another kind of doc comment and a test file",
			pkg:  "packagedoc/undocumented",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), packageDoc(), tt.pkg)
		})
	}
}
