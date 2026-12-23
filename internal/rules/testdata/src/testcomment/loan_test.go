//go:build !never

// Package testcomment is tested here. // want "comment in a test; delete it, and let the test name and the code say it"
package testcomment

import (
	"fmt"
	// The driver registers itself.
	_ "embed"
	"testing"
)

// Because a reason changes nothing in a test. // want "comment in a test"
func TestDays_ShouldLastTwoWeeks(t *testing.T) {
	// Arrange. // want "comment in a test"
	// Act.
	// Assert.
	got := Days // The value. // want "comment in a test"

	// TODO: read the days of the desk.
	if got != 14 { //nolint:mnd
		t.Fatal(got)
	}
	// Output: none. // want "comment in a test"
}

func ExampleDays() {
	// Print the days. // want "comment in a test"
	fmt.Println(Days)
	fmt.Println(Days)
	fmt.Println(Days)
	// Output:
	// 14
	// 14
	// 14
}

func ExampleDays_unordered() {
	fmt.Println(Days)
	// Unordered output: 14
}
