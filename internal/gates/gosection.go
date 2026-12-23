package gates

import (
	"regexp"
	"strings"
)

const (
	headingPrefix = "## "
	labelChecks   = "CI checks:"
	labelWaivers  = "Waivers:"
	labelSources  = "CI sources:"
	labelUpdated  = "Updated:"
	labelDomains  = "Domains:"
	labelDocs     = "Doc comments:"
	bulletPrefix  = "- "
	ciOnlyPrefix  = "CI only: "
	ciMarker      = " (CI: "
	noneValue     = "none"
	docsRequired  = "required by the linter"
	emptyValue    = "(empty)"
)

var (
	goHeading = regexp.MustCompile(`^## Go\s*$`)
)

type (
	repoConfig struct {
		repoLints   stringList
		ciOnly      stringList
		ciSources   stringList
		configDate  string
		waive       waivers
		domains     []string
		noDomains   bool
		docComments string
		problems    []string
	}
)

func parseGoSection(text string) (repoConfig, bool) {
	var reader sectionReader
	found := false
	inGo := false
	for line := range strings.SplitSeq(text, "\n") {
		if strings.HasPrefix(line, headingPrefix) {
			inGo = goHeading.MatchString(line)
			found = found || inGo
			continue
		}
		if inGo {
			reader.read(line)
		}
	}
	return reader.config, found
}
