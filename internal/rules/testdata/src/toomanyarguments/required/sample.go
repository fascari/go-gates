package sample

import "toomanyarguments/required/catalog"

var _ catalog.Finder = shelf{}

type shelf struct{}

func (shelf) Find(title, author, year, branch string) string {
	return title
}

func (shelf) Move(title, author, year, branch string) {} // want "4 parameters besides the context"
