package gates

import (
	"cmp"
	"context"
	"path"

	"github.com/fascari/go-gates/internal/gitdiff"
	"github.com/fascari/go-gates/internal/rules"
)

type (
	history struct {
		repo gitdiff.Repo
		base string
		seen map[string]gitdiff.Lines
		past map[string]rules.FileVersion
	}

	cause struct {
		file      string
		from      int
		to        int
		isRemoval bool
	}
)

func (c *checker) newHistory() history {
	return history{
		repo: c.repo,
		base: cmp.Or(c.opts.base, "HEAD"),
		seen: map[string]gitdiff.Lines{},
		past: map[string]rules.FileVersion{},
	}
}

func (h history) makes(ctx context.Context, found finding, causes []cause) (bool, error) {
	lines, err := h.linesOf(ctx, found.file)
	if err != nil {
		return false, err
	}
	isRenamed := lines.Before != found.file
	if lines.Before == "" || (isRenamed && rules.IsFileRule(found.category)) {
		return true, nil
	}
	if rules.HasLineCause(found.category) {
		if isTouched, err := h.touchesAny(ctx, causes); err != nil || isTouched {
			return isTouched, err
		}
	}
	before, err := h.versionBefore(ctx, lines.Before)
	if err != nil {
		return false, err
	}
	violation := rules.Violation{
		Code:   found.category,
		Detail: found.detail,
	}
	return !violation.HeldIn(before), nil
}

func (h history) touchesAny(ctx context.Context, causes []cause) (bool, error) {
	for _, at := range causes {
		lines, err := h.linesOf(ctx, at.file)
		if err != nil {
			return false, err
		}
		if lines.LosesBetween(at.from, at.to) || (!at.isRemoval && lines.Touches(at.from, at.to)) {
			return true, nil
		}
	}
	return false, nil
}

func (h history) linesOf(ctx context.Context, file string) (gitdiff.Lines, error) {
	if lines, known := h.seen[file]; known {
		return lines, nil
	}
	lines, err := h.repo.AddedLines(ctx, h.base, file)
	if err != nil {
		return gitdiff.Lines{}, err
	}
	h.seen[file] = lines
	return lines, nil
}

func (h history) versionBefore(ctx context.Context, file string) (rules.FileVersion, error) {
	if version, known := h.past[file]; known {
		return version, nil
	}
	commit, err := h.repo.MergeBase(ctx, h.base)
	if err != nil {
		return rules.FileVersion{}, err
	}
	text, _, err := h.repo.FileAt(ctx, commit, file)
	if err != nil {
		return rules.FileVersion{}, err
	}
	siblings, err := h.repo.NamesAt(ctx, commit, path.Dir(file))
	if err != nil {
		return rules.FileVersion{}, err
	}
	h.past[file] = rules.FileVersion{
		Name:     file,
		Text:     text,
		Siblings: siblings,
	}
	return h.past[file], nil
}
