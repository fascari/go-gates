package gates

import (
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
)

var (
	//go:embed usage.txt
	usage string
)

type (
	options struct {
		root        string
		rootGiven   bool
		base        string
		all         bool
		race        bool
		integration bool
		noTest      bool
		repoLints   stringList
		ciOnly      stringList
		ciSources   stringList
		configDate  string
		waive       waivers
		addedOnly   bool
		domains     []string
		noDomains   bool
		docComments string

		config         string
		noConfig       bool
		explicitChecks bool
	}

	stringList []string
)

func (l *stringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

func parseOptions(args []string) (options, error) {
	opts := options{
		root: ".",
	}
	flags := flag.NewFlagSet("go-gates check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {}
	explicit := func(set func(string) error) func(string) error {
		return func(value string) error {
			opts.explicitChecks = true
			return set(value)
		}
	}
	flags.Func("root", "", func(value string) error {
		opts.root = value
		opts.rootGiven = true
		return nil
	})
	flags.StringVar(&opts.base, "base", "", "")
	flags.BoolVar(&opts.all, "all", false, "")
	flags.BoolVar(&opts.race, "race", false, "")
	flags.BoolVar(&opts.integration, "integration", false, "")
	flags.BoolVar(&opts.noTest, "no-test", false, "")
	flags.Func("repo-lint", "", explicit(opts.repoLints.Set))
	flags.Func("ci-only", "", explicit(opts.ciOnly.Set))
	flags.Func("ci-source", "", explicit(opts.ciSources.Set))
	flags.Func("config-date", "", explicit(func(value string) error {
		opts.configDate = value
		return nil
	}))
	flags.Func("waive", "", explicit(opts.waive.Set))
	flags.BoolVar(&opts.addedOnly, "added-only", false, "")
	flags.StringVar(&opts.config, "config", "", "")
	flags.BoolVar(&opts.noConfig, "no-config", false, "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	if flags.NArg() > 0 {
		return options{}, fmt.Errorf("unknown argument: %s", flags.Arg(0))
	}
	if err := opts.rejectContradictions(); err != nil {
		return options{}, err
	}
	return opts, nil
}

func (o *options) rejectContradictions() error {
	switch {
	case o.config != "" && o.noConfig:
		return errors.New("--config cannot be combined with --no-config")
	case o.config != "" && o.explicitChecks:
		return errors.New("--config cannot be combined with --repo-lint, --ci-only, --ci-source, --config-date or --waive, " +
			"which take the place of the config file")
	}
	if unknown := o.waive.unknownCodes(); len(unknown) > 0 {
		return fmt.Errorf("--waive names no style rule of go-gates: %s", strings.Join(unknown, ", "))
	}
	return nil
}
