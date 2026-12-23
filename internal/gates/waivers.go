package gates

import (
	"regexp"
	"slices"
	"strings"

	"github.com/fascari/go-gates/internal/rules"
)

const (
	waiveWholeGolangci = "golangci-lint"
)

var (
	styleCode = regexp.MustCompile(`^S\d`)
)

type (
	waivers []string
)

func (w *waivers) Set(value string) error {
	items := strings.SplitSeq(value, ",")
	for item := range items {
		if item = strings.TrimSpace(item); item != "" {
			*w = append(*w, item)
		}
	}
	return nil
}

func (w waivers) has(name string) bool {
	return slices.Contains(w, name)
}

func (w waivers) unknownCodes() []string {
	known := append(rules.Codes(), codeLostTest, codeLineDirective)
	return slices.DeleteFunc(slices.Clone(w), func(name string) bool {
		return !styleCode.MatchString(name) || slices.Contains(known, name)
	})
}

func (w waivers) linters() []string {
	var linters []string
	for _, name := range w {
		if name != waiveWholeGolangci && !styleCode.MatchString(name) {
			linters = append(linters, name)
		}
	}
	return linters
}
