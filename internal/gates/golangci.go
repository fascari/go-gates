package gates

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	exitNoConfigFile = 6

	flagPathMode = "--path-mode"
)

type (
	golangciConfig struct {
		args  []string
		label string
		dir   string
		help  string
	}
)

func (g golangciConfig) lists(flag string) bool {
	return strings.Contains(g.help, flag)
}

func (g golangciConfig) close() {
	if g.dir != "" {
		_ = os.RemoveAll(g.dir)
	}
}

func (c *checker) golangciGate(ctx context.Context) {
	if _, err := exec.LookPath(c.resolve("golangci-lint")); err != nil {
		c.rep.skip("lint (golangci-lint not installed)")
		return
	}
	cfg, err := c.selectGolangci(ctx)
	if err != nil {
		c.rep.fail("lint (golangci-lint)", err.Error())
		return
	}
	defer cfg.close()
	cfg.help = c.runHelp(ctx)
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

func reportFormats() []string {
	return []string{"checkstyle", "code-climate", "html", "json", "junit-xml", "sarif", "tab", "teamcity"}
}

func (c *checker) golangciArgs(cfg golangciConfig) []string {
	args := []string{"run", "--fix=false", "--modules-download-mode=" + c.modulesMode()}
	if cfg.lists(flagPathMode) {
		args = append(args, flagPathMode, "abs")
	}
	for _, format := range reportFormats() {
		flag := "--output." + format + ".path"
		if cfg.lists(flag) {
			args = append(args, flag+"="+os.DevNull)
		}
	}
	args = slices.Concat(args, cfg.args)
	linters := c.opts.waive.linters()
	for _, linter := range linters {
		args = append(args, "-D", linter)
	}
	if !c.opts.all {
		args = append(args, "--new-from-merge-base", cmp.Or(c.opts.base, "HEAD"))
	}
	return append(args, c.pkgs...)
}

func (c *checker) runHelp(ctx context.Context) string {
	help, err := c.capture(ctx, "golangci-lint", "run", "--help")
	if err != nil {
		return ""
	}
	return help
}

func (c *checker) modulesMode() string {
	_, err := os.Stat(filepath.Join(c.root, "vendor", "modules.txt"))
	if err != nil {
		return "readonly"
	}
	return "vendor"
}

func (c *checker) selectGolangci(ctx context.Context) (golangciConfig, error) {
	out, err := c.capture(ctx, "golangci-lint", "config", "path")
	if err == nil {
		return golangciConfig{
			label: "project config",
		}, nil
	}
	if exit, isExit := errors.AsType[*exec.ExitError](err); !isExit || exit.ExitCode() != exitNoConfigFile {
		return golangciConfig{}, fmt.Errorf("reading the golangci-lint config: %w\n%s", err, out)
	}
	if user := userGolangciPath(); user != "" {
		if _, err := os.Stat(user); err == nil {
			return golangciConfig{
				args:  []string{"-c", user},
				label: "user config",
			}, nil
		}
	}
	return c.kitGolangci()
}

func userGolangciPath() string {
	dir := skillsConfigDir()
	if dir == "" {
		return ""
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
