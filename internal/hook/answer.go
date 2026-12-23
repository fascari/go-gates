package hook

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/fascari/go-gates/internal/gates"
)

const (
	maxLinesPerGate = 20
	maxLines        = 60
	maxLineLength   = 300

	leaveAlone = "Leave these alone and report them to the user, because the CI of the project does not enforce them:\n"
)

var (
	passedPackage = regexp.MustCompile(`^(ok|\?)\s+\t?\S+`)
	position      = regexp.MustCompile(`:\d+(:\d+)?:`)
)

type (
	// answer is the JSON the harness reads. The zero value stands for silence.
	answer struct {
		Decision      string `json:"decision,omitempty"`
		Reason        string `json:"reason,omitempty"`
		SystemMessage string `json:"systemMessage,omitempty"`
	}

	// advice is what the user should know about a change that passed. The zero value is nothing to say.
	advice struct {
		Text string `json:"text"`
		// Set identifies the findings, whatever the log and the lines they are on.
		Set string `json:"set"`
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

func adviseUser(given advice) answer {
	return answer{
		SystemMessage: "go-gates passed. Its default lint config, not the one of the project, also found this, " +
			"and the agent was not asked to fix it:\n" + given.Text,
	}
}

func adviceOn(verdict gates.Verdict) advice {
	if len(verdict.Unenforced) == 0 {
		return advice{}
	}
	outputs := outputsOf("", verdict.Unenforced)
	var found []string
	for _, output := range outputs {
		lines := strings.SplitSeq(position.ReplaceAllString(output, ":"), "\n")
		found = slices.AppendSeq(found, lines)
	}
	slices.Sort(found)
	return advice{
		Text: bounded(outputs, verdict.Log),
		Set:  nameOf(found...),
	}
}

func uncheckedError(verdict gates.Verdict) error {
	return errors.New(bounded(slices.Concat(verdict.Unchecked, outputsOf(leaveAlone, verdict.Unenforced)), verdict.Log))
}

func remaining(verdict gates.Verdict) string {
	outputs := slices.Concat(outputsOf("FAIL ", verdict.Failures), outputsOf(leaveAlone, verdict.Unenforced))
	return bounded(outputs, verdict.Log)
}

func outputsOf(prefix string, failures []gates.Failure) []string {
	outputs := make([]string, 0, len(failures))
	for _, failure := range failures {
		outputs = append(outputs, prefix+failure.Title+"\n"+failure.Output)
	}
	return outputs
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
