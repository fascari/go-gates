package sample

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestValue(t *testing.T) {
	assert.Equal(t, 1, value()) // want "use require"
	a := assert.New(t)          // want "use require"
	a.Equal(1, value())         // want "use require"
}

func TestStdlib(t *testing.T) {
	if value() != 1 {
		t.Fatal("unexpected")
	}
}
