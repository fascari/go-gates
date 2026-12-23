//go:build !nothing

package sample

import (
	"database/sql"
	"testing"
)

func TestLive(t *testing.T) {
	_, _ = sql.Open("postgres", "")
}
