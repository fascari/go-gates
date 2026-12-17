package main

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsVetToolCall_ShouldRecognizeOnlyWhatGoVetSends(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{
			name: "should be a vet call when go vet asks for the version",
			args: []string{"-V=full"},
			want: true,
		},
		{
			name: "should be a vet call when go vet asks for the flags",
			args: []string{"-flags"},
			want: true,
		},
		{
			name: "should be a vet call when flags precede the config path",
			args: []string{"-json", "/tmp/vet.cfg"},
			want: true,
		},
		{
			name: "should be a vet call when the config path comes alone",
			args: []string{"/tmp/vet.cfg"},
			want: true,
		},
		{
			name: "should not be a vet call when a subcommand precedes a value that ends in cfg",
			args: []string{"check", "--ci-source", "ci.cfg"},
			want: false,
		},
		{
			name: "should not be a vet call when there are no arguments",
			args: nil,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, isVetToolCall(slices.Concat([]string{"go-gates"}, tt.args)))
		})
	}
}
