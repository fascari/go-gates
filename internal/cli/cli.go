package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
)

const (
	exitOK    = 0
	exitUsage = 2
)

type (
	Streams struct {
		Out io.Writer
		Err io.Writer
	}
)

func Execute(ctx context.Context, args []string, streams Streams) int {
	if len(args) == 0 {
		return usageFailure(streams.Err, "a command is required")
	}
	if isHelp(args[0]) {
		_, _ = fmt.Fprint(streams.Out, usageText())
		return exitOK
	}
	index := slices.IndexFunc(commands(), func(c command) bool {
		return c.name == args[0]
	})
	if index < 0 {
		return usageFailure(streams.Err, fmt.Sprintf("unknown command %q", args[0]))
	}
	return commands()[index].run(ctx, args[1:], streams)
}

func isHelp(arg string) bool {
	return slices.Contains([]string{"help", "-h", "--help"}, arg)
}

func usageFailure(errOut io.Writer, message string) int {
	_, _ = fmt.Fprintf(errOut, "go-gates: %s\n\n%s", message, usageText())
	return exitUsage
}
