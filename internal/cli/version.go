package cli

import (
	"context"
	_ "embed"
	"fmt"
	"runtime"
	"runtime/debug"
)

var (
	//go:embed version.txt
	versionUsage string
)

func printVersion(_ context.Context, args []string, streams Streams) int {
	if len(args) > 0 {
		return usageFailure(streams.Err, "version takes no arguments")
	}
	info, _ := debug.ReadBuildInfo()
	_, _ = fmt.Fprintln(streams.Out, versionLine(info))
	return exitOK
}

func versionLine(info *debug.BuildInfo) string {
	if info == nil {
		return fmt.Sprintf("go-gates (devel) built with %s", runtime.Version())
	}
	version := info.Main.Version
	if version == "" {
		version = "(devel)"
	}
	return fmt.Sprintf("go-gates %s built with %s", version, info.GoVersion)
}
