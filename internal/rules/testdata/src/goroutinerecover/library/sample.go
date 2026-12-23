package sample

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
