package loan

import "testing"

func TestDeskCharge_ShouldAddAWeek(t *testing.T) {
	// Because one day costs two.
	if got := deskCharge(1); got != 9 {
		t.Fatal(got)
	}
}
