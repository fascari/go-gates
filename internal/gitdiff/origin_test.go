package gitdiff

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	widgetsName = "acme-widgets"
)

func TestOwnerRepo_ShouldJoinOwnerAndRepoOfTheRemoteURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want string
	}{
		{
			name: "should join them when the remote is scp-like",
			url:  "git@example.com:acme/widgets.git",
			want: widgetsName,
		},
		{
			name: "should join them when the remote is ssh with a port",
			url:  "ssh://git@example.com:22/acme/widgets.git",
			want: widgetsName,
		},
		{
			name: "should join them when the remote is https with .git",
			url:  "https://example.com/acme/widgets.git",
			want: widgetsName,
		},
		{
			name: "should join them when the remote is https without .git",
			url:  "https://example.com/acme/widgets",
			want: widgetsName,
		},
		{
			name: "should join them when the remote ends with a slash",
			url:  "https://example.com/acme/widgets/",
			want: widgetsName,
		},
		{
			name: "should keep only the last two segments when the https path is nested",
			url:  "https://example.com/group/acme/widgets.git",
			want: widgetsName,
		},
		{
			name: "should keep only the last two segments when the scp-like path is nested",
			url:  "git@example.com:group/sub/acme/widgets.git",
			want: widgetsName,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ownerRepo(tt.url)

			require.True(t, ok)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestOwnerRepo_ShouldRejectAURLWithoutOwnerAndRepo(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{
			name: "should reject an empty url",
			url:  "",
		},
		{
			name: "should reject a single word",
			url:  "widgets",
		},
		{
			name: "should reject a url without an owner",
			url:  "/widgets",
		},
		{
			name: "should reject a remote that is only a host",
			url:  "https://example.com/",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ownerRepo(tt.url)

			require.False(t, ok)
			require.Empty(t, got)
		})
	}
}

func TestRepo_OriginName_ShouldNameTheOriginRemote(t *testing.T) {
	repo := newRepo(t)
	runGit(t, repo.dir, "remote", "add", "origin", "git@example.com:acme/widgets.git")

	name, ok := repo.OriginName(t.Context())

	require.True(t, ok)
	require.Equal(t, widgetsName, name)
}

func TestRepo_OriginName_ShouldReportNothingWithoutAnOrigin(t *testing.T) {
	tests := []struct {
		name string
		repo Repo
	}{
		{
			name: "should report nothing when the repository has no origin",
			repo: newRepo(t),
		},
		{
			name: "should report nothing when the directory is not a repository",
			repo: Open(t.TempDir(), "git"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, ok := tt.repo.OriginName(t.Context())

			require.False(t, ok)
			require.Empty(t, name)
		})
	}
}

func TestRepo_DefaultBranch_ShouldPreferTheRemoteOne(t *testing.T) {
	repo := newRepo(t)
	runGit(t, repo.dir, "branch", "-m", "topic")
	_, found := repo.DefaultBranch(t.Context())
	require.False(t, found)

	runGit(t, repo.dir, "branch", "main")
	local, found := repo.DefaultBranch(t.Context())
	require.True(t, found)
	require.Equal(t, "main", local)

	runGit(t, repo.dir, "update-ref", "refs/remotes/origin/main", head)
	remote, found := repo.DefaultBranch(t.Context())
	require.True(t, found)
	require.Equal(t, "origin/main", remote)
}
