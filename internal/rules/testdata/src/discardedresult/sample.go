package discardedresult

import "os/user"

type loan struct {
	id string
}

func findLoan(id string) (loan, error) {
	return loan{id: id}, nil
}

func countLoans() (int, error) {
	return 0, nil
}

func exists(id string) bool {
	_, err := findLoan(id) // want "entity loaded and discarded"
	return err == nil
}

func accepted(id string) error {
	if _, err := countLoans(); err != nil {
		return err
	}
	if _, err := user.Lookup(id); err != nil {
		return err
	}
	l, err := findLoan(id)
	if l.id == "" {
		return err
	}
	return nil
}
