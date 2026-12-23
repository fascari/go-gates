package embeddedfield

import "sync"

type Store struct {
	sync.Mutex // want "Store embeds a type"
	loans      []string
}

type Desk struct {
	mu sync.Mutex
}

type cache struct {
	sync.Mutex
}
