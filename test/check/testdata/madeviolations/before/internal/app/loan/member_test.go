package loan

import "testing"

const memberID = "MEM001"

func TestMember_ShouldHaveAnID(t *testing.T) {
	if memberID == "" {
		t.Fatal("no id")
	}
}
