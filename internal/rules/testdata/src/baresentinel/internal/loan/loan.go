package loan

import (
	"context"
	"errors"
	"fmt"
	"io"
)

type (
	Loan struct {
		Renewals int
	}

	Service struct{}
)

var ErrBlocked = errors.New("member is blocked")

func (s Service) Lend(ctx context.Context, member string) (Loan, error) {
	if member == "" {
		return Loan{}, ErrBlocked // want "sentinel error with no context"
	}
	return Loan{}, fmt.Errorf("lending to member %s: %w", member, ErrBlocked)
}

func (s Service) Read(_ context.Context) error {
	return io.EOF // want "sentinel error with no context"
}

func (s Service) Renew(ctx context.Context, id string) error {
	err := s.check(ctx, id)
	return err
}

func (s Service) check(context.Context, string) error {
	return ErrBlocked
}

func (l Loan) CanRenew() error {
	return ErrBlocked
}

func (s Service) Return(_ context.Context) error {
	err := ErrBlocked
	return err // want "sentinel error with no context"
}

func (s Service) Close(ctx context.Context, id string) error {
	err := ErrBlocked
	if id != "" {
		err = s.check(ctx, id)
	}
	return err
}
