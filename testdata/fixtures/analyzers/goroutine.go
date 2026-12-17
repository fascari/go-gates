package analyzers

import "sync"

func fetchAll(urls []string) {
	var wg sync.WaitGroup
	for range urls {
		wg.Go(func() {
			work()
		})
	}
	wg.Wait()
}

func contained() {
	var wg sync.WaitGroup
	wg.Go(func() {
		defer func() {
			_ = recover()
		}()
		work()
	})
	wg.Wait()
}

func work() {}
