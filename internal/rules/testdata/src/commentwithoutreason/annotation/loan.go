package annotation

// @Summary	Renew a loan
// @Tags		loans
// @Success	200	{object}	Loan
// @Router		/loans/{id} [put]
func Renew() {}

// Close closes a loan. // want "gives no reason"
//
//	@Summary	Close a loan
//	@Router		/loans/{id} [delete]
func Close() {}

// Open waits, because the desk opens at nine.
//
//	@Summary	Open the desk
func Open() {}

// @Summary List the loans because the desk asks
//
// List lists the loans. // want "gives no reason"
func List() {} // The list. // want "gives no reason"

// Lists by mail to desk@example.com. // want "gives no reason"
func Mail() {}
