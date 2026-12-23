package sample

func empty() {}

func multi() int {
	return 1
}

func literal() {
	run(func() {})
	run(func() {
		work()
	})
}

func run(f func()) {
	f()
}

func work() {}
