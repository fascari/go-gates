package gates

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/fascari/go-gates/internal/gitdiff"
	"github.com/fascari/go-gates/internal/rules"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2

	exitCommandNotFound = 127

	argumentBudget = 16 * 1024
	wholeModule    = "./..."
)

type (
	Assets struct {
		KitGolangci string
	}

	Env struct {
		Assets Assets
		Stdout io.Writer
		Stderr io.Writer
	}

	checker struct {
		opts       options
		assets     Assets
		root       string
		repo       gitdiff.Repo
		change     change
		names      []string
		files      []string
		pkgs       []string
		rep        *report
		rules      rules.Project
		env        []string
		hardCodes  map[string]bool
		configNote string
		configText string
		adopted    bool
		began      time.Time
		golangci   string
		startOf    StartOf
		isNarrowed bool

		unbuildable       unbuildable
		unbuildableTagged unbuildable
	}
)

func Run(ctx context.Context, args []string, env Env) int {
	opts, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprint(env.Stdout, usage)
		return exitOK
	}
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates: %v\n\n%s", err, usage)
		return exitUsage
	}
	c := &checker{
		began:  time.Now(),
		opts:   opts,
		assets: env.Assets,
	}
	if err := c.prepare(ctx); err != nil {
		return usageFailure(env.Stderr, err)
	}
	if !c.hasWork() {
		_, _ = fmt.Fprintln(env.Stdout, "go-gates: no changed Go files, nothing to check (use --all for the whole module)")
		if len(c.change.nested) > 0 {
			_, _ = fmt.Fprintf(env.Stdout, "WARN     %s\n", nestedNote(c.change.nested))
		}
		return exitOK
	}
	if err := c.check(ctx, env.Stdout); err != nil {
		return usageFailure(env.Stderr, err)
	}
	return c.exitCode()
}

func (c *checker) check(ctx context.Context, out io.Writer) error {
	rep, err := newReport(out)
	if err != nil {
		return err
	}
	defer func() {
		_ = rep.close()
	}()
	rep.began = c.began
	c.rep = rep
	c.runGates(ctx)
	return nil
}

func usageFailure(errOut io.Writer, err error) int {
	_, _ = fmt.Fprintf(errOut, "go-gates: %v\n", err)
	return exitUsage
}

func (c *checker) prepare(ctx context.Context) error {
	if err := c.openRoot(); err != nil {
		return err
	}
	if err := c.validateScope(ctx); err != nil {
		return err
	}
	if err := c.loadRepoConfig(ctx); err != nil {
		return err
	}
	if err := c.scope(ctx); err != nil {
		return err
	}
	return c.setUp(ctx)
}

func (c *checker) setUp(ctx context.Context) error {
	if err := c.setUpRules(); err != nil {
		return err
	}
	c.prepareEnv(ctx)
	return nil
}

func (c *checker) openRoot() error {
	if err := c.openRepo(); err != nil {
		return err
	}
	return c.requireModule()
}

func (c *checker) openRepo() error {
	absolute, err := filepath.Abs(c.opts.root)
	if err != nil {
		return fmt.Errorf("cannot use --root %s: %w", c.opts.root, err)
	}
	root, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return fmt.Errorf("cannot use --root %s: %w", c.opts.root, err)
	}
	c.root = root
	exe, _ := os.Executable()
	c.env = withToolDirs(beforeToolchainSwitch(os.Environ(), exe), systemToolDirs())
	c.repo = gitdiff.Open(root, c.resolve("git"))
	return nil
}

func (c *checker) validateScope(ctx context.Context) error {
	if c.opts.addedOnly && c.opts.base == "" {
		return errors.New("--added-only needs --base")
	}
	if err := c.requireHistory(ctx); err != nil {
		return err
	}
	if c.opts.base == "" {
		return nil
	}
	if err := c.repo.CheckBase(ctx, c.opts.base); err != nil {
		return fmt.Errorf("--base %w", err)
	}
	return nil
}

func (c *checker) setUpRules() error {
	mocks, err := generatesMocks(c.root)
	if err != nil {
		return err
	}
	c.rules = rules.Project{
		GeneratesMocks: mocks,
	}
	c.hardCodes = rules.HardCodes(c.rules)
	c.hardCodes[codeLineDirective] = true
	return nil
}

func (c *checker) requireHistory(ctx context.Context) error {
	needsHistory := !c.opts.all || c.opts.base != ""
	if !needsHistory {
		return nil
	}
	if err := c.repo.RequireHistory(ctx); err != nil {
		return fmt.Errorf("%s %w; pass --all to check the whole module", c.root, err)
	}
	return nil
}

func (c *checker) requireModule() error {
	gomod, err := os.ReadFile(filepath.Join(c.root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("no go.mod in %s; not a Go module root", c.root)
	}
	if err != nil {
		return fmt.Errorf("reading go.mod in %s: %w", c.root, err)
	}
	return c.refuseOwnModule(gomod)
}

func (c *checker) refuseOwnModule(gomod []byte) error {
	info, ok := debug.ReadBuildInfo()
	if !ok || c.opts.rootGiven {
		return nil
	}
	for line := range strings.SplitSeq(string(gomod), "\n") {
		if strings.TrimSpace(line) == "module "+info.Main.Path {
			return errors.New("pass --root: the default . is the module of go-gates itself")
		}
	}
	return nil
}

func (c *checker) scope(ctx context.Context) error {
	if c.opts.all {
		walked, err := walkGoFiles(c.root)
		if err != nil {
			return fmt.Errorf("listing Go files: %w", err)
		}
		c.files = walked
		c.pkgs = []string{wholeModule}
		return nil
	}
	names, err := c.repo.ChangedFiles(ctx, c.opts.base)
	if err != nil {
		return err
	}
	names = c.narrow(ctx, names)
	c.names = names
	c.files = existingGoFiles(c.root, names)
	c.pkgs = packagesOf(c.files)
	c.change = changeIn(c.root, names)
	return nil
}

func (c *checker) hasWork() bool {
	return c.opts.all || len(c.files) > 0 || len(c.change.removed) > 0 || c.change.module
}

func (c *checker) runGates(ctx context.Context) {
	title := fmt.Sprintf("== go-gates :: %s :: %d package scope(s) ==", filepath.Base(c.root), len(c.pkgs))
	c.rep.header(title, c.configNote)
	if len(c.change.nested) > 0 {
		c.rep.warn(nestedNote(c.change.nested))
	}
	gates := []func(context.Context){
		c.formatGate,
		c.vetGate,
		c.projectChecks,
		c.golangciGate,
		c.styleGate,
		c.testGate,
	}
	for _, gate := range gates {
		c.rep.start()
		gate(ctx)
		if ctx.Err() != nil {
			c.rep.interrupted()
			break
		}
	}
	c.rep.summary()
}

func (c *checker) exitCode() int {
	if c.rep.failed > 0 {
		return exitFailed
	}
	return exitOK
}

func (c *checker) formatGate(ctx context.Context) {
	const title = "format (gofmt)"
	var output []string
	for _, batch := range chunkByLength(c.files, argumentBudget) {
		cmd := c.command(ctx, "gofmt", slices.Concat([]string{"-l", "--"}, batch)...)
		var stdout, stderr strings.Builder
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		if err != nil && !exited(err) {
			c.rep.cannotCheck(title, explainMissing("gofmt", "", err).Error())
			return
		}
		output = append(output, stdout.String()+stderr.String())
	}
	unformatted := gatedLines(strings.Join(output, ""), c.files)
	if len(unformatted) == 0 {
		c.rep.pass(title)
		return
	}
	c.rep.fail(title, strings.Join(unformatted, "\n"))
}

func gatedLines(output string, files []string) []string {
	var kept []string
	lines := strings.SplitSeq(output, "\n")
	for line := range lines {
		file, _, _ := strings.Cut(line, ":")
		if slices.Contains(files, filepath.ToSlash(file)) {
			kept = append(kept, line)
		}
	}
	return kept
}

// The tag also hides the files marked !integration, so vet runs without it and then with it.
func (c *checker) vetGate(ctx context.Context) {
	plain, plainErr := c.vet(ctx, nil, &c.unbuildable)
	tagged, taggedErr := c.vet(ctx, c.tagFlags(), &c.unbuildableTagged)
	c.reportUnbuildable()
	if plainErr != nil {
		c.rep.conclude("vet", plain, plainErr)
		return
	}
	c.rep.conclude("vet", tagged, taggedErr)
}

// A change can break a package it does not touch, so vet also reads every package that imports a changed one.
func (c *checker) vet(ctx context.Context, tagFlags []string, lacking *unbuildable) (string, error) {
	pkgs, err := c.affectedPackages(ctx, tagFlags)
	if err != nil {
		return "", err
	}
	out, err := c.vetPackages(ctx, tagFlags, pkgs)
	if err == nil || !mayLackSomething(out) {
		return out, err
	}
	found, listErr := c.findUnbuildable(ctx, tagFlags, pkgs)
	if listErr != nil || len(found.broken) == 0 {
		return out, err
	}
	*lacking = found
	return c.vetPackages(ctx, tagFlags, found.without(pkgs))
}

func (c *checker) vetPackages(ctx context.Context, tagFlags, pkgs []string) (string, error) {
	if len(pkgs) == 0 {
		return "", nil
	}
	return c.capture(ctx, "go", slices.Concat([]string{"vet"}, tagFlags, pkgs)...)
}

func (c *checker) reportUnbuildable() {
	names := slices.Concat(c.unbuildable.missing(), c.unbuildableTagged.missing())
	if len(names) == 0 {
		return
	}
	causes := slices.Concat(c.unbuildable.causes, c.unbuildableTagged.causes)
	slices.Sort(names)
	slices.Sort(causes)
	c.rep.cannotCheck(unbuildableTitle, fmt.Sprintf("vet, lint, style rules and tests leave these out:\n%s\n%s",
		strings.Join(slices.Compact(names), "\n"), strings.Join(slices.Compact(causes), "\n")))
}

func (c *checker) projectChecks(ctx context.Context) {
	if len(c.opts.repoLints) == 0 {
		c.rep.skip("project checks: none recorded, so what the CI runs is unknown, run /setup-go-skills")
	}
	for _, command := range c.opts.repoLints {
		if ctx.Err() != nil {
			return
		}
		title := "project check: " + command
		out, err := c.capture(ctx, "bash", "-c", command)
		if exitedWith(err, exitCommandNotFound) {
			c.rep.cannotCheck(title, withError(out, err))
			continue
		}
		c.rep.conclude(title, out, err)
	}
	for _, name := range c.opts.ciOnly {
		c.rep.notRunInCI(name)
	}
	c.warnStaleCISources(ctx)
}

func (c *checker) warnStaleCISources(ctx context.Context) {
	if c.opts.configDate == "" {
		return
	}
	for _, source := range c.opts.ciSources {
		changed, err := c.repo.LastCommitDate(ctx, source)
		if err != nil {
			c.rep.warn(fmt.Sprintf("cannot tell when CI file %s last changed: %v", source, err))
			continue
		}
		if changed > c.opts.configDate {
			c.rep.warn(fmt.Sprintf(
				"CI file %s changed on %s, after the checks were recorded on %s: rerun /setup-go-skills",
				source, changed, c.opts.configDate,
			))
		}
	}
}

func (c *checker) testGate(ctx context.Context) {
	if c.opts.noTest {
		c.rep.skip("tests (--no-test)")
		return
	}
	args := []string{"test", "-count=1", "-timeout=120s"}
	if c.opts.race {
		args = append(args, "-race")
	}
	args = append(args, c.testTagFlags()...)
	pkgs, err := c.affectedPackages(ctx, c.testTagFlags())
	if err != nil {
		c.rep.cannotCheck("tests", err.Error())
		return
	}
	if len(pkgs) == 0 {
		c.rep.skip("tests (no package depends on the change)")
		return
	}
	lacking := c.unbuildable
	if c.opts.integration {
		lacking = c.unbuildableTagged
	}
	if pkgs = lacking.without(pkgs); len(pkgs) == 0 {
		c.rep.skip("tests (this machine cannot build the packages)")
		return
	}
	out, err := c.capture(ctx, "go", slices.Concat(args, pkgs)...)
	c.rep.conclude("tests", out, err)
}
