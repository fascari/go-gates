package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestTimeNowInTest_ShouldReportTimeNowInTests(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report time.Now in a test and accept it in production code",
			files: map[string]string{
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
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.TimeNowInTest(), tt.files)
		})
	}
}
