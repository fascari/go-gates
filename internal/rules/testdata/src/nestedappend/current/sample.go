package sample

func nested(a, b, c []int) []int {
	return append(append(a, b...), c...) // want "nested append"
}

func single(a, b []int) []int {
	return append(a, b...)
}

func separate(a, b, c []int) []int {
	merged := append(a, b...)
	return append(merged, c...)
}
