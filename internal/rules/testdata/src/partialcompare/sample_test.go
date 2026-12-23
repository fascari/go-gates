package partialcompare

import (
	"reflect"
	"slices"
	"testing"
)

type (
	status string

	loan struct {
		ID     string
		Status status
		Days   int
	}
)

func TestLoans_ShouldBeListed(t *testing.T) {
	loans := []loan{}

	statuses := map[string]string{}
	for _, l := range loans { // want "list of structs reduced to some fields"
		statuses[l.ID] = string(l.Status)
	}
	if !reflect.DeepEqual(statuses, map[string]string{}) {
		t.Fatal(statuses)
	}

	var ids []string
	for _, l := range loans { // want "list of structs reduced to some fields"
		ids = append(ids, l.ID)
	}
	if !slices.Equal(ids, nil) {
		t.Fatal(ids)
	}
}

func TestLoans_ShouldCompareWholeValues(t *testing.T) {
	loans := []loan{}

	byID := map[string]loan{}
	for _, l := range loans {
		byID[l.ID] = l
	}
	if !reflect.DeepEqual(byID, map[string]loan{}) {
		t.Fatal(byID)
	}

	days := map[string]int{}
	for _, l := range loans {
		days[l.ID] = l.Days
	}
	if days["LOAN001"] != 0 {
		t.Fatal("lookup only")
	}
}
