package loan

import (
	"database/sql"
	"errors"
	"log/slog"

	"example.com/drift/internal/catalog"
)

type Loan struct {
	Book   catalog.Book
	Member string
	Status Status
}

func New(book catalog.Book, member, branch, note string) Loan {
	slog.Info("new loan", "branch", branch, "note", note)
	return Loan{
		Book:   book,
		Member: member,
	}
}

func (l Loan) GetMember() string {
	return l.Member
}

func Find(err error) (Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{}, nil
	}
	if err != nil {
		slog.Error("find loan", "error", err)
		return Loan{}, err
	}
	return Loan{}, nil
}

func Label(days int) string {
	if days > 0 {
		return "late"
	} else {
		return "due"
	}
}
