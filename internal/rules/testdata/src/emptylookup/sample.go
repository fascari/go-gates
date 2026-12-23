package sample

import (
	"database/sql"
	"errors"
)

type Loan struct {
	ID string
}

var errNotFound = errors.New("not found")

func value(err error) (Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{}, nil // want "empty value returned as success"
	}
	return Loan{}, err
}

func pointer(err error) (*Loan, error) {
	if err == sql.ErrNoRows {
		return nil, nil // want "empty value returned as success"
	}
	return nil, err
}

func switched(err error) (Loan, error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		return Loan{}, nil // want "empty value returned as success"
	}
	return Loan{}, err
}

func explicit(err error) (Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{}, errNotFound
	}
	return Loan{}, err
}

func list(err error) ([]Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return nil, err
}

func fallback(err error) (Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{ID: "NEW"}, nil
	}
	return Loan{}, err
}

func negated(err error) (Loan, error) {
	if !errors.Is(err, sql.ErrNoRows) {
		return Loan{}, nil
	}
	return Loan{}, err
}

func neverAssigned(scan func(*Loan) error) (Loan, error) {
	var l Loan
	err := scan(&l)
	if errors.Is(err, sql.ErrNoRows) {
		return l, nil // want "empty value returned as success"
	}
	return l, err
}

func assignedEmpty(err error) (Loan, error) {
	l := Loan{}
	if errors.Is(err, sql.ErrNoRows) {
		return l, nil // want "empty value returned as success"
	}
	return l, err
}

func filledByField(err error) (Loan, error) {
	var l Loan
	l.ID = "NEW"
	if errors.Is(err, sql.ErrNoRows) {
		return l, nil
	}
	return l, err
}

func given(l Loan, err error) (Loan, error) {
	if errors.Is(err, sql.ErrNoRows) {
		return l, nil
	}
	return l, err
}
