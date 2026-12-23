package clean

import (
	"errors"
	"testing"
)

func TestFind_ShouldLookUpLoansByID(t *testing.T) {
	loans := []Loan{
		{
			ID:     "LOAN001",
			Status: "active",
		},
	}
	tests := []struct {
		name string
		id   string
		want Loan
		err  error
	}{
		{
			name: "should return the loan when present",
			id:   "LOAN001",
			want: Loan{
				ID:     "LOAN001",
				Status: "active",
			},
		},
		{
			name: "should return not found when absent",
			id:   "LOAN009",
			err:  ErrNotFound,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Find(loans, tt.id)
			if !errors.Is(err, tt.err) {
				t.Fatalf("err = %v, want %v", err, tt.err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
