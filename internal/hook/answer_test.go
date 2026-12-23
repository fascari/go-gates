package hook

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/gates"
)

func TestAdviceOn_ShouldIdentifyTheFindingsWhateverTheirLinesAndTheLog(t *testing.T) {
	of := func(log, output string) string {
		return adviceOn(gates.Verdict{
			Unenforced: []gates.Failure{
				{
					Title:  "lint",
					Output: output,
				},
			},
			Log: log,
		}).Set
	}
	first := of("/logs/1", "a.go:3:5: Limit is global\nb.go:9:1: Fee is global")

	require.Equal(t, first, of("/logs/2", "b.go:12:1: Fee is global\na.go:4:5: Limit is global"))
	require.NotEqual(t, first, of("/logs/1", "a.go:3:5: Limit is global"))
	require.Empty(t, adviceOn(gates.Verdict{}))
}

func TestRemaining_ShouldNameWhatDidNotRunHoweverLongTheFailuresAre(t *testing.T) {
	long := strings.Repeat("problem\n", 50)
	verdict := gates.Verdict{
		Unchecked: []string{"lint (golangci-lint): golangci-lint was not found"},
	}
	for _, title := range []string{"first gate", "second gate", "third gate", "fourth gate"} {
		verdict.Failures = append(verdict.Failures, gates.Failure{
			Title:  title,
			Output: long,
		})
	}

	require.Contains(t, remaining(verdict), "\nNOT RUN lint (golangci-lint): golangci-lint was not found\n")
}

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
