package querywrites

import (
	"context"
	"database/sql"
)

const markSeen = `
	UPDATE loans SET seen = 1`

type store struct {
	db *sql.DB
}

func (s store) NextNumber(ctx context.Context) error { // want "NextNumber reads as a query and writes"
	_, err := s.db.ExecContext(ctx, "INSERT INTO numbers DEFAULT VALUES")
	return err
}

func (s store) FindUnseen(ctx context.Context) error { // want "FindUnseen reads as a query and writes"
	_, err := s.db.ExecContext(ctx, markSeen)
	return err
}

func (s store) ReserveNumber(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO numbers DEFAULT VALUES")
	return err
}

func (s store) FindLoan(ctx context.Context) *sql.Row {
	return s.db.QueryRowContext(ctx, "SELECT id FROM loans")
}

func (s store) issue(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM loans")
	return err
}
