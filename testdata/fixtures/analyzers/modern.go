package analyzers

import "context"

type pair struct {
	A int
	B int
}

func ptr[T any](v T) *T {
	return &v
}

func Join(a, b, c []int) []int {
	return append(append(a, b...), c...)
}

func Pair() *pair {
	return ptr(pair{A: 1, B: 2})
}

func Ctx() context.Context {
	return context.Background()
}
