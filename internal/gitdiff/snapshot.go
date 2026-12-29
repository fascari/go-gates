package gitdiff

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"
)

type (
	Snapshot struct {
		Top   string            `json:"top"`
		Head  string            `json:"head"`
		Files map[string]string `json:"files"`
		Taken time.Time         `json:"taken"`
	}

	Comparison struct {
		Base  string
		Names []string
	}
)

func (r Repo) Top(ctx context.Context) (string, error) {
	top, err := r.git(ctx, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("finding the top of the work tree: %w", err)
	}
	return strings.TrimSuffix(top, "\n"), nil
}

func (r Repo) Snapshot(ctx context.Context, taken time.Time) (Snapshot, error) {
	top, err := r.Top(ctx)
	if err != nil {
		return Snapshot{}, err
	}
	whole := Open(top, r.program)
	commit, err := whole.git(ctx, "rev-parse", "--verify", head)
	if err != nil {
		return Snapshot{}, fmt.Errorf("reading HEAD: %w", err)
	}
	names, err := whole.ChangedFiles(ctx, "")
	if err != nil {
		return Snapshot{}, err
	}
	files := map[string]string{}
	for _, name := range names {
		if files[name], err = stateOf(top, name); err != nil {
			return Snapshot{}, err
		}
	}
	return Snapshot{
		Top:   top,
		Head:  strings.TrimSpace(commit),
		Files: files,
		Taken: taken,
	}, nil
}

// ChangedSince also names a file that went back to what the base has, so what needed its old content is checked.
func (r Repo) ChangedSince(ctx context.Context, start Snapshot, now Comparison) ([]string, error) {
	prefix, err := r.git(ctx, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, fmt.Errorf("finding the directory in the work tree: %w", err)
	}
	prefix = strings.TrimSuffix(prefix, "\n")
	before, err := r.changedAt(ctx, start, now.Base, prefix)
	if err != nil {
		return nil, err
	}
	sinceHead, err := r.changed(ctx, start.Head)
	if err != nil {
		return nil, err
	}
	arrived, hasArrived, err := r.committedBefore(ctx, start)
	if err != nil {
		return nil, err
	}
	names := slices.Concat(now.Names, before)
	slices.Sort(names)
	var found []string
	for _, name := range slices.Compact(names) {
		isChanged := slices.Contains(sinceHead, name)
		if state, wasDirty := start.Files[prefix+name]; wasDirty {
			current, err := stateOf(start.Top, prefix+name)
			if err != nil {
				return nil, err
			}
			isChanged = current != state
		}
		if isChanged && (!hasArrived || slices.Contains(arrived, name)) {
			found = append(found, name)
		}
	}
	return found, nil
}

func (r Repo) changedAt(ctx context.Context, start Snapshot, base, prefix string) ([]string, error) {
	var names []string
	for name := range start.Files {
		if inside, isInside := strings.CutPrefix(name, prefix); isInside {
			names = append(names, inside)
		}
	}
	if base == "" {
		return names, nil
	}
	committed, err := r.diffNames(ctx, "--merge-base", base, start.Head)
	return slices.Concat(names, committed), err
}

// committedBefore lists what differs from the newest commit older than the snapshot, when a switch or a pull
// brought that commit, because what others committed earlier is not the work of the session.
func (r Repo) committedBefore(ctx context.Context, start Snapshot) ([]string, bool, error) {
	// Git dates have no fraction, so a commit of the same second counts as made after the snapshot.
	limit := strconv.FormatInt(start.Taken.Unix()-1, 10)
	out, err := r.git(ctx, "rev-list", "-1", "--first-parent", "--min-age="+limit, head)
	commit := strings.TrimSpace(out)
	if err != nil || commit == "" {
		return nil, false, err
	}
	_, err = r.git(ctx, "merge-base", "--is-ancestor", commit, start.Head)
	if err == nil {
		return nil, false, nil
	}
	if !exitedWith(err, 1) {
		return nil, false, err
	}
	names, err := r.changed(ctx, commit)
	return names, true, err
}

func stateOf(dir, name string) (string, error) {
	hash := sha256.New()
	err := addFile(hash, dir, name)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}
