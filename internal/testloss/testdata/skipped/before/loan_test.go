package loan

import "testing"

func TestLoan_ShouldRenew(t *testing.T) {
	if days := renew("LOAN001"); days != 14 {
		t.Fatalf("days = %d", days)
	}
}

func TestLoan_ShouldRejectABlockedMember(t *testing.T) {
	if err := lend("MEMBER009"); err == nil {
		t.Fatal("a blocked member borrowed")
	}
}
