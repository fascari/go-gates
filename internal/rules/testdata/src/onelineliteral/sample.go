package sample

type point struct {
	X, Y int
}

func structs() []point {
	return []point{
		{X: 1, Y: 2}, // want "several fields on one line"
		{
			X: 1,
			Y: 2,
		},
		{X: 1},
		{1, 2},
	}
}

func named() point {
	return point{X: 1, Y: 2} // want "several fields on one line"
}

func pointer() *point {
	return &point{X: 1, Y: 2} // want "several fields on one line"
}

func wrapped() point {
	return point{
		X: 1, Y: 2, // want "several fields on one line"
	}
}

func maps() map[string]int {
	return map[string]int{"a": 1, "b": 2}
}
