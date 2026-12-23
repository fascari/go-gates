package hook

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/fascari/go-gates/internal/gates"
)

const (
	maxLinesPerGate = 20
	maxLines        = 60
	maxLineLength   = 300
)

var (
	passedPackage = regexp.MustCompile(`^(ok|\?)\s+\t?\S+`)
)

type (
	// answer is the JSON the harness reads. The zero value stands for silence.
	answer struct {
		Decision      string `json:"decision,omitempty"`
		Reason        string `json:"reason,omitempty"`
		SystemMessage string `json:"systemMessage,omitempty"`
	}
)

func blocked(remaining string) answer {
	return answer{
		Decision: "block",
		Reason:   "go-gates failed. Fix this before stopping:\n" + remaining,
	}
}

func released(remaining string) answer {
	return answer{
		SystemMessage: "go-gates still fails and the agent stopped anyway. What remains:\n" + remaining,
	}
}

func notVerified(err error) answer {
	if err == nil {
		return answer{}
	}
	return answer{
		SystemMessage: "go-gates verified nothing, so treat this change as not checked: " + err.Error(),
	}
}

func uncheckedError(verdict gates.Verdict) error {
	return errors.New(bounded(verdict.Unchecked, verdict.Log))
}

func remaining(verdict gates.Verdict) string {
	outputs := make([]string, 0, len(verdict.Failures))
	for _, failure := range verdict.Failures {
		outputs = append(outputs, "FAIL "+failure.Title+"\n"+failure.Output)
	}
	return bounded(outputs, verdict.Log)
}

func bounded(outputs []string, log string) string {
	var text strings.Builder
	left := maxLines
	omitted := 0
	for _, output := range outputs {
		lines := usefulLines(output)
		// The first line names the gate, so it stays even when the budget ran out.
		shown := max(1, min(len(lines), maxLinesPerGate, left))
		for _, line := range lines[:shown] {
			_, _ = fmt.Fprintf(&text, "%s\n", shortened(line))
		}
		left -= shown
		omitted += len(lines) - shown
	}
	if omitted > 0 {
		_, _ = fmt.Fprintf(&text, "%d more line(s) left out. ", omitted)
	}
	_, _ = fmt.Fprintf(&text, "Full output in %s", log)
	return text.String()
}

func usefulLines(output string) []string {
	var kept []string
	lines := strings.SplitSeq(output, "\n")
	for line := range lines {
		if strings.TrimSpace(line) != "" && !passedPackage.MatchString(line) {
			kept = append(kept, line)
		}
	}
	return kept
}

func shortened(line string) string {
	if len(line) <= maxLineLength {
		return line
	}
	return strings.ToValidUTF8(line[:maxLineLength], "") + "..."
}
