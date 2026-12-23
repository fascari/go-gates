package cli

import (
	"context"

	"github.com/fascari/go-gates/docs"
	"github.com/fascari/go-gates/internal/arch"
	"github.com/fascari/go-gates/internal/assets"
	"github.com/fascari/go-gates/internal/gates"
	"github.com/fascari/go-gates/internal/hook"
	"github.com/fascari/go-gates/internal/ide"
)

type (
	command struct {
		name     string
		ownUsage string
		run      func(ctx context.Context, args []string, streams Streams) int
	}
)

func commands() []command {
	return []command{
		{
			name: "check",
			run:  runCheck,
		},
		{
			name: "hook",
			run:  runHook,
		},
		{
			name: "ide",
			run:  runIDE,
		},
		{
			name: "arch",
			run:  runArch,
		},
		{
			name:     "golangci-config",
			ownUsage: golangciConfigUsage,
			run:      printEmbedded("golangci-config", assets.KitGolangci),
		},
		{
			name:     "rules",
			ownUsage: rulesUsage,
			run:      printEmbedded("rules", docs.Rules),
		},
		{
			name:     "version",
			ownUsage: versionUsage,
			run:      printVersion,
		},
	}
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

func runHook(ctx context.Context, args []string, streams Streams) int {
	return hook.Run(ctx, args, hook.Env{
		Assets: gates.Assets{
			KitGolangci: assets.KitGolangci,
		},
		Stdin:  streams.In,
		Stdout: streams.Out,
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
