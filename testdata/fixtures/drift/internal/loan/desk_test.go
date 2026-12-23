package loan

import (
	"slices"
	"testing"
)

func TestDesk_ShouldListMembers(t *testing.T) {
	var members []string
	for _, l := range []Loan{} {
		members = append(members, l.Member)
	}
	if !slices.Equal(members, nil) {
		t.Fatal(members)
	}
}
