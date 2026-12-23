package sample

import (
	"testing"
	"time"
)

func TestStamp(t *testing.T) {
	_ = time.Now() // want "inject the clock"
	_ = stamp()
	_ = time.Unix(0, 0)
}
