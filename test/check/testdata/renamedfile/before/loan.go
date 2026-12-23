package x

type Loan struct {
	Days int
}

func (l Loan) GetDays() int {
	return l.Days
}

func (l Loan) IsLate() bool {
	return l.Days > 14
}
