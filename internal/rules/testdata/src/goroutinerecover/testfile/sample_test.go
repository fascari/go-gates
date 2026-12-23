package sample

func spawn() {
	go func() {
		work()
	}()
}
