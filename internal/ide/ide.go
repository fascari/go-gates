package ide

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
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

	options struct {
		url     string
		project string
		files   []string
	}
)

func Run(ctx context.Context, args []string, env Env) int {
	opts, err := parseOptions(args)
	if errors.Is(err, flag.ErrHelp) {
		_, _ = fmt.Fprint(env.Stdout, usage)
		return exitOK
	}
	if err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates ide: %v\n\n%s", err, usage)
		return exitUsage
	}
	c := &client{
		url: opts.url,
	}
	if err := c.open(ctx); err != nil {
		_, _ = fmt.Fprintf(env.Stderr, "go-gates ide: %v\n", err)
		return exitUsage
	}
	code := exitOK
	for _, file := range opts.files {
		problems, err := c.problems(ctx, opts.project, file)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "ERROR %s  %v\n", file, err)
			return exitUsage
		}
		if len(problems) == 0 {
			_, _ = fmt.Fprintf(env.Stdout, "PASS  %s\n", file)
			continue
		}
		listed, err := json.Marshal(problems)
		if err != nil {
			_, _ = fmt.Fprintf(env.Stderr, "ERROR %s  encoding the problems: %v\n", file, err)
			return exitUsage
		}
		_, _ = fmt.Fprintf(env.Stdout, "FAIL  %s  %s\n", file, listed)
		code = exitFailed
	}
	return code
}

func parseOptions(args []string) (options, error) {
	opts := options{}
	flags := flag.NewFlagSet("go-gates ide", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	flags.StringVar(&opts.url, "url", "", "")
	flags.StringVar(&opts.project, "project", "", "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	opts.files = flags.Args()
	if opts.url == "" || opts.project == "" || len(opts.files) == 0 {
		return options{}, errors.New("--url, --project and at least one file are required")
	}
	return opts, nil
}
