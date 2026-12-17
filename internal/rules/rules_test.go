package rules_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/internal/rules"
)

func TestIsHard_ShouldMatchRuleSeverity(t *testing.T) {
	tests := []struct {
		name string
		code string
		want bool
	}{
		{
			name: "should fail the gate when the rule is a nested append",
			code: "S15",
			want: true,
		},
		{
			name: "should fail the gate when the rule is a one-line literal",
			code: "S17",
			want: true,
		},
		{
			name: "should only warn when the rule is a goroutine without recover",
			code: "S18",
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, rules.IsHard(tt.code))
		})
	}
}
