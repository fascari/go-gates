package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestExitOutsideMain_ShouldReportExitsOutsideMain(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report os.Exit and log.Fatal in a library but not in TestMain",
			files: map[string]string{
				sourceFile: `package sample

import (
	"log"
	"os"
)

func Stop() {
	os.Exit(1) // want "exit outside package main"
}

func Fatal() {
	log.Fatal("x")        // want "exit outside package main"
	log.Fatalf("x %d", 1) // want "exit outside package main"
	log.Println("fine")
}
`,
				testFile: `package sample

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run())
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.ExitOutsideMain(), tt.files)
		})
	}
}
