package rules

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fascari/go-gates/docs"
)

func TestHardCodes_ShouldMatchRuleSeverity(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		project Project
		want    bool
	}{
		{
			name: "should fail the gate when a test uses testify assert",
			code: "S3",
			want: true,
		},
		{
			name: "should only warn when the rule is a goroutine without recover",
			code: "S18",
			want: false,
		},
		{
			name: "should only warn when the project generates no mocks and a double is hand-written",
			code: "S7",
			want: false,
		},
		{
			name: "should fail the gate when the project generates mocks and a double is hand-written",
			code: "S7",
			project: Project{
				GeneratesMocks: true,
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, HardCodes(tt.project)[tt.code])
		})
	}
}

func TestCodes_ShouldBeDocumentedWithTheirLevel(t *testing.T) {
	hard := HardCodes(Project{})
	for _, code := range Codes() {
		level := "WARN"
		if hard[code] {
			level = "HARD"
		}
		require.Contains(t, docs.Rules, "| "+code+" | "+level)
	}
}
