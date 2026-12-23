package sample

import "testing"

func TestRows(t *testing.T) {
	tests := []struct {
		name string
		want int
	}{
		{name: "one", want: 1}, // want "multiline literal"
		{
			name: "two",
			want: 2,
		},
		{"three", 3},
	}
	_ = tests
	_ = struct{ name string }{name: "alone"}
}
