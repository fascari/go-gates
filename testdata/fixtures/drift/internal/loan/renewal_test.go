package loan

import (
	"database/sql"
	"testing"
)

func TestLoan_ShouldRenew(t *testing.T) {
	db, err := sql.Open("postgres", "")
	if err != nil {
		t.Fatal(err)
	}
	if db.Ping() != nil {
		t.Skip(member)
	}
}
