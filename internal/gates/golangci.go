package gates

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

type (
	golangciConfig struct {
		args  []string
		label string
		dir   string
	}
)

func (g golangciConfig) close() {
	if g.dir != "" {
		_ = os.RemoveAll(g.dir)
	}
}

func (c *checker) golangciGate(ctx context.Context) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		c.rep.skip("lint (golangci-lint not installed)")
		return
	}
	cfg, err := c.selectGolangci(ctx)
	if err != nil {
		c.rep.fail("lint (golangci-lint)", err.Error())
		return
	}
	defer cfg.close()
	title := "lint (golangci-lint, " + cfg.label + ")"
	out, err := c.capture(ctx, "golangci-lint", c.golangciArgs(cfg)...)
	out = strings.ReplaceAll(out, c.root+string(filepath.Separator), "")
	switch {
	case err == nil:
		c.rep.pass(title)
	case c.opts.waive.has(waiveWholeGolangci):
		c.rep.waived(title, withError(out, err))
	default:
		c.rep.fail(title, withError(out, err))
	}
}

func (c *checker) golangciArgs(cfg golangciConfig) []string {
	args := slices.Concat([]string{"run", "--path-mode", "abs"}, cfg.args)
	linters := c.opts.waive.linters()
	for _, linter := range linters {
		args = append(args, "-D", linter)
	}
	if !c.opts.all {
		args = append(args, "--new-from-merge-base", cmp.Or(c.opts.base, "HEAD"))
	}
	return append(args, c.pkgs...)
}

func (c *checker) selectGolangci(ctx context.Context) (golangciConfig, error) {
	if _, err := c.capture(ctx, "golangci-lint", "config", "path"); err == nil {
		return golangciConfig{
			label: "project config",
		}, nil
	}
	user := userGolangciPath()
	if _, err := os.Stat(user); err == nil {
		return golangciConfig{
			args:  []string{"-c", user},
			label: "user config",
		}, nil
	}
	return c.kitGolangci()
}

func userGolangciPath() string {
	dir := os.Getenv("AGENT_SKILLS_CONFIG_DIR")
	if dir == "" {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config", "agent-skills")
	}
	return filepath.Join(dir, "golangci.yml")
}

func (c *checker) kitGolangci() (golangciConfig, error) {
	dir, err := os.MkdirTemp("", "go-gates-config.*")
	if err != nil {
		return golangciConfig{}, fmt.Errorf("creating the directory for the kit golangci config: %w", err)
	}
	path := filepath.Join(dir, "golangci.example.yml")
	if err := os.WriteFile(path, []byte(c.assets.KitGolangci), 0o600); err != nil {
		_ = os.RemoveAll(dir)
		return golangciConfig{}, fmt.Errorf("writing the kit golangci config: %w", err)
	}
	return golangciConfig{
		args:  []string{"-c", path},
		label: "kit config",
		dir:   dir,
	}, nil
}
