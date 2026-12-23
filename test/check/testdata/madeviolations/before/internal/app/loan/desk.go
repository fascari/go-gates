package loan

// Charged once,
// because the desk has no cashier.
const deskFee = 2

// The desk closes on Sunday.
// So a loan ends on Monday.
const deskWeek = 7

func deskCharge(days int) int {
	total := days * deskFee // The total.
	return total + deskWeek
}
