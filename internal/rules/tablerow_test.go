package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestOneLineRow_ShouldReportTableRowsOnOneLine(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a named row on one line and accept multiline and positional rows",
			files: map[string]string{
				testFile: `package sample

import "testing"

func TestRows(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{name: "one", want: 1}, // want "multiline literal"
		{
			name: "two",
			want: 2,
		},
		{"three", 3},
	}
	_ = tests
	_ = struct{ name string }{name: "alone"}
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.OneLineRow(), tt.files)
		})
	}
}
