package gates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	findingLine = regexp.MustCompile(`^(HARD|WARN)\s`)
)

func (c *checker) scriptFindings(ctx context.Context, files []string) ([]string, error) {
	dir, err := os.MkdirTemp("", "go-gates-style.*")
	if err != nil {
		return nil, fmt.Errorf("creating the directory for the style script: %w", err)
	}
	defer func() {
		_ = os.RemoveAll(dir)
	}()
	script := filepath.Join(dir, "style-greps.sh")
	if err := os.WriteFile(script, []byte(c.assets.StyleGreps), 0o600); err != nil {
		return nil, fmt.Errorf("writing the style script: %w", err)
	}
	args := []string{script, "--root", ".", "--waive", c.opts.waive.String()}
	if c.opts.addedOnly {
		args = append(args, "--added", c.opts.base)
	}
	out, err := c.capture(ctx, "bash", slices.Concat(args, files)...)
	exitErr, isExit := errors.AsType[*exec.ExitError](err)
	foundViolations := isExit && exitErr.ExitCode() == 1
	if err != nil && !foundViolations {
		return nil, fmt.Errorf("style-greps.sh: %w: %s", err, out)
	}
	var lines []string
	outLines := strings.SplitSeq(out, "\n")
	for line := range outLines {
		if findingLine.MatchString(line) {
			lines = append(lines, line)
		}
	}
	return lines, nil
}
