package main

import (
	"context"
	"os"
	"os/signal"
	"strings"

	"golang.org/x/tools/go/analysis/unitchecker"

	"github.com/fascari/go-gates/internal/cli"
	"github.com/fascari/go-gates/internal/rules"
)

func main() {
	if isVetToolCall(os.Args) {
		unitchecker.Main(rules.All()...)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Execute(ctx, os.Args[1:], cli.Streams{
		Out: os.Stdout,
		Err: os.Stderr,
	})
	stop()
	os.Exit(code)
}

// go vet calls its -vettool with -V=full, -flags, or a .cfg path, so a trailing .cfg argument
// counts only when no subcommand precedes it.
func isVetToolCall(args []string) bool {
	if len(args) < 2 {
		return false
	}
	first, last := args[1], args[len(args)-1]
	if strings.HasPrefix(first, "-V") || first == "-flags" {
		return true
	}
	endsInConfig := strings.HasSuffix(last, ".cfg")
	return endsInConfig && (len(args) == 2 || strings.HasPrefix(first, "-"))
}
