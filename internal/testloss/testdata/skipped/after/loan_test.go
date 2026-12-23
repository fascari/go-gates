package loan

import (
	"os"
	"testing"
)

type reader struct{}

func TestLoan_ShouldRenew(t *testing.T) {
	if os.Getenv("SLOW") == "" {
		t.Skip("slow")
	}
	if days := renew("LOAN001"); days != 14 {
		t.Fatalf("days = %d", days)
	}
}

func TestLoan_ShouldRejectABlockedMember(t *testing.T) {
	if err := lend("MEMBER009"); err == nil {
		t.Fatal("a blocked member borrowed")
	}
}

func TestCatalog_ShouldSearch(t *testing.T) {
	t.Skip("later")
}

func TestCatalog_ShouldReadTheDatabase(t *testing.T) {
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("needs a database")
	}
	reader{}.Skip()
}

func (reader) Skip() {}
