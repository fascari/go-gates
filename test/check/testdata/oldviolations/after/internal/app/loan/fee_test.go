package loan

import "testing"

// The fee has no discount.
func TestCharge_ShouldAddAWeek(t *testing.T) {
	if got := charge(2); got != 12 {
		t.Fatal(got)
	}
}
