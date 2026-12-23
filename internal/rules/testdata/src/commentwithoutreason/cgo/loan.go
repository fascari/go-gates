package cgo

// static int days(void) { return 14; }
import "C"

//export Days
func Days() int {
	return int(C.days())
}
