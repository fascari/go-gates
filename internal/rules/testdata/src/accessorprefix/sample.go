package sample

import "accessorprefix/catalog"

type Loan struct{}

func (Loan) GetMember() string { // want "Get or Set prefix"
	return ""
}

func (Loan) SetMember(name string) {} // want "Get or Set prefix"

func getBranch() string { // want "Get or Set prefix"
	return ""
}

func (Loan) Get(id string) {}

func (Loan) Set(value string) {}

func (Loan) Settle() {}

func setUpBranch() {}

type shelf struct{}

func (shelf) GetBook() string {
	return ""
}

var _ catalog.Reader = shelf{}
