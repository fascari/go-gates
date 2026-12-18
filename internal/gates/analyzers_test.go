package gates

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChecker_FormatFinding_ShouldGradeAFindingByItsRule(t *testing.T) {
	tests := []struct {
		name     string
		category string
		waive    waivers
		want     string
	}{
		{
			name:     "should fail the gate when the rule is hard",
			category: "S15",
			want:     "HARD  S15  a.go:3  msg",
		},
		{
			name:     "should only warn when the rule is advisory",
			category: "S18",
			want:     "WARN  S18  a.go:3  msg",
		},
		{
			name:     "should warn and name the waiver when the project waived a hard rule",
			category: "S17",
			waive:    waivers{"S17"},
			want:     "WARN  S17  a.go:3  msg (waived by the project)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{opts: options{waive: tt.waive}}

			diagnostic := vetDiagnostic{
				Category: tt.category,
				Message:  "msg",
			}

			got := c.formatFinding(diagnostic, "a.go", 3)

			require.Equal(t, tt.want, got)
		})
	}
}

func TestDecodeVet_ShouldCollectTheDiagnosticsOfEveryPackage(t *testing.T) {
	tests := []struct {
		name    string
		stream  string
		want    []vetDiagnostic
		wantErr bool
	}{
		{
			name:   "should collect nothing when go vet printed nothing",
			stream: "",
			want:   nil,
		},
		{
			name: "should collect the diagnostics of each JSON object in the stream",
			stream: `{"example.com/a":{"nestedappend":[{"posn":"/r/a.go:3:4","category":"X1","message":"m1"}]}}
{"example.com/b":{"goroutinerecover":[{"posn":"/r/b.go:5:1","category":"X2","message":"m2"}]}}`,
			want: []vetDiagnostic{
				{
					Posn:     "/r/a.go:3:4",
					Category: "X1",
					Message:  "m1",
				},
				{
					Posn:     "/r/b.go:5:1",
					Category: "X2",
					Message:  "m2",
				},
			},
		},
		{
			name:    "should fail when the output is not JSON",
			stream:  "not json",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decodeVet(strings.NewReader(tt.stream))

			require.Equal(t, tt.wantErr, err != nil)
			require.ElementsMatch(t, tt.want, got)
		})
	}
}

func TestChecker_Locate_ShouldMakePositionsRelativeToTheRoot(t *testing.T) {
	tests := []struct {
		name     string
		posn     string
		wantFile string
		wantLine int
		wantOK   bool
	}{
		{
			name:     "should return the relative path and the line when the position parses",
			posn:     "/r/pkg/a.go:12:3",
			wantFile: "pkg/a.go",
			wantLine: 12,
			wantOK:   true,
		},
		{
			name:   "should reject a position it cannot parse",
			posn:   "nonsense",
			wantOK: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{root: "/r"}

			file, line, ok := c.locate(tt.posn)

			require.Equal(t, tt.wantOK, ok)
			require.Equal(t, tt.wantFile, file)
			require.Equal(t, tt.wantLine, line)
		})
	}
}

func TestChecker_Render_ShouldListEachFindingInScopeOnceInFileOrder(t *testing.T) {
	c := &checker{root: "/r"}
	reported := vetDiagnostic{
		Posn:     "/r/b.go:9:2",
		Category: "S15",
		Message:  "nested append",
	}
	diagnostics := []vetDiagnostic{
		reported,
		{
			Posn:     "/r/a.go:4:1",
			Category: "S18",
			Message:  "goroutine",
		},
		reported,
		{
			Posn:     "/r/gen.go:1:1",
			Category: "S16",
			Message:  "generated",
		},
	}

	got, err := c.render(t.Context(), diagnostics, []string{"a.go", "b.go"})

	require.NoError(t, err)
	require.Equal(t, []string{
		"WARN  S18  a.go:4  goroutine",
		"HARD  S15  b.go:9  nested append",
	}, got)
}

func TestChecker_UnreadFindings_ShouldFailWhenGoListFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/x\n")
	c := &checker{
		root: root,
		pkgs: []string{"./missing"},
	}

	_, err := c.unreadFindings(t.Context(), []string{"x.go"})

	require.ErrorContains(t, err, "listing the files a build constraint excludes")
}
