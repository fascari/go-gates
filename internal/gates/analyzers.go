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

	"github.com/fascari/go-gates/internal/gitdiff"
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
		hard     bool
		waived   bool
	}

	addedFilter struct {
		repo  gitdiff.Repo
		base  string
		cache map[string]gitdiff.Lines
	}

	vetDiagnostic struct {
		Posn     string `json:"posn"`
		Category string `json:"category"`
		Message  string `json:"message"`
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
	args := slices.Concat(vet, rules.DomainsArguments(c.opts.domains), c.buildFlags(), c.pkgs)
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

func (f addedFilter) has(ctx context.Context, file string, line int) (bool, error) {
	lines, known := f.cache[file]
	if !known {
		var err error
		if lines, err = f.repo.AddedLines(ctx, f.base, file); err != nil {
			return false, err
		}
		f.cache[file] = lines
	}
	return lines.Has(line), nil
}

func (c *checker) render(ctx context.Context, diagnostics []vetDiagnostic, scope map[string]bool) ([]finding, error) {
	added := addedFilter{
		repo:  c.repo,
		base:  c.opts.base,
		cache: map[string]gitdiff.Lines{},
	}
	seen := map[finding]bool{}
	var found []finding
	for _, d := range diagnostics {
		file, line, ok := c.locate(d.Posn)
		if !ok || !scope[file] {
			continue
		}
		if c.opts.addedOnly {
			isAdded, err := added.has(ctx, file, line)
			if err != nil {
				return nil, err
			}
			if !isAdded {
				continue
			}
		}
		f := c.classify(d, file, line)
		if !seen[f] {
			seen[f] = true
			found = append(found, f)
		}
	}
	slices.SortFunc(found, compareFindings)
	return found, nil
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
	return finding{
		file:     file,
		line:     line,
		category: d.Category,
		message:  d.Message,
		hard:     c.hardCodes[d.Category] && !isWaived,
		waived:   isWaived,
	}
}

func (f finding) String() string {
	text := f.position() + "  " + f.message
	if f.waived {
		return text + " (waived by the project)"
	}
	return text
}

func (f finding) position() string {
	level := "WARN"
	if f.hard {
		level = "HARD"
	}
	return fmt.Sprintf("%s  %-4s %s:%d", level, f.category, f.file, f.line)
}

func (c *checker) buildFlags() []string {
	if c.opts.integration {
		return []string{"-tags", "integration"}
	}
	return nil
}

func (c *checker) unreadFindings(ctx context.Context, scope map[string]bool) ([]finding, error) {
	args := []string{"list", "-f", `{{range .IgnoredGoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}`}
	args = slices.Concat(args, c.buildFlags(), c.pkgs)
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
