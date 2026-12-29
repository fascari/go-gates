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
	"slices"
	"strconv"
	"time"

	"github.com/fascari/go-gates/internal/gitdiff"
)

type (
	StartOf func(top string) (gitdiff.Snapshot, bool)

	Setup struct {
		Assets  Assets
		StartOf StartOf
	}

	Project struct {
		checker *checker
	}

	Verdict struct {
		Failures   []Failure
		Unchecked  []string
		Unenforced []Failure
		Log        string
	}
)

func Open(ctx context.Context, root string, setup Setup) (Project, bool, error) {
	c := &checker{
		began: time.Now(),
		opts: options{
			root:      root,
			rootGiven: true,
		},
		assets:  setup.Assets,
		startOf: setup.StartOf,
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
	parts := []string{c.root, base, tree, program, lint, c.configText, strconv.FormatBool(c.isNarrowed)}
	sum := sha256.Sum256(fmt.Appendf(nil, "%q", slices.Concat(parts, c.names)))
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
