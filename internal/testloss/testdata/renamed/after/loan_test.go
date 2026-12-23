package loan

import "testing"

func TestLoan_ShouldRenew(t *testing.T) {
	if days := renew("LOAN001"); days != 14 {
		t.Fatalf("days = %d", days)
	}
}

func TestLend_ShouldFailWhenTheMemberIsBlocked(t *testing.T) {
	if err := lend("MEMBER009"); err == nil {
		t.Fatal("no error for a blocked member")
	}
}
