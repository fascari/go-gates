package testloss

import (
	"cmp"
	"fmt"
	"slices"
)

const (
	// Below this share of common tokens a new test is taken for another test, not for the old one renamed.
	renameSimilarity = 0.6
)

type (
	// File is a test file on both sides of a change. The text is empty on the side that does not have it.
	File struct {
		Name   string
		Before string
		After  string
	}

	Loss struct {
		File    string
		Line    int
		Message string
	}
)

// Compare needs every test file the change touches in one call, since a test may move from one to another.
func Compare(files []File) []Loss {
	var before, after []function
	var broken []string
	for _, file := range files {
		now, err := functionsOf(file.Name, file.After)
		if err != nil {
			broken = append(broken, file.Name)
			continue
		}
		after = append(after, now...)
	}
	for _, file := range files {
		// A file that does not parse fails the vet gate, and what it still holds is unknown.
		old, err := functionsOf(file.Name, file.Before)
		if err == nil && !slices.Contains(broken, file.Name) {
			before = append(before, old...)
		}
	}
	pairs := match(before, after)
	found := slices.Concat(removals(files, before, pairs), newSkips(before, after, pairs))
	slices.SortFunc(found, func(a, b Loss) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Message, b.Message))
	})
	return found
}

// match maps the index of each old function to the index of what it became.
func match(before, after []function) map[int]int {
	pairs := map[int]int{}
	taken := map[int]bool{}
	pair := func(isSame func(old, now function) bool) {
		for i, old := range before {
			if _, done := pairs[i]; done {
				continue
			}
			for j, now := range after {
				if !taken[j] && old.isTest == now.isTest && isSame(old, now) {
					pairs[i] = j
					taken[j] = true
					break
				}
			}
		}
	}
	pair(func(old, now function) bool {
		return old.file == now.file && old.name == now.name
	})
	pair(func(old, now function) bool {
		return old.name == now.name
	})
	pair(func(old, now function) bool {
		return similarity(old.tokens, now.tokens) == 1
	})
	pair(func(old, now function) bool {
		return similarity(old.tokens, now.tokens) >= renameSimilarity
	})
	return pairs
}

func removals(files []File, before []function, pairs map[int]int) []Loss {
	lost := map[string][]string{}
	kept := map[string]bool{}
	for i, old := range before {
		_, isKept := pairs[i]
		switch {
		case !old.isTest:
		case isKept:
			kept[old.file] = true
		default:
			lost[old.file] = append(lost[old.file], old.name)
		}
	}
	var found []Loss
	for _, file := range files {
		names := lost[file.Name]
		if file.After == "" && !kept[file.Name] && len(names) > 0 {
			found = append(found, Loss{
				File:    file.Name,
				Line:    1,
				Message: fmt.Sprintf("test file removed with %d test(s)", len(names)),
			})
			continue
		}
		for _, name := range names {
			found = append(found, Loss{
				File:    file.Name,
				Line:    1,
				Message: "test removed: " + name,
			})
		}
	}
	return found
}

func newSkips(before, after []function, pairs map[int]int) []Loss {
	origin := map[int]function{}
	for i, j := range pairs {
		origin[j] = before[i]
	}
	var found []Loss
	for j, now := range after {
		old, existed := origin[j]
		// Only the count is comparable, so the last ones are taken for the new ones.
		added := now.skips[min(len(old.skips), len(now.skips)):]
		for _, s := range added {
			// A new test that skips when a tool is missing takes nothing away.
			if s.isGuarded && !existed {
				continue
			}
			found = append(found, Loss{
				File:    now.file,
				Line:    s.line,
				Message: "new skip in " + now.name,
			})
		}
	}
	return found
}
