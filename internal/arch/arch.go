package arch

import (
	"context"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
)

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

var (
	//go:embed usage.txt
	usage string
)

type (
	Env struct {
		Stdout io.Writer
		Stderr io.Writer
	}
)

func Run(ctx context.Context, args []string, env Env) int {
	root, err := parseRoot(args)
	if errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprint(env.Stdout, usage)
		return exitOK
	}
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates arch: %v\n\n%s", err, usage)
		return exitUsage
	}
	p := newProject(root)
	if !p.isDir(".") {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates arch: %s is not a directory\n", root)
		return exitUsage
	}
	if !p.isDir("internal/app") {
		_, _ = fmt.Fprintln(env.Stdout, "no internal/app: not a domain service layout; nothing to check")
		return exitOK
	}
	results, err := runChecks(ctx, p)
	if errors.Is(err, context.Canceled) {
		_, _ = fmt.Fprintln(env.Stderr, "go-gates arch: interrupted")
		return exitFailed
	}
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates arch: %v\n", err)
		return exitUsage
	}
	name := filepath.Base(absolute(root))
	_, _ = fmt.Fprintf(env.Stdout, "== Architecture conformance :: %s ==\n", name)
	errCount, warnCount := 0, 0
	for _, r := range results {
		r.print(env.Stdout)
		if r.level == levelError {
			errCount++
		}
		if r.level == levelWarn {
			warnCount++
		}
	}
	_, _ = fmt.Fprintf(env.Stdout, "== Summary: %d error(s), %d warning(s) ==\n", errCount, warnCount)
	if errCount > 0 {
		return exitFailed
	}
	return exitOK
}

func parseRoot(args []string) (string, error) {
	flags := flag.NewFlagSet("go-gates arch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	switch flags.NArg() {
	case 0:
		return ".", nil
	case 1:
		return flags.Arg(0), nil
	default:
		return "", errors.New("at most one project root is accepted")
	}
}

func absolute(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return root
	}
	return abs
}

func runChecks(ctx context.Context, p *project) ([]result, error) {
	checks := slices.Concat(universalChecks(), objectiveChecks(), []check{checkFrontendLayout})
	var results []result
	for _, run := range checks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		found, err := run(p)
		if err != nil {
			return nil, err
		}
		results = slices.Concat(results, found)
	}
	return results, nil
}
