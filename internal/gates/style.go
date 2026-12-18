package gates

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

func (c *checker) styleGate(ctx context.Context) {
	scope := c.styleScope()
	var found []finding
	var err error
	if len(scope) > 0 {
		found, err = c.findings(ctx, scope)
	}
	if err != nil {
		c.rep.fail("style rules", strings.Join(append(lines(found), err.Error()), "\n"))
		return
	}
	hard := countHard(found)
	title := fmt.Sprintf("style rules (%d hard, %d warn, %d file(s) checked)", hard, len(found)-hard, len(scope))
	details := strings.Join(lines(found), "\n")
	if hard > 0 {
		c.rep.failInFull(title, details)
		return
	}
	c.rep.passWithFindings(title, details)
}

func (c *checker) styleScope() map[string]bool {
	scope := map[string]bool{}
	for _, name := range c.files {
		if !isGenerated(c.root, name) {
			scope[name] = true
		}
	}
	return scope
}

func (c *checker) findings(ctx context.Context, scope map[string]bool) ([]finding, error) {
	analyzed, err := c.analyzerFindings(ctx, scope)
	if err != nil {
		return nil, err
	}
	unread, err := c.unreadFindings(ctx, scope)
	if err != nil {
		return analyzed, err
	}
	return slices.Concat(analyzed, unread), nil
}

func countHard(found []finding) int {
	hard := 0
	for _, f := range found {
		if f.hard {
			hard++
		}
	}
	return hard
}

func lines(found []finding) []string {
	text := make([]string, 0, len(found))
	for _, f := range found {
		text = append(text, f.String())
	}
	return text
}
