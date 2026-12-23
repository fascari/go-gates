package loan

import (
	"context"
	"errors"
	"strings"
)

type Desk struct{}

var ErrBlocked = errors.New("member is blocked")

func (d Desk) Lend(_ context.Context, member string) error {
	if clean(member) == "" {
		return ErrBlocked
	}
	return nil
}

func clean(member string) string {
	return strings.TrimSpace(member)
}
