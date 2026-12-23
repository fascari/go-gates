package gitdiff

import (
	"context"
	"strings"
)

func (r Repo) OriginName(ctx context.Context) (string, bool) {
	url, err := r.git(ctx, "remote", "get-url", "origin")
	if err != nil {
		return "", false
	}
	return ownerRepo(strings.TrimSpace(url))
}

// DefaultBranch prefers the branch of the remote, so commits not pushed yet still differ from it.
// It returns false when no candidate exists or shares history with HEAD.
func (r Repo) DefaultBranch(ctx context.Context) (string, bool) {
	for _, branch := range []string{"origin/HEAD", "origin/main", "origin/master", "main", "master"} {
		if r.CheckBase(ctx, branch) == nil {
			return branch, true
		}
	}
	return "", false
}

func ownerRepo(url string) (string, bool) {
	path := strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git")
	segments := strings.Split(strings.ReplaceAll(path, ":", "/"), "/")
	if len(segments) < 2 {
		return "", false
	}
	owner, repo := segments[len(segments)-2], segments[len(segments)-1]
	if owner == "" || repo == "" {
		return "", false
	}
	return owner + "-" + repo, true
}
