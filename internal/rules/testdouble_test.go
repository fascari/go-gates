package rules

import (
	"testing"
)

func TestHandWrittenDouble_ShouldReportDoublesInTests(t *testing.T) {
	runAnalyzer(t, handWrittenDouble(), map[string]string{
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
	})
}
