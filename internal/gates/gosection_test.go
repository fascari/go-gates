package gates

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	ciFile     = "ci.yml"
	imageBuild = "image build"
	oldDate    = "2000-01-01"
	futureDate = "2999-01-01"
)

func TestParseGoSection_ShouldReadWhatTheSectionRecords(t *testing.T) {
	tests := []struct {
		name string
		text string
		want repoConfig
	}{
		{
			name: "should turn each kind of recorded line into its own list",
			text: sectionText(
				"# acme-widgets",
				"",
				"## Go",
				"Go version: 1.26",
				"CI checks:",
				"- echo first-check (CI: ci.yml:3)",
				"- CI only: image build (CI: ci.yml:9), needs the registry",
				"- echo second-check",
				"CI sources: ci.yml other.yml",
				"Domains: internal/loan internal/catalog",
				"Doc comments: required by the linter",
				"Test: go test ./...",
				"Waivers:",
				"- S7: hand-written doubles, per CODEOWNERS:24",
				"- gochecknoglobals: package level vars, per lint.yml:2",
				"Updated: 2000-01-01",
				"",
				"## Branch",
				"Name: x",
			),
			want: repoConfig{
				repoLints:   stringList{"echo first-check", "echo second-check"},
				ciOnly:      stringList{imageBuild},
				ciSources:   stringList{ciFile, "other.yml"},
				configDate:  oldDate,
				waive:       waivers{"S7", "gochecknoglobals"},
				domains:     []string{"internal/loan", "internal/catalog"},
				docComments: docsRequired,
			},
		},
		{
			name: "should tell that the project has no domains when the line says none",
			text: sectionText(
				"## Go",
				"Domains: none",
			),
			want: repoConfig{
				noDomains: true,
			},
		},
		{
			name: "should keep what it cannot read as problems",
			text: sectionText(
				"## Go",
				"Mocks: written by hand",
				"Domain: internal/loan",
				"Waivers: S7",
			),
			want: repoConfig{
				problems: []string{
					`unknown label "Domain:"`,
					`"Waivers: S7" is not read; write one bullet per item below the label`,
				},
			},
		},
		{
			name: "should drop the whole CI marker when it holds parentheses",
			text: sectionText(
				"## Go",
				"CI checks:",
				"- tools/check.sh ./mcps/... (CI: mcps/ci.yml, step `check`, which runs gofmt (and vet))",
			),
			want: repoConfig{
				repoLints: stringList{"tools/check.sh ./mcps/..."},
			},
		},
		{
			name: "should drop the spaces before the CI marker when there are several",
			text: sectionText(
				"## Go",
				"CI checks:",
				"- echo b:c  (CI: x:1)",
			),
			want: repoConfig{
				repoLints: stringList{"echo b:c"},
			},
		},
		{
			name: "should keep a command that has no CI marker as written",
			text: sectionText(
				"## Go",
				"CI checks:",
				`- docker run --rm -v "$PWD":/src golang:1.26 go run ./x < in.txt`,
			),
			want: repoConfig{
				repoLints: stringList{`docker run --rm -v "$PWD":/src golang:1.26 go run ./x < in.txt`},
			},
		},
		{
			name: "should name a CI-only check by the text up to its comma when it has no CI marker",
			text: sectionText(
				"## Go",
				"CI checks:",
				"- CI only: image build, needs the registry",
			),
			want: repoConfig{
				ciOnly: stringList{imageBuild},
			},
		},
		{
			name: "should record no waivers when the line says none",
			text: sectionText(
				"## Go",
				"Waivers: none",
				"- S7: not a waiver",
			),
			want: repoConfig{},
		},
		{
			name: "should record no sources when the line says none",
			text: sectionText(
				"## Go",
				"CI sources: none",
			),
			want: repoConfig{},
		},
		{
			name: "should end a bullet list at the first line that is not a bullet",
			text: sectionText(
				"## Go",
				"CI checks:",
				"- echo kept",
				"",
				"- echo dropped",
				"Test: go test ./...",
				"- echo also dropped",
			),
			want: repoConfig{
				repoLints: stringList{"echo kept"},
			},
		},
		{
			name: "should keep the lines of other sections out of the lists",
			text: sectionText(
				"## Go",
				"CI checks:",
				"- echo only-check (CI: ci.yml:1)",
				"Waivers: none",
				"Updated: 2999-01-01",
				"",
				"## Branch",
				"CI checks:",
				"- echo leaked",
				"Waivers:",
				"- S7: leaked",
				"Updated: 1999-01-01",
			),
			want: repoConfig{
				repoLints:  stringList{"echo only-check"},
				configDate: futureDate,
			},
		},
		{
			name: "should read a section that has CRLF line endings",
			text: strings.ReplaceAll(sectionText(
				"## Go",
				"CI checks:",
				"- echo crlf (CI: ci.yml:1)",
				"Updated: 2999-01-01",
			), "\n", "\r\n"),
			want: repoConfig{
				repoLints:  stringList{"echo crlf"},
				configDate: futureDate,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseGoSection(tt.text)

			require.True(t, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestParseGoSection_ShouldReportNoSectionWithoutAGoHeading(t *testing.T) {
	tests := []struct {
		name string
		text string
	}{
		{
			name: "should report none when the file is empty",
			text: "",
		},
		{
			name: "should report none when the file holds only another section",
			text: sectionText("## Branch", "Name: x"),
		},
		{
			name: "should report none when the heading only starts with Go",
			text: sectionText("## Golang", "CI checks:", "- echo x"),
		},
		{
			name: "should report none when the Go heading is a subsection",
			text: sectionText("### Go", "CI checks:", "- echo x"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseGoSection(tt.text)

			require.False(t, ok)
			require.Equal(t, repoConfig{}, got)
		})
	}
}

func sectionText(rows ...string) string {
	return strings.Join(rows, "\n") + "\n"
}
