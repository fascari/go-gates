package loan

import "testing"

func TestTotal_ShouldChargeEachDay(t *testing.T) {
	if got := Total(3); got != 3 {
		t.Fatalf("total = %d", got)
	}
}
