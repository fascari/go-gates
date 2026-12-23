//go:build integration

package x

import "testing"

func TestLoan_ShouldPrint(t *testing.T) {
	t.Logf("%d", "late")
}

func TestLoan_ShouldBeEmpty(t *testing.T) { t.Log("empty") }
