package productionconstant

import (
	"reflect"
	"testing"
)

const days = 14

func TestMaxLoans_ShouldBeThree(t *testing.T) {
	if maxLoans() != limit { // want "test expects limit"
		t.Fatal("limit")
	}
	if !reflect.DeepEqual(limit, maxLoans()) { // want "test expects limit"
		t.Fatal("limit")
	}
	if maxLoans() != 3 || initial() != active || days != 14 {
		t.Fatal("values")
	}
}
