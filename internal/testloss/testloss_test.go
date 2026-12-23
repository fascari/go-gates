package testloss

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	loanFile = "loan_test.go"
)

func TestCompare_ShouldReportWhatAChangeTakesFromTheTests(t *testing.T) {
	tests := []struct {
		name   string
		change string
		want   []Loss
	}{
		{
			name:   "should report a test that is gone",
			change: "removed",
			want: []Loss{
				{
					File:    loanFile,
					Line:    1,
					Message: "test removed: TestLoan_ShouldRejectABlockedMember",
				},
			},
		},
		{
			name:   "should report a removed file once",
			change: "filegone",
			want: []Loss{
				{
					File:    loanFile,
					Line:    1,
					Message: "test file removed with 2 test(s)",
				},
			},
		},
		{
			name:   "should accept a test that moved to another file",
			change: "moved",
		},
		{
			name:   "should accept a test that was renamed and reworded",
			change: "renamed",
		},
		{
			name:   "should report a skip added to a test and a new test that always skips, but not one that needs a tool",
			change: "skipped",
			want: []Loss{
				{
					File:    loanFile,
					Line:    12,
					Message: "new skip in TestLoan_ShouldRenew",
				},
				{
					File:    loanFile,
					Line:    26,
					Message: "new skip in TestCatalog_ShouldSearch",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, Compare(changeFrom(t, tt.change)))
		})
	}
}

func TestCompare_ShouldStayQuietAboutAFileThatDoesNotParse(t *testing.T) {
	files := changeFrom(t, "removed")
	files[0].After = files[0].After[:len(files[0].After)/2]

	require.Empty(t, Compare(files))
}

func changeFrom(t *testing.T, name string) []File {
	t.Helper()
	before := textsOf(t, filepath.Join("testdata", name, "before"))
	after := textsOf(t, filepath.Join("testdata", name, "after"))
	names := slices.Concat(slices.Collect(maps.Keys(before)), slices.Collect(maps.Keys(after)))
	slices.Sort(names)
	names = slices.Compact(names)
	files := make([]File, 0, len(names))
	for _, file := range names {
		files = append(files, File{
			Name:   file,
			Before: before[file],
			After:  after[file],
		})
	}
	return files
}

func textsOf(t *testing.T, dir string) map[string]string {
	t.Helper()
	texts := map[string]string{}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return texts
	}
	require.NoError(t, err)
	for _, entry := range entries {
		text, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		require.NoError(t, err)
		texts[entry.Name()] = string(text)
	}
	return texts
}
