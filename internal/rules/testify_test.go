package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestTestifyAssert_ShouldReportAssertCallsInTests(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report assert calls and accept the standard library",
			files: map[string]string{
				sourceFile: `package sample

func value() int {
	return 1
}
`,
				testFile: `package sample

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValue(t *testing.T) {
	assert.Equal(t, 1, value()) // want "use require"
	a := assert.New(t)          // want "use require"
	a.Equal(1, value())         // want "use require"
}

func TestStdlib(t *testing.T) {
	if value() != 1 {
		t.Fatal("unexpected")
	}
}
`,
				"github.com/stretchr/testify/assert/assert.go": testifyAssertStub,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.TestifyAssert(), tt.files)
		})
	}
}
