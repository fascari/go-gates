package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestNestedAppend_ShouldRespectTheGoVersion(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a nested append when the file allows slices.Concat",
			files: map[string]string{
				sourceFile: `package sample

func nested(a, b, c []int) []int {
	return append(append(a, b...), c...) // want "nested append"
}

func single(a, b []int) []int {
	return append(a, b...)
}

func separate(a, b, c []int) []int {
	merged := append(a, b...)
	return append(merged, c...)
}
`,
			},
		},
		{
			name: "should accept a nested append when the file is older than Go 1.22",
			files: map[string]string{
				"old.go": `//go:build go1.21

package sample

func nested(a, b, c []int) []int {
	return append(append(a, b...), c...)
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.NestedAppend(), tt.files)
		})
	}
}
