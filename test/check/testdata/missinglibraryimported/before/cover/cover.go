package cover

// #cgo pkg-config: go-gates-no-such-library
import "C"

func Width() int {
	return 2
}
