package rules

import (
	"testing"
)

func TestTimeNowInTest_ShouldReportTimeNowInTests(t *testing.T) {
	runAnalyzer(t, timeNowInTest(), map[string]string{
		sourceFile: `package sample

import "time"

func stamp() time.Time {
	return time.Now()
}
`,
		testFile: `package sample

import (
	"testing"
	"time"
)

func TestStamp(t *testing.T) {
	_ = time.Now() // want "inject the clock"
	_ = stamp()
	_ = time.Unix(0, 0)
}
`,
	})
}
