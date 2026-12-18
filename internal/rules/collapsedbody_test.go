package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestCollapsedBody_ShouldReportABodyOnTheSignatureLine(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a function and a closure with a statement on the line of the brace",
			files: map[string]string{
				sourceFile: `package sample

type counter struct{}

func one() int { return 1 } // want "body collapsed"

func (c counter) next() int { return 2 } // want "body collapsed"

func literal() {
	run(func() { work() }) // want "body collapsed"
}

func run(f func()) {
	f()
}

func work() {}
`,
			},
		},
		{
			name: "should accept an empty body and a body with one statement per line",
			files: map[string]string{
				sourceFile: `package sample

func empty() {}

func multi() int {
	return 1
}

func literal() {
	run(func() {})
	run(func() {
		work()
	})
}

func run(f func()) {
	f()
}

func work() {}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.CollapsedBody(), tt.files)
		})
	}
}
