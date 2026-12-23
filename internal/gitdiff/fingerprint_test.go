package gitdiff

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRepo_Fingerprint_ShouldFollowTheContentOfTheTree(t *testing.T) {
	repo := newRepo(t)
	current := func() string {
		got, err := repo.Fingerprint(t.Context())
		require.NoError(t, err)
		return got
	}
	clean := current()

	write(t, filepath.Join(repo.dir, committedFile), "package x\n\nvar a = 2\n")
	edited := current()
	write(t, filepath.Join(repo.dir, "new.go"), "package x\n")
	added := current()
	write(t, filepath.Join(repo.dir, "new.go"), "package y\n")
	rewritten := current()
	require.Len(t, map[string]bool{clean: true, edited: true, added: true, rewritten: true}, 4)

	require.NoError(t, os.Remove(filepath.Join(repo.dir, "new.go")))
	write(t, filepath.Join(repo.dir, committedFile), "package x\n\nvar a = 1\n")
	require.Equal(t, clean, current())
}
