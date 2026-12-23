package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestGoroutineRecover_ShouldFlagOnlyGoroutinesThatCannotContainAPanic(t *testing.T) {
	tests := []struct {
		name string
		pkg  string
	}{
		{
			name: "should report goroutines that no deferred recover guards",
			pkg:  "goroutinerecover/library",
		},
		{
			name: "should accept a goroutine in package main",
			pkg:  "goroutinerecover/mainpackage",
		},
		{
			name: "should accept a goroutine in a test file",
			pkg:  "goroutinerecover/testfile",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			analysistest.Run(t, analysistest.TestData(), goroutineRecover(), tt.pkg)
		})
	}
}
