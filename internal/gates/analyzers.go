package gates

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/fascari/go-gates/internal/rules"
)

var (
	vetPosition = regexp.MustCompile(`^(.*):(\d+):(\d+)$`)
)

type (
	finding struct {
		file     string
		line     int
		category string
		message  string
		detail   string
		hard     bool
		waived   bool
		// existing marks a violation the change did not make, which no longer fails the gate.
		existing bool
	}

	vetDiagnostic struct {
		Posn     string       `json:"posn"`
		Category string       `json:"category"`
		Message  string       `json:"message"`
		Related  []vetRelated `json:"related"`
	}

	vetRelated struct {
		Posn    string `json:"posn"`
		End     string `json:"end"`
		Message string `json:"message"`
	}

	analyzerResult struct {
		diagnostics []vetDiagnostic
		failure     string
	}
)

func (c *checker) analyzerFindings(ctx context.Context, scope map[string]bool) ([]finding, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("finding the go-gates executable: %w", err)
	}
	vet := []string{"vet", "-vettool=" + exe, "-json"}
	args := slices.Concat(vet, rules.DomainsArguments(c.opts.domains), c.tagFlags(), c.stylePackages())
	cmd := c.command(ctx, "go", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("style analyzers could not run: %w\n%s", err, strings.TrimSpace(stderr.String()))
	}
	diagnostics, err := decodeVet(&stdout)
	if err != nil {
		return nil, fmt.Errorf("reading the style analyzers output: %w", err)
	}
	return c.render(ctx, diagnostics, scope)
}

func decodeVet(r io.Reader) ([]vetDiagnostic, error) {
	var diagnostics []vetDiagnostic
	var failures []string
	decoder := json.NewDecoder(r)
	for {
		var packages map[string]map[string]analyzerResult
		err := decoder.Decode(&packages)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		for pkg, analyzers := range packages {
			for name, result := range analyzers {
				if result.failure != "" {
					failures = append(failures, fmt.Sprintf("analyzer %s failed on %s: %s", name, pkg, result.failure))
				}
				diagnostics = append(diagnostics, result.diagnostics...)
			}
		}
	}
	if len(failures) > 0 {
		slices.Sort(failures)
		return nil, errors.New(strings.Join(failures, "\n"))
	}
	return diagnostics, nil
}

func (r *analyzerResult) UnmarshalJSON(data []byte) error {
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) {
		return json.Unmarshal(data, &r.diagnostics)
	}
	var failed struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(data, &failed); err != nil {
		return err
	}
	r.failure = failed.Error
	return nil
}

func (c *checker) render(ctx context.Context, diagnostics []vetDiagnostic, scope map[string]bool) ([]finding, error) {
	past := c.newHistory()
	// A package is read again with its tests, so the same finding may come twice.
	seen := map[finding]bool{}
	var found []finding
	for _, d := range diagnostics {
		file, line, ok := c.locate(d.Posn)
		if !ok || !c.isInScope(d.Category, file, scope) {
			continue
		}
		f := c.classify(d, file, line)
		if seen[f] {
			continue
		}
		seen[f] = true
		var err error
		if f, err = c.judge(ctx, past, f, c.causesOf(d)); err != nil {
			return nil, err
		}
		if !f.existing || !c.opts.addedOnly {
			found = append(found, f)
		}
	}
	slices.SortFunc(found, compareFindings)
	return found, nil
}

func (c *checker) isInScope(code, file string, scope map[string]bool) bool {
	return scope[file] || (code == rules.CodeUnpaired && slices.Contains(c.change.widowed, file))
}

// judge asks the history only when the answer matters, since each file costs some git commands.
func (c *checker) judge(ctx context.Context, past history, f finding, causes []cause) (finding, error) {
	matters := c.opts.addedOnly || (f.hard && !c.opts.all)
	if !matters {
		return f, nil
	}
	isNew, err := past.makes(ctx, f, causes)
	f.existing = !isNew
	f.hard = isNew && f.hard
	return f, err
}

// causesOf falls back to the reported line for a rule that names no other.
func (c *checker) causesOf(d vetDiagnostic) []cause {
	related := d.Related
	if len(related) == 0 {
		related = []vetRelated{
			{
				Posn: d.Posn,
				End:  d.Posn,
			},
		}
	}
	var causes []cause
	for _, r := range related {
		file, from, ok := c.locate(r.Posn)
		_, to, ends := c.locate(r.End)
		if ok && ends {
			causes = append(causes, cause{
				file:      file,
				from:      from,
				to:        to,
				isRemoval: r.Message == rules.CauseRemoval,
			})
		}
	}
	return causes
}

func compareFindings(a, b finding) int {
	return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line), cmp.Compare(a.String(), b.String()))
}

func (c *checker) locate(posn string) (file string, line int, ok bool) {
	m := vetPosition.FindStringSubmatch(posn)
	if m == nil {
		return "", 0, false
	}
	rel, err := filepath.Rel(c.root, m[1])
	if err != nil {
		return "", 0, false
	}
	line, _ = strconv.Atoi(m[2])
	return filepath.ToSlash(rel), line, true
}

func (c *checker) classify(d vetDiagnostic, file string, line int) finding {
	isWaived := c.opts.waive.has(d.Category)
	detail := ""
	if !rules.HasLineCause(d.Category) && len(d.Related) > 0 {
		detail = d.Related[0].Message
	}
	return finding{
		file:     file,
		line:     line,
		category: d.Category,
		message:  d.Message,
		detail:   detail,
		hard:     c.hardCodes[d.Category] && !isWaived,
		waived:   isWaived,
	}
}

func (f finding) String() string {
	return f.position() + "  " + f.message + f.note()
}

func (f finding) note() string {
	switch {
	case f.waived:
		return " (waived by the project)"
	case f.existing:
		return " (existing code)"
	default:
		return ""
	}
}

func (f finding) position() string {
	level := "WARN"
	if f.hard {
		level = "HARD"
	}
	return fmt.Sprintf("%s  %-4s %s:%d", level, f.category, f.file, f.line)
}

func (c *checker) unreadFindings(ctx context.Context, scope map[string]bool) ([]finding, error) {
	if len(scope) == 0 {
		return nil, nil
	}
	args := []string{"list", "-f", `{{range .IgnoredGoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}`}
	args = slices.Concat(args, c.tagFlags(), c.pkgs)
	out, err := c.capture(ctx, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("listing the files a build constraint excludes: %w\n%s", err, out)
	}
	var found []finding
	paths := strings.SplitSeq(out, "\n")
	for path := range paths {
		rel, err := filepath.Rel(c.root, path)
		if path == "" || err != nil || !scope[filepath.ToSlash(rel)] {
			continue
		}
		found = append(found, finding{
			file:     filepath.ToSlash(rel),
			line:     1,
			category: "SKIP",
			message:  "not read by the analyzers: a build constraint excludes it, so the style rules were not checked",
		})
	}
	return found, nil
}
