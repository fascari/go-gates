package gates

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

const (
	excerptLines = 40
	noLimit      = 0
	indent       = "           "

	statusPass    = "PASS"
	statusFail    = "FAIL"
	statusWarn    = "WARN"
	statusSkipped = "SKIPPED"
	statusNotRun  = "NOT RUN"
)

type (
	Failure struct {
		Title  string
		Output string
	}

	report struct {
		out     io.Writer
		log     *os.File
		now     func() time.Time
		began   time.Time
		started time.Time
		failed  int
		skipped int
		notRun  int

		failures  []Failure
		unchecked []string
		// unenforced holds what fails the run although the CI of the project does not ask for it.
		unenforced []Failure
	}
)

func newReport(out io.Writer) (*report, error) {
	log, err := os.CreateTemp("", "go-gates.*")
	if err != nil {
		return nil, fmt.Errorf("creating the log file: %w", err)
	}
	return &report{
		out:     out,
		log:     log,
		now:     time.Now,
		began:   time.Now(),
		started: time.Now(),
	}, nil
}

func (r *report) close() error {
	return r.log.Close()
}

// start sets the time that the duration of the next gate counts from.
func (r *report) start() {
	r.started = r.now()
}

func (r *report) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(r.out, format, args...)
}

// line goes to the output and to the log.
func (r *report) line(text string) {
	r.printf("%s\n", text)
	r.logLine(text)
}

func (r *report) logLine(text string) {
	_, _ = fmt.Fprintln(r.log, text)
}

// conclusion ends a gate or a project check, and the next one counts its time from here.
func (r *report) conclusion(status, title string) {
	r.line(fmt.Sprintf("%-8s %s [%s]", status, title, seconds(r.now().Sub(r.started))))
	r.start()
}

func seconds(d time.Duration) string {
	return fmt.Sprintf("%.1fs", d.Seconds())
}

func (r *report) header(lines ...string) {
	for _, text := range lines {
		r.line(text)
	}
	r.logLine("setup [" + seconds(r.now().Sub(r.began)) + "]")
}

func (r *report) pass(title string) {
	r.conclusion(statusPass, title)
}

func (r *report) passWithFindings(title, output string) {
	r.pass(title)
	r.detail(output, noLimit)
}

func (r *report) skip(title string) {
	r.skipped++
	r.conclusion(statusSkipped, title)
}

func (r *report) warn(text string) {
	r.line(fmt.Sprintf("%-8s %s", statusWarn, text))
}

func (r *report) fail(title, output string) {
	r.failWithLimit(title, output, excerptLines)
	r.failures = append(r.failures, Failure{
		Title:  title,
		Output: output,
	})
}

// failUnenforced fails the run like fail does, and keeps the findings apart for the hook.
func (r *report) failUnenforced(title, output string) {
	r.failWithLimit(title, output, excerptLines)
	r.unenforced = append(r.unenforced, Failure{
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
	r.conclusion(statusFail, title)
	r.detail(output, limit)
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
	r.conclusion(statusWarn, title+" (waived by the project)")
	r.detail(output, excerptLines)
}

func (r *report) notRunInCI(name string) {
	r.notRun++
	r.line(fmt.Sprintf("%-8s CI check: %s (runs only in CI)", statusNotRun, name))
}

func (r *report) interrupted() {
	r.failed++
	r.line("go-gates: interrupted, the remaining gates did not run")
}

// detail prints the first lines of an output, and the log keeps all of it.
func (r *report) detail(output string, limit int) {
	if output == "" {
		return
	}
	r.logLine(output + "\n")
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
	r.line(fmt.Sprintf("== go-gates: %d failed gate(s), %d skipped, %d CI-only check(s) not run, took %s, full output in %s ==",
		r.failed, r.skipped, r.notRun, seconds(r.now().Sub(r.began)), r.log.Name()))
}
