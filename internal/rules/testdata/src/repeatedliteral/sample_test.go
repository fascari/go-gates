package repeatedliteral

import "testing"

func TestFind_ShouldJoin(t *testing.T) {
	if find("", "", "") != "" {
		t.Fatal("not empty")
	}
}
