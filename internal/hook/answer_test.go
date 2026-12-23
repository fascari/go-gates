package hook

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/gates"
)

func TestRemaining_ShouldCountWhatItLeavesOut(t *testing.T) {
	var lines []string
	for i := range 50 {
		lines = append(lines, fmt.Sprintf("problem %d", i))
	}
	verdict := gates.Verdict{
		Failures: []gates.Failure{
			{
				Title:  "vet",
				Output: strings.Join(lines, "\n"),
			},
			{
				Title: "tests",
				Output: "ok  \texample.com/x/a\t0.1s\n?   \texample.com/x/b\t[no test files]\n" +
					"--- FAIL: TestX\n" + strings.Repeat("y", 400),
			},
		},
		Log: "/logs/run",
	}

	got := remaining(verdict)

	require.Contains(t, got, "FAIL vet\nproblem 0\n")
	require.NotContains(t, got, "problem 19\n")
	require.Contains(t, got, "FAIL tests\n--- FAIL: TestX\n"+strings.Repeat("y", maxLineLength)+"...\n")
	require.NotContains(t, got, "example.com/x/")
	require.True(t, strings.HasSuffix(got, "31 more line(s) left out. Full output in /logs/run"), got)
}
