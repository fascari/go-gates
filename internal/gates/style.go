package gates

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

func (c *checker) styleGate(ctx context.Context) {
	files, err := c.styleFiles()
	if err != nil {
		c.rep.fail("style rules", err.Error())
		return
	}
	var lines []string
	if len(files) > 0 {
		lines, err = c.findings(ctx, files)
	}
	if err != nil {
		c.rep.fail("style rules", strings.Join(append(lines, err.Error()), "\n"))
		return
	}
	hard, soft := countLevels(lines)
	title := fmt.Sprintf("style rules (%d hard, %d warn, %d file(s) checked)", hard, soft, len(files))
	details := strings.Join(lines, "\n")
	if hard > 0 {
		c.rep.fail(title, details)
		return
	}
	c.rep.passWithFindings(title, details)
}

func (c *checker) styleFiles() ([]string, error) {
	names := c.files
	if c.opts.all {
		walked, err := walkGoFiles(c.root)
		if err != nil {
			return nil, fmt.Errorf("listing Go files: %w", err)
		}
		names = walked
	}
	var files []string
	for _, name := range names {
		if !isGenerated(c.root, name) {
			files = append(files, name)
		}
	}
	return files, nil
}

func (c *checker) findings(ctx context.Context, files []string) ([]string, error) {
	scripted, err := c.scriptFindings(ctx, files)
	if err != nil {
		return nil, err
	}
	analyzed, err := c.analyzerFindings(ctx, files)
	if err != nil {
		return scripted, err
	}
	unread, err := c.unreadFindings(ctx, files)
	if err != nil {
		return slices.Concat(scripted, analyzed), err
	}
	return slices.Concat(scripted, analyzed, unread), nil
}

func countLevels(lines []string) (hard, soft int) {
	for _, line := range lines {
		if strings.HasPrefix(line, "HARD") {
			hard++
		}
	}
	return hard, len(lines) - hard
}
