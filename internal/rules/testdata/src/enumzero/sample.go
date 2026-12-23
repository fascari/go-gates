package enumzero

type status int

type kind int

type level int

const (
	active status = iota // want "active is zero"
	returned
)

const (
	kindUnknown kind = iota
	book
)

const (
	low level = iota + 1
	high
)

const (
	first = iota
	second
)
