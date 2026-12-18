package rules_test

import (
	"testing"

	"github.com/fascari/go-gates/internal/rules"
)

func TestGoroutineRecover_ShouldReportGoroutinesThatCannotContainAPanic(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report goroutines that no deferred recover guards",
			files: map[string]string{
				sourceFile: `package sample

import (
	"sync"

	"golang.org/x/sync/errgroup"
)

type worker struct{}

func (w worker) run() {
	defer func() {
		_ = recover()
	}()
}

func (w worker) bare() {}

func unguarded(wg *sync.WaitGroup) {
	wg.Go(func() { // want "goroutine without recover"
		work()
	})
	go work()   // want "goroutine without recover"
	go func() { // want "goroutine without recover"
		work()
	}()
}

func unguardedErrgroup(g *errgroup.Group) {
	g.Go(func() error { // want "goroutine without recover"
		work()
		return nil
	})
}

func inline(wg *sync.WaitGroup) {
	wg.Go(func() {
		defer func() {
			_ = recover()
		}()
		work()
	})
}

func safely(f func() error) (err error) {
	defer func() {
		_ = recover()
	}()
	return f()
}

func throughHelper(wg *sync.WaitGroup) {
	wg.Go(func() {
		_ = safely(func() error {
			return nil
		})
	})
	go guarded()
}

func guarded() {
	defer func() {
		_ = recover()
	}()
}

func methods(w worker) {
	go w.run()
	go w.bare() // want "goroutine without recover"
}

func deferredBuiltin(wg *sync.WaitGroup) {
	wg.Go(func() { // want "goroutine without recover"
		defer recover()
		work()
	})
}

func undeferred() {
	go func() { // want "goroutine without recover"
		_ = recover()
		work()
	}()
}

func handle() {
	_ = recover()
}

func deferredHandler() {
	go func() {
		defer handle()
		work()
	}()
}

func work() {}
`,
				"golang.org/x/sync/errgroup/errgroup.go": errgroupStub,
			},
		},
		{
			name: "should accept a goroutine in package main",
			files: map[string]string{
				"main.go": `package main

func main() {
	go func() {
		work()
	}()
}

func work() {}
`,
			},
		},
		{
			name: "should accept a goroutine in a test file",
			files: map[string]string{
				sourceFile: `package sample

func work() {}
`,
				testFile: `package sample

func spawn() {
	go func() {
		work()
	}()
}
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, rules.GoroutineRecover(), tt.files)
		})
	}
}
