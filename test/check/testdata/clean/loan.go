package clean

import "errors"

var (
	ErrNotFound = errors.New("not found")
)

type (
	Loan struct {
		ID     string
		Status string
	}
)

func Find(loans []Loan, id string) (Loan, error) {
	for _, l := range loans {
		if l.ID == id {
			return l, nil
		}
	}
	return Loan{}, ErrNotFound
}
