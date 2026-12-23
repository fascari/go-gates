package sample

type counter struct{}

func one() int { return 1 } // want "body collapsed"

func (c counter) next() int { return 2 } // want "body collapsed"

func literal() {
	run(func() { work() }) // want "body collapsed"
}

func run(f func()) {
	f()
}

func work() {}
