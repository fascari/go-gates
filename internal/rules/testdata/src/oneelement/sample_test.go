package oneelement

import (
	"reflect"
	"testing"
)

func TestList_ShouldCheckOneField(t *testing.T) {
	got := list()
	if len(got) != 1 || got[0].id != "LOAN001" { // want "length and one field"
		t.Fatal(got)
	}
}

func TestList_ShouldCompareTheWholeList(t *testing.T) {
	got := list()
	if len(got) != 1 {
		t.Fatal(got)
	}
	if !reflect.DeepEqual(got, []loan{}) {
		t.Fatal(got)
	}
}

func TestList_ShouldReadOneFieldWithNoLength(t *testing.T) {
	got := list()
	if got[0].id != "LOAN001" {
		t.Fatal(got)
	}
}
