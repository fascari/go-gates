package gates

import (
	"cmp"
	"context"
	"fmt"
	"os"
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
		args      []string
		label     string
		dir       string
		help      string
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
	program, err := c.findGolangci(ctx)
	if err != nil {
		c.missingGolangci(err)
		return
	}
	c.golangci = program
	if len(c.pkgs) == 0 {
		c.rep.skip("lint (the change leaves no Go file to read)")
		return
	}
	if len(c.lintPackages()) == 0 {
		c.rep.skip("lint (this machine cannot build the packages)")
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
	out, err := c.capture(ctx, c.golangci, c.golangciArgs(cfg)...)
	out = strings.ReplaceAll(out, c.root+string(filepath.Separator), "")
	if c.isNarrowed && exitedWith(err, exitIssuesFound) {
		// The linter reads whole packages, so it also finds what others left in the files next to the change.
		if out = strings.Join(gatedLines(out, c.files), "\n"); out == "" {
			err = nil
		}
	}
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

func (c *checker) missingGolangci(cause error) {
	if c.opts.waive.has(waiveWholeGolangci) {
		c.rep.skip("lint (golangci-lint was not found, waived by the project)")
		return
	}
	c.rep.cannotCheck("lint (golangci-lint)", cause.Error())
}

func reportFormats() []string {
	return []string{"checkstyle", "code-climate", "html", "json", "junit-xml", "sarif", "tab", "teamcity"}
}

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
	return append(args, c.lintPackages()...)
}

func (c *checker) lintPackages() []string {
	return c.unbuildableTagged.withoutDirs(c.root, c.pkgs)
}

func (c *checker) runHelp(ctx context.Context) string {
	help, err := c.capture(ctx, c.golangci, "run", "--help")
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
	out, err := c.capture(ctx, c.golangci, "config", "path")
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
