//go:build integration

package x

import (
	"fmt"
	"testing"
)

func TestLoan_ShouldPrint(_ *testing.T) {
	fmt.Printf("%d\n", "late")
}

func TestLoan_ShouldBeEmpty(_ *testing.T) { fmt.Println() }
