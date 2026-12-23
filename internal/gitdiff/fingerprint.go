package gitdiff

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Fingerprint identifies HEAD and every uncommitted file of the whole repository, except the ignored ones.
func (r Repo) Fingerprint(ctx context.Context) (string, error) {
	top, err := r.git(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("finding the top of the work tree: %w", err)
	}
	whole := Open(strings.TrimSuffix(top, "\n"))
	hash := sha256.New()
	commands := [][]string{
		{"rev-parse", head},
		{"diff", "--binary", "--no-color", "--no-ext-diff", "--no-textconv", "--no-renames", head},
	}
	for _, command := range commands {
		out, err := whole.git(ctx, command...)
		if err != nil {
			return "", fmt.Errorf("reading the state of the work tree: %w", err)
		}
		_, _ = fmt.Fprintf(hash, "%d\n%s", len(out), out)
	}
	untracked, err := whole.git(ctx, "ls-files", "-z", "--others", "--exclude-standard")
	if err != nil {
		return "", fmt.Errorf("listing untracked files: %w", err)
	}
	names := strings.FieldsFunc(untracked, func(r rune) bool {
		return r == 0
	})
	for _, name := range names {
		if err := addFile(hash, whole.dir, name); err != nil {
			return "", err
		}
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func addFile(hash io.Writer, dir, name string) error {
	path := filepath.Join(dir, name)
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("reading an untracked file: %w", err)
	}
	_, _ = fmt.Fprintf(hash, "%q %s %d\n", name, info.Mode(), info.Size())
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(path)
		_, _ = fmt.Fprintf(hash, "%q\n", target)
		return err
	}
	if !info.Mode().IsRegular() {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("reading an untracked file: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()
	_, err = io.Copy(hash, file)
	return err
}
