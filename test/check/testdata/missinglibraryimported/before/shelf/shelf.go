package shelf

import (
	"example.com/x/cover"
	"example.com/x/fee"
)

func Cost() int {
	return cover.Width() * fee.PerDay()
}
