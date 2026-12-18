package rules_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/fascari/go-gates/internal/rules"
)

const (
	sourceFile   = "sample.go"
	testFile     = "sample_test.go"
	emptyPackage = "package sample\n"

	testifyAssertStub = `package assert

import "testing"

type Assertions struct{}

func New(t testing.TB) *Assertions {
	return &Assertions{}
}

func Equal(t testing.TB, want, got any) bool {
	return want == got
}

func (a *Assertions) Equal(want, got any) bool {
	return want == got
}
`
	errgroupStub = `package errgroup

type Group struct{}

func (g *Group) Go(f func() error) {}
`
)

func TestIsHard_ShouldMatchRuleSeverity(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		project rules.Project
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
			project: rules.Project{
				GeneratesMocks: true,
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, rules.IsHard(tt.code, tt.project))
		})
	}
}

func runAnalyzer(t *testing.T, analyzer *analysis.Analyzer, files map[string]string) {
	t.Helper()
	sources := make(map[string]string, len(files))
	for name, text := range files {
		if !strings.Contains(name, "/") {
			name = "sample/" + name
		}
		sources[name] = text
	}
	dir, cleanup, err := analysistest.WriteFiles(sources)
	require.NoError(t, err)
	t.Cleanup(cleanup)

	analysistest.Run(t, dir, analyzer, "sample")
}
