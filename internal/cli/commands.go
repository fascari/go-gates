package cli

import (
	"context"
	"fmt"
	"strings"

	"github.com/fascari/go-gates/internal/arch"
	"github.com/fascari/go-gates/internal/assets"
	"github.com/fascari/go-gates/internal/gates"
	"github.com/fascari/go-gates/internal/ide"
)

type (
	command struct {
		name    string
		summary string
		run     func(ctx context.Context, args []string, streams Streams) int
	}
)

func commands() []command {
	return []command{
		{
			name:    "check",
			summary: "run the gates on the files a change touches, see go-gates check -h",
			run:     runCheck,
		},
		{
			name:    "ide",
			summary: "run the IDE's file inspection over its MCP server, see go-gates ide -h",
			run:     runIDE,
		},
		{
			name:    "arch",
			summary: "check a Go service against the domain layout, see go-gates arch -h",
			run:     runArch,
		},
		{
			name:    "golangci-config",
			summary: "print the golangci-lint config used when a project has none",
			run:     printGolangciConfig,
		},
	}
}

func usageText() string {
	var text strings.Builder
	_, _ = text.WriteString("Usage: go-gates <command> [flags]\n\nCommands:\n")
	for _, c := range commands() {
		_, _ = fmt.Fprintf(&text, "  %-16s %s\n", c.name, c.summary)
	}
	return text.String()
}

func runCheck(ctx context.Context, args []string, streams Streams) int {
	return gates.Run(ctx, args, gates.Env{
		Assets: gates.Assets{
			KitGolangci: assets.KitGolangci,
		},
		Stdout: streams.Out,
		Stderr: streams.Err,
	})
}

func runIDE(ctx context.Context, args []string, streams Streams) int {
	return ide.Run(ctx, args, ide.Env{
		Stdout: streams.Out,
		Stderr: streams.Err,
	})
}

func runArch(ctx context.Context, args []string, streams Streams) int {
	return arch.Run(ctx, args, arch.Env{
		Stdout: streams.Out,
		Stderr: streams.Err,
	})
}
