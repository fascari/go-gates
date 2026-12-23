package required

// MaxDays is the longest loan.
const MaxDays = 14

const (
	// Fee is charged once.
	Fee = 2
	// Discount is taken once. // want "gives no reason"
	discount = 1
)

// Desk lends books.
type Desk struct {
	// Name is on the door. // want "gives no reason"
	Name string
}

// Drawer keeps cards. // want "gives no reason"
type drawer[T any] struct {
	card T
}

// Shelf keeps books.
type Shelf[T any] struct {
	book T
}

// Book returns the book.
func (s *Shelf[T]) Book() T {
	return s.book
}

// Card returns the card. // want "gives no reason"
func (d drawer[T]) Card() T {
	return d.card
}

// Open opens the desk.
func Open() Desk {
	// Build the desk. // want "gives no reason"
	return Desk{}
}

// Close closes the desk. // want "gives no reason"
// It returns nothing.
func Close() {}

// total adds the fees. // want "gives no reason"
func total() int {
	return Fee - discount
}
