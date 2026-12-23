package gates

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

type (
	// Project is a module whose repository recorded its Go checks and that has a change to check.
	Project struct {
		checker *checker
	}

	// Verdict passes when it holds no failure and nothing unchecked. Unenforced findings are for the user to judge.
	Verdict struct {
		Failures   []Failure
		Unchecked  []string
		Unenforced []Failure
		Log        string
	}
)

// Open returns false when there is nothing to do: no recorded "## Go" section, or no Go change since the default branch.
func Open(ctx context.Context, root string, assets Assets) (Project, bool, error) {
	c := &checker{
		began: time.Now(),
		opts: options{
			root:      root,
			rootGiven: true,
		},
		assets: assets,
	}
	if err := c.openRoot(); err != nil {
		return Project{}, false, err
	}
	configErr := c.loadRepoConfig(ctx)
	if configErr == nil && !c.adopted {
		return Project{}, false, nil
	}
	if err := c.requireHistory(ctx); err != nil {
		return Project{}, false, err
	}
	// An agent may commit before it stops, and a comparison with HEAD would miss what it committed.
	c.opts.base, _ = c.repo.DefaultBranch(ctx)
	if err := c.scope(ctx); err != nil || !c.hasWork() {
		return Project{}, false, err
	}
	if configErr != nil {
		return Project{}, false, configErr
	}
	if err := c.setUp(ctx); err != nil {
		return Project{}, false, err
	}
	return Project{
		checker: c,
	}, true, c.requireGo(ctx)
}

func (c *checker) requireGo(ctx context.Context) error {
	out, err := c.capture(ctx, "go", "version")
	if err != nil {
		return fmt.Errorf("go cannot run here: %w\n%s", err, out)
	}
	return nil
}

func (p Project) Root() string {
	return p.checker.root
}

func (p Project) Check(ctx context.Context) (Verdict, error) {
	if err := p.checker.check(ctx, io.Discard); err != nil {
		return Verdict{}, err
	}
	rep := p.checker.rep
	return Verdict{
		Failures:   rep.failures,
		Unchecked:  rep.unchecked,
		Unenforced: rep.unenforced,
		Log:        rep.log.Name(),
	}, nil
}

// Fingerprint changes with whatever can change the verdict: the files, go-gates itself and the configs outside the project.
func (p Project) Fingerprint(ctx context.Context) (string, error) {
	c := p.checker
	tree, err := c.repo.Fingerprint(ctx)
	if err != nil {
		return "", err
	}
	base, err := c.repo.MergeBase(ctx, cmp.Or(c.opts.base, "HEAD"))
	if err != nil {
		return "", err
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("finding the go-gates executable: %w", err)
	}
	program, err := hashFile(exe)
	if err != nil {
		return "", err
	}
	lint, err := hashFile(userGolangciPath())
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "%q", []string{c.root, base, tree, program, lint, c.configText}))
	return hex.EncodeToString(sum[:]), nil
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path) //nolint:gosec // G304: reads its own executable or the lint config of the user
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	defer func() {
		_ = file.Close()
	}()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("reading %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
