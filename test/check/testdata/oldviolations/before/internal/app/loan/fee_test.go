package loan

import "testing"

// The fee has no discount.
func TestCharge_ShouldAddAWeek(t *testing.T) {
	if got := charge(1); got != 9 {
		t.Fatal(got)
	}
}
