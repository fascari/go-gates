package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestTicketInTestName_ShouldReportTicketIDsInTestNames(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a ticket id in a test or subtest name and accept words that look like one",
			files: map[string]string{
				testFile: `package sample

import "testing"

func TestPROJ52012Guard(t *testing.T) { // want "ticket id in a test name"
	t.Run("should work for PROJ-5201", func(t *testing.T) {}) // want "ticket id in a test name"
	t.Run("should work", func(t *testing.T) {})
}

func TestLoan_ShouldRenewUTF8(t *testing.T) {}

func TestHTTP404(t *testing.T) { // want "ticket id in a test name"
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.TicketInTestName(), tt.files)
		})
	}
}
