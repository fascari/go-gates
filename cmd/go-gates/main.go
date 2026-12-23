package main

import (
	"context"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"golang.org/x/tools/go/analysis/unitchecker"

	"github.com/fascari/go-gates/internal/cli"
	"github.com/fascari/go-gates/internal/rules"
)

func main() {
	if isVetToolCall(os.Args) {
		unitchecker.Main(rules.All()...)
		return
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)
	code := cli.Execute(ctx, os.Args[1:], cli.Streams{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,
	})
	stop()
	os.Exit(code)
}

// go vet calls its -vettool with -V=full, -flags or a trailing .cfg path, never after a subcommand.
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
