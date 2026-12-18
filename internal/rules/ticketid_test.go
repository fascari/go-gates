package rules

import (
	"testing"
)

func TestTicketInTestName_ShouldReportTicketIDsInTestNames(t *testing.T) {
	runAnalyzer(t, ticketInTestName(), map[string]string{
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
	})
}
