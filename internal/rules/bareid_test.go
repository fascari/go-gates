package rules

import (
	"testing"
)

func TestBareIntegerKey_ShouldReportIDKeysSetToLiterals(t *testing.T) {
	runAnalyzer(t, bareIntegerKey(), map[string]string{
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
	})
}
