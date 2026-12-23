package gates

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestChangeIn_ShouldTellWhatTheExistingGoFilesDoNotShow(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, "kept.go", "pkg/removed_test.go", "nested/n.go", "pkg/testdata/case/t.go")
	writeFile(t, filepath.Join(root, "nested/go.mod"), "module nested\n")
	writeFile(t, filepath.Join(root, "pkg/testdata/case/go.mod"), "module fixture\n")
	names := []string{
		"go.sum", "kept.go", "nested/go.mod", "nested/n.go", "README.md", "pkg/removed.go",
		"pkg/testdata/case/go.mod", "pkg/testdata/case/removed.go",
	}

	got := changeIn(root, names)

	require.Equal(t, change{
		removed: []string{"pkg/removed.go"},
		widowed: []string{"pkg/removed_test.go"},
		module:  true,
		nested:  []string{"nested"},
	}, got)
}
