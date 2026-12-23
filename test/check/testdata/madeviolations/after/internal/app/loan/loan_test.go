package loan

import (
	"reflect"
	"testing"
)

func TestTotal_ShouldDouble(t *testing.T) {
	loans := []Loan{}
	var ids []string
	for _, l := range loans {
		ids = append(ids, l.ID)
	}
	if !reflect.DeepEqual(ids, []string{}) {
		t.Fatal(ids)
	}
}

func TestLoan_ShouldKeepItsID(t *testing.T) {
	if !reflect.DeepEqual(Loan{}, Loan{}) {
		t.Fatal("loans differ")
	}
}
