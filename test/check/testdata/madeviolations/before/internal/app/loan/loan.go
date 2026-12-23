package loan

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
)

var ErrNotFound = errors.New("loan not found")

type Loan struct {
	ID   string
	Days int
}

func Close(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM loans WHERE id = ?", id)
	if err != nil {
		slog.Error("closing a loan", "error", err)
		return nil
	}
	return nil
}

func Reopen(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "UPDATE loans SET open = 1 WHERE id = ?", id)
	if err != nil {
		slog.Error("reopening a loan", "error", err)
		err = nil
	}
	return err
}

func Find(ctx context.Context, db *sql.DB, id string) (Loan, error) {
	var found Loan
	err := db.QueryRowContext(ctx, "SELECT id, days FROM loans WHERE id = ?", id).Scan(&found.ID, &found.Days)
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{}, ErrNotFound
	}
	return found, err
}

func NextNumber(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "SELECT value + 1 FROM counters")
	return err
}

func Warn(err error) {
	if err != nil {
		slog.Warn("a loan failed")
		slog.Info("the cause", "error", err)
	}
}

func Total(days int) int {
	return double(days)
}

func double(days int) int {
	return times(days, 2)
}

func times(days, factor int) int {
	return days * factor
}
