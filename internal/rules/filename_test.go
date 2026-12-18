package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestFileName_ShouldReportAFileNameWithAnUnderscore(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a file name with an underscore and accept the _test suffix",
			files: map[string]string{
				"bad_name.go": `package sample // want "file name has an underscore"
`,
				"fine.go":    emptyPackage,
				"ok_test.go": emptyPackage,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.FileName(), tt.files)
		})
	}
}

func TestTestFileName_ShouldReportTestFilesThatTestTheInternals(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report export_test.go and _internal_test.go but accept a plain test file",
			files: map[string]string{
				"export_test.go": `package sample // want "forbidden test file name"
`,
				"store_internal_test.go": `package sample // want "forbidden test file name"
`,
				"store_test.go": emptyPackage,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.TestFileName(), tt.files)
		})
	}
}
