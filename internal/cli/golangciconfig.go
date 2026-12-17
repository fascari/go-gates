package cli

import (
	"context"
	"fmt"

	"github.com/fascari/go-gates/internal/assets"
)

func printGolangciConfig(_ context.Context, args []string, streams Streams) int {
	if len(args) > 0 {
		return usageFailure(streams.Err, "golangci-config takes no arguments")
	}
	if _, err := fmt.Fprint(streams.Out, assets.KitGolangci); err != nil {
		_, _ = fmt.Fprintf(streams.Err, "go-gates: printing the golangci config: %v\n", err)
		return exitUsage
	}
	return exitOK
}
