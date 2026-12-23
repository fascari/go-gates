package gitdiff

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	committedFile = "a.go"
)

func TestParseHunks_ShouldListTheLinesEachHunkAdds(t *testing.T) {
	tests := []struct {
		name string
		diff string
		want []int
	}{
		{
			name: "should list every line when a hunk has a count",
			diff: "@@ -3,0 +4,2 @@ func a() {\n+x\n+y\n",
			want: []int{4, 5},
		},
		{
			name: "should list one line when a hunk has no count",
			diff: "@@ -7 +8 @@\n-old\n+new\n",
			want: []int{8},
		},
		{
			name: "should list nothing when a hunk only deletes",
			diff: "@@ -5,2 +4,0 @@\n-x\n-y\n",
			want: nil,
		},
		{
			name: "should list the lines of every hunk when there are several",
			diff: "@@ -1 +1 @@\n-a\n+b\n@@ -9,0 +10,1 @@\n+c\n",
			want: []int{1, 10},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseHunks(committedFile, tt.diff)
			var lines []int
			for n := 1; n <= 20; n++ {
				if got.Has(n) {
					lines = append(lines, n)
				}
			}
			require.Equal(t, tt.want, lines)
		})
	}
}

func newRepo(t *testing.T) Repo {
	t.Helper()
	dir := t.TempDir()
	repo := Open(dir, "git")
	runGit(t, dir, "init", "-q", "-b", "main")
	write(t, filepath.Join(dir, committedFile), "package x\n\nvar a = 1\n")
	write(t, filepath.Join(dir, "notes.txt"), "x\n")
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "init")
	return repo
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	identity := []string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}
	cmd := exec.CommandContext(t.Context(), "git", append(identity, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func write(t *testing.T, path, text string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
}

func TestRepo_ChangedFiles_ShouldListEditedAndUntrackedFiles(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, committedFile), "package x\n\nvar a = 2\n")
	write(t, filepath.Join(repo.dir, "sub/b.go"), "package sub\n")

	got, err := repo.ChangedFiles(t.Context(), "")

	require.NoError(t, err)
	require.Equal(t, []string{committedFile, "sub/b.go"}, got)
}

func TestRepo_ChangedFiles_ShouldCompareAgainstTheMergeBase(t *testing.T) {
	repo := newRepo(t)
	runGit(t, repo.dir, "switch", "-q", "-c", "topic")
	write(t, filepath.Join(repo.dir, "c.go"), "package x\n")
	runGit(t, repo.dir, "add", "-A")
	runGit(t, repo.dir, "commit", "-q", "-m", "topic")

	atHead, err := repo.ChangedFiles(t.Context(), "")
	require.NoError(t, err)
	require.Empty(t, atHead)

	sinceMain, err := repo.ChangedFiles(t.Context(), "main")
	require.NoError(t, err)
	require.Equal(t, []string{"c.go"}, sinceMain)
}

func TestRepo_ChangedFiles_ShouldUseRelativePaths(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, "svc/go.mod"), "module x\n")
	runGit(t, repo.dir, "add", "-A")
	runGit(t, repo.dir, "commit", "-q", "-m", "svc")
	write(t, filepath.Join(repo.dir, "svc/a.go"), "package x\n")
	runGit(t, repo.dir, "add", "-A")

	got, err := Open(filepath.Join(repo.dir, "svc"), "git").ChangedFiles(t.Context(), "")

	require.NoError(t, err)
	require.Equal(t, []string{committedFile}, got)
}

func TestRepo_CheckBase_ShouldExplainWhyABaseIsRejected(t *testing.T) {
	repo := newRepo(t)
	runGit(t, repo.dir, "switch", "-q", "--orphan", "unrelated")
	runGit(t, repo.dir, "commit", "-q", "--allow-empty", "-m", "unrelated")
	tests := []struct {
		name    string
		repo    Repo
		base    string
		wantErr string
	}{
		{
			name:    "should say the ref is not a commit when it does not exist",
			repo:    repo,
			base:    "origin/does-not-exist",
			wantErr: "origin/does-not-exist is not a commit",
		},
		{
			name:    "should say there is no shared history when the branches are unrelated",
			repo:    repo,
			base:    "main",
			wantErr: "main shares no history with HEAD",
		},
		{
			name:    "should keep the git failure when the directory is not a repository",
			repo:    Open(t.TempDir(), "git"),
			base:    "main",
			wantErr: "checking main: ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorContains(t, tt.repo.CheckBase(t.Context(), tt.base), tt.wantErr)
		})
	}
}

func TestRepo_ChangedFiles_ShouldIgnoreRenameDetectionSettings(t *testing.T) {
	repo := newRepo(t)
	runGit(t, repo.dir, "config", "diff.renames", "copies")
	write(t, filepath.Join(repo.dir, "b.go"), "package x\n\nvar a = 1\n")
	write(t, filepath.Join(repo.dir, committedFile), "package x\n\nvar a = 1\n\nvar extra = 2\n")
	runGit(t, repo.dir, "add", "-A")

	got, err := repo.ChangedFiles(t.Context(), "")

	require.NoError(t, err)
	require.Equal(t, []string{committedFile, "b.go"}, got)
}

func TestRepo_AddedLines_ShouldReportOnlyLinesAddedSinceTheBase(t *testing.T) {
	tests := []struct {
		name   string
		config []string
	}{
		{
			name:   "should report only the added lines when git has no diff settings",
			config: nil,
		},
		{
			name:   "should report only the added lines when git colors its diff",
			config: []string{"color.diff", "always"},
		},
		{
			name:   "should report only the added lines when an external diff tool is configured",
			config: []string{"diff.external", "true"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newRepo(t)
			if tt.config != nil {
				runGit(t, repo.dir, slices.Concat([]string{"config"}, tt.config)...)
			}
			write(t, filepath.Join(repo.dir, committedFile), "package x\n\nvar a = 1\n\nvar b = 2\n")

			got, err := repo.AddedLines(t.Context(), "HEAD", committedFile)

			require.NoError(t, err)
			require.False(t, got.Has(3))
			require.True(t, got.Has(5))
		})
	}
}

func TestRepo_AddedLines_ShouldTreatAnUntrackedFileAsAllAdded(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, "new.go"), "package x\n")

	got, err := repo.AddedLines(t.Context(), "HEAD", "new.go")

	require.NoError(t, err)
	require.True(t, got.Has(1))
}

func TestRepo_AddedLines_ShouldFollowAFileTheChangeRenames(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, "long.go"), "package x\n\nvar a = 1\n\nvar b = 2\n\nvar c = 3\n")
	runGit(t, repo.dir, "add", "-A")
	runGit(t, repo.dir, "commit", "-q", "-m", "long")
	require.NoError(t, os.Remove(filepath.Join(repo.dir, "long.go")))
	write(t, filepath.Join(repo.dir, "renamed.go"), "package x\n\nvar a = 1\n\nvar b = 2\n\nvar c = 4\n")
	runGit(t, repo.dir, "add", "-A")

	got, err := repo.AddedLines(t.Context(), "HEAD", "renamed.go")

	require.NoError(t, err)
	require.Equal(t, "long.go", got.Before)
	require.False(t, got.Has(3))
	require.True(t, got.Has(7))
}

func TestLines_Touches_ShouldSeeALineThatIsGone(t *testing.T) {
	lines := parseHunks(committedFile, "@@ -5,2 +4,0 @@\n-x\n-y\n")
	tests := []struct {
		name string
		from int
		to   int
		want bool
	}{
		{
			name: "should be touched when the line stood inside",
			from: 3,
			to:   6,
			want: true,
		},
		{
			name: "should not be touched when the line stood right after",
			from: 3,
			to:   4,
			want: false,
		},
		{
			name: "should not be touched when the line stood right before",
			from: 5,
			to:   8,
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, lines.Touches(tt.from, tt.to))
		})
	}
}

func TestRepo_NamesAt_ShouldListTheDirectoryAtTheCommit(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, "sub/b.go"), "package sub\n")
	runGit(t, repo.dir, "add", "-A")
	runGit(t, repo.dir, "commit", "-q", "-m", "sub")
	require.NoError(t, os.Remove(filepath.Join(repo.dir, "sub/b.go")))

	inSub, err := repo.NamesAt(t.Context(), head, "sub")
	require.NoError(t, err)
	atRoot, err := repo.NamesAt(t.Context(), head, ".")
	require.NoError(t, err)

	require.Equal(t, []string{"b.go"}, inSub)
	require.Equal(t, []string{committedFile, "notes.txt", "sub"}, atRoot)
}

func TestRepo_LastCommitDate_ShouldReportTheLastCommitDateOfAFile(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, "new.yml"), "x: 1\n")
	tests := []struct {
		name     string
		path     string
		wantDate string
	}{
		{
			name:     "should report the date when the file was committed",
			path:     committedFile,
			wantDate: `^\d{4}-\d{2}-\d{2}$`,
		},
		{
			name:     "should report an empty date when the file was never committed",
			path:     "new.yml",
			wantDate: `^$`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := repo.LastCommitDate(t.Context(), tt.path)

			require.NoError(t, err)
			require.Regexp(t, tt.wantDate, date)
		})
	}
}

func TestRepo_ChangedFiles_ShouldListARemovedFile(t *testing.T) {
	repo := newRepo(t)
	require.NoError(t, os.Remove(filepath.Join(repo.dir, committedFile)))

	got, err := repo.ChangedFiles(t.Context(), "")

	require.NoError(t, err)
	require.Equal(t, []string{committedFile}, got)
}

func TestRepo_FileAt_ShouldReadTheCommittedText(t *testing.T) {
	repo := newRepo(t)
	write(t, filepath.Join(repo.dir, committedFile), "package x\n")

	text, found, err := repo.FileAt(t.Context(), head, committedFile)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, "package x\n\nvar a = 1\n", text)

	_, found, err = repo.FileAt(t.Context(), head, "missing.go")
	require.NoError(t, err)
	require.False(t, found)
}
