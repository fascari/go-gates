package gates

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecodeVet_ShouldCollectTheDiagnosticsOfEveryPackage(t *testing.T) {
	stream := `{"example.com/a":{"nestedappend":[{"posn":"/r/a.go:3:4","category":"X1","message":"m1"}]}}
{"example.com/b":{"goroutinerecover":[{"posn":"/r/b.go:5:1","category":"X2","message":"m2"}]}}`

	got, err := decodeVet(strings.NewReader(stream))

	require.NoError(t, err)
	require.Equal(t, []vetDiagnostic{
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
	}, got)
}

func TestDecodeVet_ShouldFailWhenTheStreamIsNotAnalyzerOutput(t *testing.T) {
	tests := []struct {
		name    string
		stream  string
		wantErr string
	}{
		{
			name:    "should fail when the output is not JSON",
			stream:  "not json",
			wantErr: "invalid character",
		},
		{
			name:    "should name the analyzer when it failed instead of reporting",
			stream:  `{"example.com/a":{"goroutinerecover":{"error":"boom"},"nestedappend":[]}}`,
			wantErr: "analyzer goroutinerecover failed on example.com/a: boom",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeVet(strings.NewReader(tt.stream))

			require.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestChecker_Render_ShouldListEachFindingInScopeOnceInFileOrder(t *testing.T) {
	c := &checker{
		root: "/r",
		opts: options{
			all: true,
		},
		hardCodes: map[string]bool{
			nestedAppend().category: true,
		},
	}
	generated := vetDiagnostic{
		Posn:     "/r/gen.go:1:1",
		Category: "S16",
		Message:  "generated",
	}
	diagnostics := []vetDiagnostic{vetOf(nestedAppend()), vetOf(unrecovered()), vetOf(nestedAppend()), generated}

	got, err := c.render(t.Context(), diagnostics, scopeOf(nestedAppend(), unrecovered()))

	require.NoError(t, err)
	require.Equal(t, []finding{unrecovered(), asHard(nestedAppend())}, got)
}

func TestChecker_Render_ShouldDemoteAHardRuleTheProjectWaived(t *testing.T) {
	c := &checker{
		root: "/r",
		opts: options{
			all:   true,
			waive: waivers{nestedAppend().category},
		},
		hardCodes: map[string]bool{
			nestedAppend().category: true,
		},
	}
	waived := nestedAppend()
	waived.waived = true

	got, err := c.render(t.Context(), []vetDiagnostic{vetOf(nestedAppend())}, scopeOf(nestedAppend()))

	require.NoError(t, err)
	require.Equal(t, []finding{waived}, got)
	require.Equal(t, "WARN  S15  b.go:9  nested append (waived by the project)", got[0].String())
}

func TestFinding_String_ShouldPrefixTheSeverity(t *testing.T) {
	tests := []struct {
		name    string
		finding finding
		want    string
	}{
		{
			name:    "should say hard when the finding fails the gate",
			finding: asHard(nestedAppend()),
			want:    "HARD  S15  b.go:9  nested append",
		},
		{
			name:    "should say warn when the finding does not fail the gate",
			finding: unrecovered(),
			want:    "WARN  S18  a.go:4  goroutine",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.finding.String())
		})
	}
}

func nestedAppend() finding {
	return finding{
		file:     "b.go",
		line:     9,
		category: "S15",
		message:  "nested append",
	}
}

func unrecovered() finding {
	return finding{
		file:     "a.go",
		line:     4,
		category: "S18",
		message:  "goroutine",
	}
}

func asHard(f finding) finding {
	f.hard = true
	return f
}

func vetOf(f finding) vetDiagnostic {
	return vetDiagnostic{
		Posn:     fmt.Sprintf("/r/%s:%d:1", f.file, f.line),
		Category: f.category,
		Message:  f.message,
	}
}

func scopeOf(found ...finding) map[string]bool {
	scope := map[string]bool{}
	for _, f := range found {
		scope[f.file] = true
	}
	return scope
}

func TestChecker_UnreadFindings_ShouldFailWhenGoListFails(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/x\n")
	c := &checker{
		root: root,
		pkgs: []string{"./missing"},
	}

	_, err := c.unreadFindings(t.Context(), map[string]bool{"x.go": true})

	require.ErrorContains(t, err, "listing the files a build constraint excludes")
}
