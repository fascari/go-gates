package sample

import (
	"context"
	"io/fs"
)

func Reserve(ctx context.Context, book, member, branch, note string) {} // want "4 parameters besides the context, at most 3"

func Renew(ctx context.Context, book, member, branch string) {}

type disk struct{}

func (disk) Open(name string) (fs.File, error) {
	return nil, nil
}
