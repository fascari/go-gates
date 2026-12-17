package gates

import (
	_ "embed"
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
	}

	stringList []string
)

func (l *stringList) String() string {
	return strings.Join(*l, ",")
}

func (l *stringList) Set(value string) error {
	*l = append(*l, value)
	return nil
}

func parseOptions(args []string, errOut io.Writer) (options, error) {
	opts := options{}
	flags := flag.NewFlagSet("go-gates check", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		_, _ = fmt.Fprint(errOut, usage)
	}
	flags.StringVar(&opts.root, "root", ".", "")
	flags.StringVar(&opts.base, "base", "", "")
	flags.BoolVar(&opts.all, "all", false, "")
	flags.BoolVar(&opts.race, "race", false, "")
	flags.BoolVar(&opts.integration, "integration", false, "")
	flags.BoolVar(&opts.noTest, "no-test", false, "")
	flags.Var(&opts.repoLints, "repo-lint", "")
	flags.Var(&opts.ciOnly, "ci-only", "")
	flags.Var(&opts.ciSources, "ci-source", "")
	flags.StringVar(&opts.configDate, "config-date", "", "")
	flags.Var(&opts.waive, "waive", "")
	flags.BoolVar(&opts.addedOnly, "added-only", false, "")
	if err := flags.Parse(args); err != nil {
		return options{}, err
	}
	flags.Visit(func(f *flag.Flag) {
		opts.rootGiven = opts.rootGiven || f.Name == "root"
	})
	if flags.NArg() > 0 {
		return options{}, fmt.Errorf("unknown argument: %s", flags.Arg(0))
	}
	return opts, nil
}
