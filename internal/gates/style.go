package gates

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func (c *checker) styleGate(ctx context.Context) {
	scope := c.styleScope()
	found, err := c.lostTests(ctx)
	if err == nil && len(c.stylePackages()) > 0 {
		var analyzed []finding
		analyzed, err = c.findings(ctx, scope)
		found = slices.Concat(found, analyzed)
	}
	if err != nil {
		c.rep.cannotCheck("style rules", strings.Join(append(lines(found), err.Error()), "\n"))
		return
	}
	c.warnUnknownDomains()
	hard := len(hardOnly(found))
	title := fmt.Sprintf("style rules (%d hard, %d warn, %d file(s) checked)", hard, len(found)-hard, len(scope))
	details := strings.Join(lines(found), "\n")
	if hard > 0 {
		c.rep.failOnFindings(title, details, strings.Join(lines(hardOnly(found)), "\n"))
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
	directives, err := c.render(ctx, c.lineDirectives(scope), scope)
	if err != nil {
		return nil, err
	}
	analyzed, err := c.analyzerFindings(ctx, scope)
	if err != nil {
		return directives, err
	}
	unread, err := c.unreadFindings(ctx, scope)
	return slices.Concat(directives, analyzed, unread), err
}

// stylePackages adds the packages where only a widowed test is left to judge.
func (c *checker) stylePackages() []string {
	if c.opts.all {
		return c.pkgs
	}
	return packagesOf(slices.Concat(c.files, c.change.widowed))
}

func (c *checker) warnUnknownDomains() {
	if c.opts.noDomains || len(c.opts.domains) > 0 || hasDomainLayout(c.root) {
		return
	}
	c.rep.warn("style rules S20 and S31 are off: no domain is known, record Domains: in the repo config, or Domains: none")
}

func hasDomainLayout(root string) bool {
	info, err := os.Stat(filepath.Join(root, "internal", "app"))
	return err == nil && info.IsDir()
}

func hardOnly(found []finding) []finding {
	var hard []finding
	for _, f := range found {
		if f.hard {
			hard = append(hard, f)
		}
	}
	return hard
}

// lines explains a repeated finding only the first time.
func lines(found []finding) []string {
	text := make([]string, 0, len(found))
	explained := map[string]bool{}
	for _, f := range found {
		key := f.category + f.message
		if explained[key] {
			text = append(text, f.position()+f.note())
			continue
		}
		explained[key] = true
		text = append(text, f.String())
	}
	return text
}
