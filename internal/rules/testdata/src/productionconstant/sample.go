package productionconstant

type status string

const (
	limit = 3

	active status = "active"
)

func maxLoans() int {
	return limit
}

func initial() status {
	return active
}
