package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestHandWrittenDouble_ShouldReportDoublesInTests(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report fake, stub and mock structs in tests and accept other types",
			files: map[string]string{
				sourceFile: `package sample

type fakeStore struct{}
`,
				testFile: `package sample

type fakeRepo struct{} // want "hand-written test double"

type stubClock struct{ now int } // want "hand-written test double"

type (
	mockSender struct{} // want "hand-written test double"
	sender     struct{}
)

type FakeExported struct{}

type fakeFunc func()
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.HandWrittenDouble(), tt.files)
		})
	}
}
