package gates

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestHasPlaceholder_ShouldBeTrueForAnAngleBracketedWord(t *testing.T) {
	tests := []struct {
		name    string
		command string
	}{
		{
			name:    "should be true when a path holds a placeholder",
			command: "tools/bin/check.sh ./<service>/...",
		},
		{
			name:    "should be true when a flag value holds a placeholder",
			command: "nitpicker check --type=lego --path=<service>",
		},
		{
			name:    "should be true when the placeholder has hyphens, digits and underscores",
			command: "run <service-name_2>",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.True(t, hasPlaceholder(tt.command))
		})
	}
}

func TestHasPlaceholder_ShouldBeFalseForShellRedirection(t *testing.T) {
	tests := []struct {
		name    string
		command string
	}{
		{
			name:    "should be false when the command reads a file",
			command: "cmd < arquivo",
		},
		{
			name:    "should be false when the command redirects both ways",
			command: "cmd < in.txt > out.txt",
		},
		{
			name:    "should be false when the redirection has no spaces",
			command: "cmd <in >out",
		},
		{
			name:    "should be false when the angle bracket is never closed",
			command: "echo a<b",
		},
		{
			name:    "should be false when the brackets hold a number",
			command: "echo <1>",
		},
		{
			name:    "should be false when the command has no brackets",
			command: "go test ./...",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.False(t, hasPlaceholder(tt.command))
		})
	}
}

func TestChecker_UnreadConfigNote_ShouldNameWhyTheConfigIsNotRead(t *testing.T) {
	tests := []struct {
		name   string
		opts   options
		nested string
		want   string
	}{
		{
			name: "should name --no-config",
			opts: options{noConfig: true},
			want: noteNoConfig,
		},
		{
			name: "should name the check flags",
			opts: options{explicitChecks: true},
			want: noteCheckFlags,
		},
		{
			name:   "should name the enclosing run when the default file would be read inside one",
			nested: nestedOn,
			want:   noteNested,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(nestedEnv, tt.nested)
			c := &checker{opts: tt.opts}

			note, skipped := c.unreadConfigNote()

			require.True(t, skipped)
			require.Equal(t, tt.want, note)
		})
	}
}

func TestChecker_UnreadConfigNote_ShouldLeaveTheConfigToBeRead(t *testing.T) {
	tests := []struct {
		name   string
		opts   options
		nested string
	}{
		{
			name: "should read it when nothing asks otherwise",
		},
		{
			name:   "should read it when the nested variable is set to something other than on",
			nested: "0",
		},
		{
			name:   "should read the file named by --config even inside a go-gates run",
			opts:   options{config: "custom.md"},
			nested: nestedOn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(nestedEnv, tt.nested)
			c := &checker{opts: tt.opts}

			note, skipped := c.unreadConfigNote()

			require.False(t, skipped)
			require.Empty(t, note)
		})
	}
}

func TestChecker_LoadRepoConfig_ShouldRefuseAFileItCannotUse(t *testing.T) {
	tests := []struct {
		name    string
		file    string
		wantErr string
	}{
		{
			name:    "should refuse a check with a placeholder",
			file:    "placeholder.md",
			wantErr: "records a check with a placeholder, which cannot run as written: tools/check.sh ./<service>/...",
		},
		{
			name:    "should refuse an unknown label",
			file:    "unknownlabel.md",
			wantErr: `unknown label "Domain:"`,
		},
		{
			name:    "should refuse a domain that is not a directory",
			file:    "unknowndomain.md",
			wantErr: "domain lone is not a directory of ",
		},
		{
			name:    "should refuse an unknown value for the doc comments",
			file:    "unknowndocs.md",
			wantErr: `Doc comments: takes "required by the linter" or "none", not "yes"`,
		},
		{
			name:    "should refuse a waiver that names no rule",
			file:    "unknownwaiver.md",
			wantErr: `waiver "S99" names no style rule`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{
				root: t.TempDir(),
				opts: options{
					config: filepath.Join("testdata", "repoconfig", tt.file),
				},
			}

			require.ErrorContains(t, c.loadRepoConfig(t.Context()), tt.wantErr)
		})
	}
}

func TestChecker_LoadRepoConfig_ShouldReadTheDocCommentsWhateverTheCheckFlags(t *testing.T) {
	tests := []struct {
		name           string
		explicitChecks bool
	}{
		{
			name: "should read them when the file is read",
		},
		{
			name:           "should read them when a check flag takes the place of the file",
			explicitChecks: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &checker{
				root: t.TempDir(),
				opts: options{
					config:         filepath.Join("testdata", "repoconfig", "requireddocs.md"),
					explicitChecks: tt.explicitChecks,
				},
			}

			require.NoError(t, c.loadRepoConfig(t.Context()))
			require.Equal(t, "required by the linter", c.opts.docComments)
			require.Contains(t, c.configNote, "requireddocs.md")
		})
	}
}
