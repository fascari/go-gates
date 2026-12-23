package gates

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	nestedEnv = "GO_GATES_NESTED"
	nestedOn  = "1"

	notePrefix     = "config: "
	noteNoFile     = notePrefix + "none (run the setup-go-skills skill)"
	noteNoConfig   = notePrefix + "none (--no-config)"
	noteCheckFlags = notePrefix + "not read, the check flags on the command line are used"
	noteNested     = notePrefix + "not read, running inside a go-gates run"
)

var (
	placeholder = regexp.MustCompile(`<[A-Za-z][A-Za-z0-9_-]*>`)
)

func hasPlaceholder(command string) bool {
	return placeholder.MatchString(command)
}

func (c *checker) loadRepoConfig(ctx context.Context) error {
	note, skipped := c.unreadConfigNote()
	if skipped && note != noteCheckFlags {
		c.configNote = note
		return nil
	}
	c.configNote = cmp.Or(note, noteNoFile)
	path, err := c.configPath(ctx)
	if err != nil || path == "" {
		return err
	}
	text, err := os.ReadFile(path) //nolint:gosec // G304: reads the config the user named or the one named after the origin
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	config, found := parseGoSection(string(text))
	if skipped {
		return c.useWhatNoFlagSets(path, config)
	}
	if !found {
		c.configNote = fmt.Sprintf("%snone (%s has no ## Go section, run the setup-go-skills skill)", notePrefix, path)
		return nil
	}
	c.adopted = true
	c.configText = string(text)
	c.opts.use(config)
	c.configNote = notePrefix + path
	if err := rejectPlaceholders(path, config.repoLints); err != nil {
		return err
	}
	return c.rejectProblems(path, config)
}

// No flag replaces these labels, so a check flag must not change the rules that need them.
func (c *checker) useWhatNoFlagSets(path string, config repoConfig) error {
	c.opts.domains, c.opts.noDomains, c.opts.docComments = config.domains, config.noDomains, config.docComments
	var labels []string
	if len(config.domains) > 0 {
		labels = append(labels, labelDomains)
	}
	if config.docComments != "" {
		labels = append(labels, labelDocs)
	}
	if len(labels) == 0 {
		return nil
	}
	c.configNote += fmt.Sprintf("; only %s read from %s", strings.Join(labels, " and "), path)
	return c.rejectProblems(path, repoConfig{
		domains:     config.domains,
		docComments: config.docComments,
	})
}

func (c *checker) rejectProblems(path string, config repoConfig) error {
	problems := config.problems
	for _, domain := range config.domains {
		info, err := os.Stat(filepath.Join(c.root, domain))
		if err != nil || !info.IsDir() {
			problems = append(problems, fmt.Sprintf("domain %s is not a directory of %s", domain, c.root))
		}
	}
	for _, code := range config.waive.unknownCodes() {
		problems = append(problems, fmt.Sprintf("waiver %q names no style rule of go-gates", code))
	}
	if !slices.Contains([]string{"", noneValue, docsRequired}, config.docComments) {
		problems = append(problems, fmt.Sprintf("%s takes %q or %q, not %q",
			labelDocs, docsRequired, noneValue, config.docComments))
	}
	if len(problems) == 0 {
		return nil
	}
	return fmt.Errorf("%s cannot be used as written: %s", path, strings.Join(problems, "; "))
}

func (c *checker) unreadConfigNote() (string, bool) {
	switch {
	case c.opts.noConfig:
		return noteNoConfig, true
	case c.opts.explicitChecks:
		return noteCheckFlags, true
	case c.opts.config == "" && os.Getenv(nestedEnv) == nestedOn:
		return noteNested, true
	}
	return "", false
}

func (c *checker) configPath(ctx context.Context) (string, error) {
	if c.opts.config != "" {
		return namedConfigPath(c.opts.config)
	}
	name, hasOrigin := c.repo.OriginName(ctx)
	dir := skillsConfigDir()
	if !hasOrigin || dir == "" {
		return "", nil
	}
	return filepath.Join(dir, "repos", name+".md"), nil
}

func namedConfigPath(name string) (string, error) {
	path, err := filepath.Abs(name)
	if err != nil {
		return "", fmt.Errorf("cannot use --config %s: %w", name, err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("--config %s is not a file", path)
	}
	return path, nil
}

func skillsConfigDir() string {
	if dir := os.Getenv("AGENT_SKILLS_CONFIG_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "agent-skills")
}

func rejectPlaceholders(path string, commands []string) error {
	found := slices.IndexFunc(commands, hasPlaceholder)
	if found < 0 {
		return nil
	}
	return fmt.Errorf("%s records a check with a placeholder, which cannot run as written: %s; "+
		"rerun the setup-go-skills skill so the config holds runnable commands, or pass --repo-lint", path, commands[found])
}

func (o *options) use(config repoConfig) {
	o.repoLints = config.repoLints
	o.ciOnly = config.ciOnly
	o.ciSources = config.ciSources
	o.configDate = config.configDate
	o.waive = config.waive
	o.domains = config.domains
	o.noDomains = config.noDomains
	o.docComments = config.docComments
}
