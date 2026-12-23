package gitdiff

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	head = "HEAD"
)

var (
	hunkHeader = regexp.MustCompile(`(?m)^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

	ErrNoWorkTree = errors.New("is not inside a git work tree")
	ErrNoCommits  = errors.New("has no commits yet")
)

type (
	Repo struct {
		dir string
	}

	Lines struct {
		all bool
		set map[int]bool
	}
)

func Open(dir string) Repo {
	return Repo{dir: dir}
}

func (r Repo) RequireHistory(ctx context.Context) error {
	_, err := r.git(ctx, "rev-parse", "--is-inside-work-tree")
	if exitedWith(err, 128) {
		return ErrNoWorkTree
	}
	if err != nil {
		return fmt.Errorf("locating the git work tree: %w", err)
	}
	_, err = r.git(ctx, "rev-parse", "--verify", "--quiet", head)
	if exitedWith(err, 1) {
		return ErrNoCommits
	}
	if err != nil {
		return fmt.Errorf("reading HEAD: %w", err)
	}
	return nil
}

func (r Repo) CheckBase(ctx context.Context, base string) error {
	_, err := r.git(ctx, "rev-parse", "--verify", "--quiet", base+"^{commit}")
	if exitedWith(err, 1) {
		return fmt.Errorf("%s is not a commit in %s; fetch it or pass a valid ref", base, r.dir)
	}
	if err != nil {
		return fmt.Errorf("checking %s: %w", base, err)
	}
	_, err = r.git(ctx, "merge-base", base, head)
	if exitedWith(err, 1) {
		return fmt.Errorf("%s shares no history with HEAD", base)
	}
	if err != nil {
		return fmt.Errorf("finding the merge base of %s: %w", base, err)
	}
	return nil
}

func exitedWith(err error, code int) bool {
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	return ok && exitErr.ExitCode() == code
}

// ChangedFiles names removed files too, so a caller that reads them checks that they exist.
func (r Repo) ChangedFiles(ctx context.Context, base string) ([]string, error) {
	against := []string{head}
	if base != "" {
		against = []string{"--merge-base", base}
	}
	args := slices.Concat(
		[]string{"diff", "--relative", "-z", "--name-only", "--no-renames", "--no-ext-diff", "--diff-filter=ADMRT"},
		against,
	)
	tracked, err := r.git(ctx, args...)
	if err != nil {
		return nil, fmt.Errorf("listing changed files: %w", err)
	}
	untracked, err := r.git(ctx, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return nil, fmt.Errorf("listing untracked files: %w", err)
	}
	var files []string
	names := strings.SplitSeq(tracked+untracked, "\x00")
	for name := range names {
		if name != "" {
			files = append(files, name)
		}
	}
	slices.Sort(files)
	return slices.Compact(files), nil
}

func (r Repo) AddedLines(ctx context.Context, base, file string) (Lines, error) {
	mergeBase, err := r.MergeBase(ctx, base)
	if err != nil {
		return Lines{}, err
	}
	tracked, err := r.listed(ctx, "ls-files", "--", file)
	if err != nil {
		return Lines{}, err
	}
	known, err := r.listed(ctx, "ls-tree", "--name-only", mergeBase, "--", file)
	if err != nil {
		return Lines{}, err
	}
	if !tracked || !known {
		return Lines{all: true}, nil
	}
	diff, err := r.git(ctx, "diff", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames",
		"--merge-base", base, "--", file)
	if err != nil {
		return Lines{}, fmt.Errorf("diffing %s: %w", file, err)
	}
	return parseHunks(diff), nil
}

func (r Repo) MergeBase(ctx context.Context, base string) (string, error) {
	out, err := r.git(ctx, "merge-base", base, head)
	if err != nil {
		return "", fmt.Errorf("finding the merge base of %s: %w", base, err)
	}
	return strings.TrimSpace(out), nil
}

// FileAt returns false when the commit does not hold the file.
func (r Repo) FileAt(ctx context.Context, commit, file string) (string, bool, error) {
	known, err := r.listed(ctx, "ls-tree", "--name-only", commit, "--", file)
	if err != nil || !known {
		return "", false, err
	}
	text, err := r.git(ctx, "show", "--no-textconv", commit+":./"+file)
	if err != nil {
		return "", false, fmt.Errorf("reading %s at %s: %w", file, commit, err)
	}
	return text, true, nil
}

func (r Repo) LastCommitDate(ctx context.Context, path string) (string, error) {
	out, err := r.git(ctx, "log", "-1", "--no-show-signature", "--format=%cs", "--", path)
	if err != nil {
		return "", fmt.Errorf("reading the history of %s: %w", path, err)
	}
	return strings.TrimSpace(out), nil
}

func (l Lines) Has(line int) bool {
	return l.all || l.set[line]
}

func parseHunks(diff string) Lines {
	lines := Lines{set: map[int]bool{}}
	hunks := hunkHeader.FindAllStringSubmatch(diff, -1)
	for _, m := range hunks {
		start, _ := strconv.Atoi(m[1])
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		for i := range count {
			lines.set[start+i] = true
		}
	}
	return lines
}

func (r Repo) listed(ctx context.Context, args ...string) (bool, error) {
	out, err := r.git(ctx, args...)
	return strings.TrimSpace(out) != "", err
}

func (r Repo) git(ctx context.Context, args ...string) (string, error) {
	//nolint:gosec // G204: the arguments are built by this package from a ref and a path
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = r.dir
	// git diff may rewrite .git/index to refresh it, and go-gates never writes to the project.
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %s: %w", strings.Join(args, " "), strings.TrimSpace(stderr.String()), err)
	}
	return stdout.String(), nil
}
