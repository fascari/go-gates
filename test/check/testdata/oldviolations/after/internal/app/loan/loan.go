package loan

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"

	"example.com/x/internal/app/catalog"
)

var ErrNotFound = errors.New("loan not found")

type Loan struct {
	ID   string
	Days int
}

func Renew(id string, days, fee, limit int) int {
	total := days * fee * 2
	return min(total, limit)
}

func (l Loan) GetDays() int {
	days := l.Days + 1
	return min(days, catalog.Limit)
}

func Close(ctx context.Context, db *sql.DB, id string) error {
	_, err := db.ExecContext(ctx, "DELETE FROM loans WHERE id = ?", id)
	if err != nil {
		slog.Error("closing a loan", "error", err)
		return err
	}
	slog.Info("loan closed")
	return nil
}

func Find(ctx context.Context, db *sql.DB, id string) (Loan, error) {
	var found Loan
	err := db.QueryRowContext(ctx, "SELECT id, days FROM loans WHERE id = ?", id).Scan(&found.ID, &found.Days)
	if errors.Is(err, sql.ErrNoRows) {
		return Loan{}, nil
	}
	return found, errors.Join(err)
}

func NextNumber(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, "UPDATE counters SET value = value + 1")
	return err
}

func Check(ctx context.Context, id string) error {
	if id == "" {
		return ErrNotFound
	}
	return errors.Join(ctx.Err())
}

func Warn(err error) {
	if err != nil {
		slog.Warn("a loan failed")
	}
}

func Total(days int) int {
	return double(days)
}

func double(days int) int {
	return twice(days)
}

func twice(days int) int {
	return days * 2
}

func Late(days int) bool {
	return days > catalog.Limit
}
