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
		file string
		line int
		text string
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
)

func (c *checker) analyzerFindings(ctx context.Context, files []string) ([]string, error) {
	exe, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("finding the go-gates executable: %w", err)
	}
	args := slices.Concat([]string{"vet", "-vettool=" + exe, "-json"}, c.buildFlags(), c.pkgs)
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
	return c.render(ctx, diagnostics, files)
}

func decodeVet(r io.Reader) ([]vetDiagnostic, error) {
	var diagnostics []vetDiagnostic
	decoder := json.NewDecoder(r)
	for {
		var packages map[string]map[string][]vetDiagnostic
		err := decoder.Decode(&packages)
		if errors.Is(err, io.EOF) {
			return diagnostics, nil
		}
		if err != nil {
			return nil, err
		}
		for _, analyzers := range packages {
			for _, found := range analyzers {
				diagnostics = append(diagnostics, found...)
			}
		}
	}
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

func (c *checker) render(ctx context.Context, diagnostics []vetDiagnostic, files []string) ([]string, error) {
	inScope := map[string]bool{}
	for _, name := range files {
		inScope[name] = true
	}
	added := addedFilter{
		repo:  c.repo,
		base:  c.opts.base,
		cache: map[string]gitdiff.Lines{},
	}
	seen := map[string]bool{}
	var found []finding
	for _, d := range diagnostics {
		file, line, ok := c.locate(d.Posn)
		if !ok || !inScope[file] {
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
		text := c.formatFinding(d, file, line)
		if !seen[text] {
			seen[text] = true
			found = append(found, finding{
				file: file,
				line: line,
				text: text,
			})
		}
	}
	return sortedTexts(found), nil
}

func sortedTexts(found []finding) []string {
	slices.SortFunc(found, func(a, b finding) int {
		return cmp.Or(cmp.Compare(a.file, b.file), cmp.Compare(a.line, b.line), cmp.Compare(a.text, b.text))
	})
	lines := make([]string, 0, len(found))
	for _, f := range found {
		lines = append(lines, f.text)
	}
	return lines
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

func (c *checker) formatFinding(d vetDiagnostic, file string, line int) string {
	where := fmt.Sprintf("%-4s %s:%d  %s", d.Category, file, line, d.Message)
	if c.opts.waive.has(d.Category) {
		return "WARN  " + where + " (waived by the project)"
	}
	if rules.IsHard(d.Category, c.rules) {
		return "HARD  " + where
	}
	return "WARN  " + where
}

func (c *checker) buildFlags() []string {
	if c.opts.integration {
		return []string{"-tags", "integration"}
	}
	return nil
}

func (c *checker) unreadFindings(ctx context.Context, files []string) ([]string, error) {
	args := []string{"list", "-f", `{{range .IgnoredGoFiles}}{{$.Dir}}/{{.}}{{"\n"}}{{end}}`}
	args = slices.Concat(args, c.buildFlags(), c.pkgs)
	out, err := c.capture(ctx, "go", args...)
	if err != nil {
		return nil, fmt.Errorf("listing the files a build constraint excludes: %w\n%s", err, out)
	}
	inScope := map[string]bool{}
	for _, name := range files {
		inScope[name] = true
	}
	var lines []string
	paths := strings.SplitSeq(out, "\n")
	for path := range paths {
		rel, err := filepath.Rel(c.root, path)
		if path == "" || err != nil || !inScope[filepath.ToSlash(rel)] {
			continue
		}
		lines = append(lines, fmt.Sprintf(
			"WARN  %-4s %s:1  not read by the analyzers: a build constraint excludes it (S15, S17 and S18 were not checked)",
			"SKIP", filepath.ToSlash(rel),
		))
	}
	return lines, nil
}
