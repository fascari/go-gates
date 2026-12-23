//go:build !race

package clean

import "testing"

func TestFind_ShouldRunUnderTheRaceDetector(t *testing.T) {
	t.Fatal("check --race ran the tests without the race detector")
}
