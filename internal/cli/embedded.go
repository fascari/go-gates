package cli

import (
	"context"
	_ "embed"
	"fmt"
)

var (
	//go:embed golangciconfig.txt
	golangciConfigUsage string

	//go:embed rules.txt
	rulesUsage string
)

func printEmbedded(name, text string) func(context.Context, []string, Streams) int {
	return func(_ context.Context, args []string, streams Streams) int {
		if len(args) > 0 {
			return usageFailure(streams.Err, name+" takes no arguments")
		}
		if _, err := fmt.Fprint(streams.Out, text); err != nil {
			_, _ = fmt.Fprintf(streams.Err, "go-gates: printing %s: %v\n", name, err)
			return exitFailed
		}
		return exitOK
	}
}
