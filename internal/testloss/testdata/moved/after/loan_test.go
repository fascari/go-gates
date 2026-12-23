package loan

import "testing"

func TestLoan_ShouldRenew(t *testing.T) {
	if days := renew("LOAN001"); days != 14 {
		t.Fatalf("days = %d", days)
	}
}
