// Package optional lends books.
package optional

import (
	// The driver registers itself.
	_ "embed"
	"errors"
	_ "image/png" // Decodes covers.
	"strings"     // Trims titles. // want "gives no reason"
)

//go:generate echo loan

//nolint:gochecknoglobals // The catalog is fixed.
var catalog = []string{"dune"}

// ErrLate is returned for a late loan. // want "comment gives no reason; delete it, or state the reason the code cannot show"
var ErrLate = errors.New("late")

// Loan is a loan. // want "gives no reason"
type Loan struct {
	// Days counts working days. // want "gives no reason"
	Days int
	Fee  int // In cents. // want "gives no reason"
}

// Renew adds a week BECAUSE the desk closes on Sunday.
func (l Loan) Renew() Loan {
	l.Days += 7 // The desk counts from zero, so a week is seven.
	/* A renewal is free. */ // want "gives no reason"
	return l
}

// TODO(desk): charge a fee.
func (l Loan) Close() error {
	// FIXME: the desk may be closed.
	if l.Days > 14 {
		// Unless the member asked, a late loan stays open.
		return ErrLate
	}
	// The sole reason is untilted. // want "gives no reason"
	return nil
}

// It holds otherwise.
//
//nolint:unused
func title(name string) string {
	// Trim the name. // want "gives no reason"
	//nolint:staticcheck
	return strings.TrimSpace(name) //nolint
}

// A loan ends on a working day,
// and the desk closes on Sunday,
// so three lines belong to another rule.
func days() int {
	return len(catalog)
}
