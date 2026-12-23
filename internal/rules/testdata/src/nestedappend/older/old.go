//go:build go1.21

package sample

func nested(a, b, c []int) []int {
	return append(append(a, b...), c...)
}
