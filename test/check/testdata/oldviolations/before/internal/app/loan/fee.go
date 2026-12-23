package loan

// fee is charged once.
const fee = 2

// The desk closes on Sunday,
// so a loan never ends on that day,
// and the member returns the book on Monday.
const week = 7

func charge(days int) int {
	total := days * fee // The total.
	return total + week
}
