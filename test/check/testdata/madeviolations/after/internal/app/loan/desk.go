package loan

// Charged once,
const deskFee = 2

// The desk closes on Sunday.
// So a loan ends on Monday.
// The member returns the book.
const deskWeek = 7

func deskCharge(days int) int {
	total := days * deskFee // The total.
	total += deskWeek       // The total.
	return total
}
