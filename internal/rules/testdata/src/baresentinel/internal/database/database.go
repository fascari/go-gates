package database

import (
	"context"
	"errors"
)

var ErrClosed = errors.New("closed")

func Ping(context.Context) error {
	return ErrClosed
}
