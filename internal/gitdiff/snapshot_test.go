package gitdiff

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	dirtyFile   = "dirty.go"
	otherBranch = "other"
	edited      = "package x\n\nvar edited = 1\n"
)

func TestRepo_ChangedSince_ShouldListOnlyWhatChangedAfterTheSnapshot(t *testing.T) {
	afterEveryCommit := time.Date(2100, time.January, 1, 0, 0, 0, 0, time.UTC)
	beforeEveryCommit := time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name  string
		taken time.Time
		act   func(t *testing.T, dir string)
		want  []string
	}{
		{
			name: "should list nothing when nothing changed",
			act:  func(*testing.T, string) {},
		},
		{
			name: "should list nothing when the dirty file was only committed",
			act: func(t *testing.T, dir string) {
				commitAll(t, dir)
			},
		},
		{
			name: "should list a file when it was dirty and changed again",
			act: func(t *testing.T, dir string) {
				write(t, filepath.Join(dir, dirtyFile), edited)
			},
			want: []string{dirtyFile},
		},
		{
			name: "should list a dirty file when it went back to what the base has",
			act: func(t *testing.T, dir string) {
				require.NoError(t, os.Remove(filepath.Join(dir, dirtyFile)))
			},
			want: []string{dirtyFile},
		},
		{
			name: "should list a clean file when it was edited and committed",
			act: func(t *testing.T, dir string) {
				write(t, filepath.Join(dir, committedFile), edited)
				commitAll(t, dir)
			},
			want: []string{committedFile},
		},
		{
			name: "should list a clean file when it was removed",
			act: func(t *testing.T, dir string) {
				require.NoError(t, os.Remove(filepath.Join(dir, committedFile)))
			},
			want: []string{committedFile},
		},
		{
			name:  "should not list the older commits of another branch when it was switched to",
			taken: afterEveryCommit,
			act: func(t *testing.T, dir string) {
				runGit(t, dir, "switch", "-q", otherBranch)
				write(t, filepath.Join(dir, "new.go"), edited)
			},
			want: []string{"new.go"},
		},
		{
			name: "should list the commits of another branch when they are newer than the snapshot",
			act: func(t *testing.T, dir string) {
				runGit(t, dir, "switch", "-q", otherBranch)
			},
			want: []string{"theirs.go"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			runGit(t, repo.dir, "branch", "-m", "trunk")
			runGit(t, repo.dir, "switch", "-q", "-c", otherBranch)
			write(t, filepath.Join(repo.dir, "theirs.go"), "package x\n")
			commitAll(t, repo.dir)
			runGit(t, repo.dir, "switch", "-q", "trunk")
			runGit(t, repo.dir, "switch", "-q", "-c", "topic")
			write(t, filepath.Join(repo.dir, dirtyFile), "package x\n")
			taken := tt.taken
			if taken.IsZero() {
				taken = beforeEveryCommit
			}
			start, err := repo.Snapshot(t.Context(), taken)
			require.NoError(t, err)

			tt.act(t, repo.dir)
			names, err := repo.ChangedFiles(t.Context(), "trunk")
			require.NoError(t, err)
			got, err := repo.ChangedSince(t.Context(), start, Comparison{
				Base:  "trunk",
				Names: names,
			})

			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestRepo_ChangedSince_ShouldUsePathsRelativeToTheModule(t *testing.T) {
	repo := newRepo(t)
	module := filepath.Join(repo.dir, "service")
	require.NoError(t, os.Mkdir(module, 0o755))
	write(t, filepath.Join(module, dirtyFile), "package x\n")
	write(t, filepath.Join(module, "again.go"), "package x\n")
	start, err := repo.Snapshot(t.Context(), time.Unix(0, 0))
	require.NoError(t, err)
	write(t, filepath.Join(module, "again.go"), edited)
	inModule := Open(module, repo.program)
	names, err := inModule.ChangedFiles(t.Context(), "")
	require.NoError(t, err)

	got, err := inModule.ChangedSince(t.Context(), start, Comparison{
		Names: names,
	})

	require.NoError(t, err)
	require.Equal(t, []string{"again.go"}, got)
}

func commitAll(t *testing.T, dir string) {
	t.Helper()
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "change")
}
