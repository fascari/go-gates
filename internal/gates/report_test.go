package gates

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"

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
	require.Equal(t, 1+excerptLines, strings.Count(out.String(), "\n"))
	require.Contains(t, out.String(), "FAIL     vet\n"+indent+"problem 0\n")
	require.NotContains(t, out.String(), "problem 40")
	logged, err := os.ReadFile(rep.log.Name())
	require.NoError(t, err)
	require.Contains(t, string(logged), "problem 59")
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
