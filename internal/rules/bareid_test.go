package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestBareIntegerKey_ShouldReportIDKeysSetToLiterals(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report an ID field set to a positive literal and accept constants and zero",
			files: map[string]string{
				testFile: `package sample

import "testing"

type loan struct {
	ID     int
	UserID int
	Pages  int
}

const userID = 7

func TestKeys(t *testing.T) {
	_ = loan{UserID: 55, Pages: 3} // want "bare integer key"
	_ = loan{ID: 1}                // want "bare integer key"
	_ = loan{UserID: userID}
	_ = loan{UserID: 0}
	_ = loan{Pages: 12}
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.BareIntegerKey(), tt.files)
		})
	}
}
