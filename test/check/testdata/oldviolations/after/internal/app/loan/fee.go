package loan

const discount = 1

// The desk closes on Sunday,
// so a loan never ends on that day,
// and the member returns the book on Monday.
const week = 7

// fee is charged once.
const fee = 3

func charge(days int) int {
	total := days*fee - discount // The total.
	return total + week
}
