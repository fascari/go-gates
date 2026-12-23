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

const (
	exitIssuesFound  = 1
	exitNoConfigFile = 6

	flagPathMode = "--path-mode"
)

type (
	golangciConfig struct {
		args  []string
		label string
		dir   string
		help  string
		// isProject is false for a config that the CI of the project does not know.
		isProject bool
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
		c.missingGolangci()
		return
	}
	if len(c.pkgs) == 0 {
		c.rep.skip("lint (the change leaves no Go file to read)")
		return
	}
	cfg, err := c.selectGolangci(ctx)
	if err != nil {
		c.rep.cannotCheck("lint (golangci-lint)", err.Error())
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
	case exitedWith(err, exitIssuesFound) && cfg.isProject:
		c.rep.fail(title, out)
	case exitedWith(err, exitIssuesFound):
		c.rep.failUnenforced(title, out)
	default:
		c.rep.cannotCheck(title, withError(out, err))
	}
}

func (c *checker) missingGolangci() {
	const reason = "golangci-lint is not installed"
	if c.opts.waive.has(waiveWholeGolangci) {
		c.rep.skip("lint (" + reason + ", waived by the project)")
		return
	}
	c.rep.cannotCheck("lint (golangci-lint)", reason+"; install it, or waive golangci-lint")
}

func reportFormats() []string {
	return []string{"checkstyle", "code-climate", "html", "json", "junit-xml", "sarif", "tab", "teamcity"}
}

// runFlags lets two runs overlap, and prints each finding once with nothing cut by golangci-lint's own limits.
// It names the text output, which golangci-lint leaves out once another format has a path.
func runFlags() []string {
	return []string{
		"--allow-parallel-runners",
		"--max-issues-per-linter=0",
		"--max-same-issues=0",
		"--output.text.path=stdout",
		"--output.text.print-issued-lines=false",
	}
}

func (c *checker) golangciArgs(cfg golangciConfig) []string {
	args := []string{"run", "--fix=false", "--modules-download-mode=" + c.modulesMode(), "--build-tags=" + c.buildTags()}
	if cfg.lists(flagPathMode) {
		args = append(args, flagPathMode, "abs")
	}
	for _, flag := range runFlags() {
		name, _, _ := strings.Cut(flag, "=")
		if cfg.lists(name) {
			args = append(args, flag)
		}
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
			label:     "project config",
			isProject: true,
		}, nil
	}
	if !exitedWith(err, exitNoConfigFile) {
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
