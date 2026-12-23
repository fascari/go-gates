package gates

import (
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	excerptLines = 40
	noLimit      = 0
	indent       = "           "
)

type (
	Failure struct {
		Title  string
		Output string
	}

	report struct {
		out       io.Writer
		log       *os.File
		failed    int
		skipped   int
		notRun    int
		failures  []Failure
		unchecked []string
	}
)

func newReport(out io.Writer) (*report, error) {
	log, err := os.CreateTemp("", "go-gates.*")
	if err != nil {
		return nil, fmt.Errorf("creating the log file: %w", err)
	}
	return &report{
		out: out,
		log: log,
	}, nil
}

func (r *report) close() error {
	return r.log.Close()
}

func (r *report) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(r.out, format, args...)
}

func (r *report) pass(title string) {
	r.printf("PASS     %s\n", title)
}

func (r *report) passWithFindings(title, output string) {
	r.pass(title)
	r.record(title, output)
	r.excerpt(output, noLimit)
}

func (r *report) skip(title string) {
	r.skipped++
	r.printf("SKIPPED  %s\n", title)
}

func (r *report) warn(text string) {
	r.printf("WARN     %s\n", text)
}

func (r *report) fail(title, output string) {
	r.failWithLimit(title, output, excerptLines)
	r.failures = append(r.failures, Failure{
		Title:  title,
		Output: output,
	})
}

// failOnFindings keeps the findings that fail the gate apart from the warnings printed with them.
func (r *report) failOnFindings(title, output, hard string) {
	r.failWithLimit(title, output, noLimit)
	r.failures = append(r.failures, Failure{
		Title:  title,
		Output: hard,
	})
}

// cannotCheck fails the run like fail does, for a gate that could not judge the change.
func (r *report) cannotCheck(title, reason string) {
	r.failWithLimit(title, reason, excerptLines)
	r.unchecked = append(r.unchecked, title+": "+reason)
}

func (r *report) failWithLimit(title, output string, limit int) {
	r.failed++
	r.printf("FAIL     %s\n", title)
	r.record(title, output)
	r.excerpt(output, limit)
}

func (r *report) conclude(title, output string, err error) {
	switch {
	case err == nil:
		r.pass(title)
	case exited(err):
		r.fail(title, withError(output, err))
	default:
		r.cannotCheck(title, withError(output, err))
	}
}

func (r *report) waived(title, output string) {
	r.printf("WARN     %s (waived by the project)\n", title)
	r.record(title, output)
	r.excerpt(output, excerptLines)
}

func (r *report) notRunInCI(name string) {
	r.notRun++
	r.printf("NOT RUN  CI check: %s (runs only in CI)\n", name)
}

func (r *report) interrupted() {
	r.failed++
	r.printf("go-gates: interrupted, the remaining gates did not run\n")
}

func (r *report) record(title, output string) {
	_, _ = fmt.Fprintf(r.log, "== %s\n%s\n\n", title, output)
}

func (r *report) excerpt(output string, limit int) {
	if output == "" {
		return
	}
	lines := strings.Split(output, "\n")
	omitted := 0
	if limit > 0 && len(lines) > limit {
		omitted = len(lines) - limit
		lines = lines[:limit]
	}
	for _, line := range lines {
		r.printf("%s%s\n", indent, line)
	}
	if omitted > 0 {
		r.printf("%s... %d more line(s) in the log\n", indent, omitted)
	}
}

func (r *report) summary() {
	r.printf("== go-gates: %d failed gate(s), %d skipped, %d CI-only check(s) not run, full output in %s ==\n",
		r.failed, r.skipped, r.notRun, r.log.Name())
}
