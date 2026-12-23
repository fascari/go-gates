package x

import "testing"

func TestLoan_IsLate_ShouldBeFalseWithNoDays(t *testing.T) {
	if (Loan{}).IsLate() {
		t.Fatal("late")
	}
}
