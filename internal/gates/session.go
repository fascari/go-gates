package gates

import (
	"context"
	"time"

	"github.com/fascari/go-gates/internal/gitdiff"
)

// Snapshot finds nothing in a repository that did not adopt go-gates, so the hook keeps nothing about it.
func Snapshot(ctx context.Context, dir string) (gitdiff.Snapshot, bool, error) {
	c := &checker{
		opts: options{
			root:      dir,
			rootGiven: true,
		},
	}
	if err := c.openRepo(); err != nil {
		return gitdiff.Snapshot{}, false, err
	}
	// The check reports a broken config, so here it only matters that the project has one.
	_ = c.loadRepoConfig(ctx)
	if !c.adopted {
		return gitdiff.Snapshot{}, false, nil
	}
	taken, err := c.repo.Snapshot(ctx, time.Now())
	return taken, err == nil, err
}

// Without a start that can be compared, narrow keeps the whole change, so an unknown start never hides a failure.
func (c *checker) narrow(ctx context.Context, names []string) []string {
	if c.startOf == nil {
		return names
	}
	top, err := c.repo.Top(ctx)
	if err != nil {
		return names
	}
	start, isKnown := c.startOf(top)
	if !isKnown {
		return names
	}
	mine, err := c.repo.ChangedSince(ctx, start, gitdiff.Comparison{
		Base:  c.opts.base,
		Names: names,
	})
	if err != nil {
		return names
	}
	c.isNarrowed = true
	return mine
}
