package gates

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestReport_Fail_ShouldPrintAnExcerptAndLogEverything(t *testing.T) {
	rep, out := newTestReport(t)
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("problem %d", i))
	}
	output := strings.Join(lines, "\n")

	rep.fail("vet", output)

	require.Equal(t, 1, rep.failed)
	require.Equal(t, 1+excerptLines+1, strings.Count(out.String(), "\n"))
	require.Contains(t, out.String(), indent+"... 20 more line(s) in the log\n")
	require.Contains(t, out.String(), "FAIL     vet [0.0s]\n"+indent+"problem 0\n")
	require.NotContains(t, out.String(), "problem 40")
	logged, err := os.ReadFile(rep.log.Name())
	require.NoError(t, err)
	require.Contains(t, string(logged), "problem 59")
}

func TestReport_ShouldTimeEveryGateInTheOutputAndTheLog(t *testing.T) {
	rep, out := newTestReport(t)
	clock := time.Date(2026, time.May, 1, 9, 0, 0, 0, time.UTC)
	rep.began = clock
	rep.now = func() time.Time {
		return clock
	}
	wait := func(d time.Duration) {
		clock = clock.Add(d)
	}

	wait(2 * time.Second)
	rep.header("== go-gates")
	rep.start()
	wait(1500 * time.Millisecond)
	rep.pass("vet")
	wait(30 * time.Second)
	rep.fail("project check: a", "broken")
	rep.skip("tests")
	rep.summary()

	want := []string{
		"PASS     vet [1.5s]", "FAIL     project check: a [30.0s]", "SKIPPED  tests [0.0s]", "took 33.5s, full output in",
	}
	logged, err := os.ReadFile(rep.log.Name())
	require.NoError(t, err)
	for _, line := range want {
		require.Contains(t, out.String(), line)
		require.Contains(t, string(logged), line)
	}
	require.Contains(t, string(logged), "setup [2.0s]")
	require.Equal(t, "project check: a", rep.failures[0].Title)
}

func TestReport_PassWithFindings_ShouldPrintEveryFinding(t *testing.T) {
	rep, out := newTestReport(t)
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("finding %d", i))
	}

	rep.passWithFindings("style rules", strings.Join(lines, "\n"))

	require.Equal(t, 0, rep.failed)
	require.Equal(t, 1+len(lines), strings.Count(out.String(), "\n"))
	require.Contains(t, out.String(), indent+"finding 59\n")
}

func TestReport_FailOnFindings_ShouldPrintEveryLineAndKeepOnlyTheHardOnes(t *testing.T) {
	rep, out := newTestReport(t)
	var lines []string
	for i := range 60 {
		lines = append(lines, fmt.Sprintf("problem %d", i))
	}

	rep.failOnFindings("style rules", strings.Join(lines, "\n"), "problem 1")

	require.Equal(t, 1, rep.failed)
	require.Contains(t, out.String(), indent+"problem 59\n")
	require.Equal(t, []Failure{
		{
			Title:  "style rules",
			Output: "problem 1",
		},
	}, rep.failures)
}

func newTestReport(t *testing.T) (*report, *bytes.Buffer) {
	t.Helper()
	var out bytes.Buffer
	rep, err := newReport(&out)
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, rep.close())
		require.NoError(t, os.Remove(rep.log.Name()))
	})
	return rep, &out
}
