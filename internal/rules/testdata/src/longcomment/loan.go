// Package longcomment lends books.
//
// Its doc comment belongs to another rule.
package longcomment

// Two lines are enough,
// because the code says the rest.
const fee = 2

// The desk closes on Sunday, // want "comment longer than two lines"
// so a loan never ends on that day,
// and the member returns the book on Monday.
const days = 14

// The desk closes on Sunday. // want "longer than two lines"
//
// So a loan ends on Monday.
const week = 7

// Directives are not counted,
// because nobody reads them as text.
//
//nolint:unused
//go:noinline
func late(n int) bool {
	// The loan. // want "longer than two lines"
	/*
		A late loan is closed.
	*/
	return n > days
}

// TODO: charge a fee. // want "longer than two lines"
// The desk decides how much,
// and when.
func charge() int {
	return fee * week
}
