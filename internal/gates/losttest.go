package gates

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/fascari/go-gates/internal/testloss"
)

const (
	codeLostTest = "S34"
)

// lostTests reads the history, not a package, so it is no analyzer. Without a commit to compare with it finds nothing.
func (c *checker) lostTests(ctx context.Context) ([]finding, error) {
	hasHistory := c.repo.RequireHistory(ctx) == nil
	if !hasHistory {
		return nil, nil
	}
	files, err := c.changedTestFiles(ctx)
	if err != nil {
		return nil, err
	}
	var found []finding
	losses := testloss.Compare(files)
	for _, loss := range losses {
		found = append(found, finding{
			file:     loss.File,
			line:     loss.Line,
			category: codeLostTest,
			message:  loss.Message + "; keep it, or say why it is gone",
			waived:   c.opts.waive.has(codeLostTest),
		})
	}
	return found, nil
}

func (c *checker) changedTestFiles(ctx context.Context) ([]testloss.File, error) {
	names, err := c.repo.ChangedFiles(ctx, c.opts.base)
	if err != nil {
		return nil, err
	}
	commit := "HEAD"
	if c.opts.base != "" {
		if commit, err = c.repo.MergeBase(ctx, c.opts.base); err != nil {
			return nil, err
		}
	}
	var files []testloss.File
	for _, name := range names {
		if !strings.HasSuffix(name, "_test.go") || inSkippedDir(c.root, name) || isIgnoredByGo(name) {
			continue
		}
		before, _, err := c.repo.FileAt(ctx, commit, name)
		if err != nil {
			return nil, err
		}
		after, err := readIfRegular(filepath.Join(c.root, name))
		if err != nil {
			return nil, err
		}
		files = append(files, testloss.File{
			Name:   name,
			Before: before,
			After:  after,
		})
	}
	return files, nil
}

func readIfRegular(path string) (string, error) {
	if !isRegularFile(path) {
		return "", nil
	}
	text, err := os.ReadFile(path)
	return string(text), err
}
