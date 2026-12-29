package loan

import "example.com/x/fee"

func Total(days int) int {
	return days * fee.PerDay()
}
