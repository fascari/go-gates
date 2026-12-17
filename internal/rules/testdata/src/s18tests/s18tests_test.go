package s18tests

func spawn() {
	go func() {
		work()
	}()
}
