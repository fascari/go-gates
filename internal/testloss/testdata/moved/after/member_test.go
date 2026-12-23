package loan

import "testing"

func TestLoan_ShouldRejectABlockedMember(t *testing.T) {
	if err := lend("MEMBER009"); err == nil {
		t.Fatal("a blocked member borrowed")
	}
}
