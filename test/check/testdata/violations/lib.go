// Package violations holds anti-examples.
package violations

import (
	"os"
	"sync"
)

func Stop() {
	os.Exit(1)
}

func Legacy(v interface{}) {
	var wg sync.WaitGroup
	wg.Add(1)
}

func one() int { return 1 }
