package annotation

// Renew asks the desk,
// because a member may owe a fee.
//
//	@Summary	Renew a loan
//	@Tags		loans
//	@Router		/loans/{id} [put]
func Renew() {}

// Close asks the desk, // want "longer than two lines"
// because a member may owe a fee,
// and the desk takes the money.
//
//	@Summary	Close a loan
//	@Router		/loans/{id} [delete]
func Close() {}
