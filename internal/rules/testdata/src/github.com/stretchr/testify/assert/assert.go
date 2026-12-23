package assert

import "testing"

type Assertions struct{}

func New(t testing.TB) *Assertions {
	return &Assertions{}
}

func Equal(t testing.TB, want, got any) bool {
	return want == got
}

func (a *Assertions) Equal(want, got any) bool {
	return want == got
}
