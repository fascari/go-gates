package rules

import (
	"testing"
)

func TestExitOutsideMain_ShouldReportExitsOutsideMain(t *testing.T) {
	runAnalyzer(t, exitOutsideMain(), map[string]string{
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
	})
}
