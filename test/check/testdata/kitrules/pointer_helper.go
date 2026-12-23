package x

func ptr[T any](v T) *T {
	return &v
}

func Days() *int {
	return ptr(30)
}
