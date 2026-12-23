package x

import "os"

type Loan struct {
	id string
}

func (l Loan) Load() ([]byte, error) {
	raw, err := os.ReadFile(l.id)
	if err != nil {
		return nil, nil
	}
	return raw, nil
}

type Fee struct {
	days int
}

func (f Fee) Total(late bool) int {
	if late {
		return f.days
	}
	return 0
}

func Drop(name string) {
	os.Remove(name) //nolint
}

func Die() {
	os.Exit(1)
}
