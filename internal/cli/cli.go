package cli

import (
	"context"
	_ "embed"
	"fmt"
	"io"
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
	Streams struct {
		In  io.Reader
		Out io.Writer
		Err io.Writer
	}
)

func Execute(ctx context.Context, args []string, streams Streams) int {
	if len(args) == 0 {
		return usageFailure(streams.Err, "a command is required")
	}
	if isHelp(args[0]) {
		_, _ = fmt.Fprint(streams.Out, usage)
		return exitOK
	}
	index := slices.IndexFunc(commands(), func(c command) bool {
		return c.name == args[0]
	})
	if index < 0 {
		return usageFailure(streams.Err, fmt.Sprintf("unknown command %q", args[0]))
	}
	cmd := commands()[index]
	if cmd.ownUsage != "" && isFlagHelp(args[1:]) {
		_, _ = fmt.Fprint(streams.Out, cmd.ownUsage)
		return exitOK
	}
	return cmd.run(ctx, args[1:], streams)
}

func isHelp(arg string) bool {
	return arg == "help" || isFlagHelp([]string{arg})
}

func isFlagHelp(args []string) bool {
	return len(args) == 1 && slices.Contains([]string{"-h", "--help"}, args[0])
}

func usageFailure(errOut io.Writer, message string) int {
	_, _ = fmt.Fprintf(errOut, "go-gates: %s\n\n%s", message, usage)
	return exitUsage
}
