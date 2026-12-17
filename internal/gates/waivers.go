package gates

import (
	"regexp"
	"slices"
	"strings"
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

func (w *waivers) String() string {
	return strings.Join(*w, ",")
}

func (w *waivers) Set(value string) error {
	items := strings.SplitSeq(value, ",")
	for item := range items {
		if item = strings.TrimSpace(item); item != "" {
			*w = append(*w, item)
		}
	}
	return nil
}

func (w *waivers) has(name string) bool {
	return slices.Contains(*w, name)
}

func (w *waivers) linters() []string {
	var linters []string
	for _, name := range *w {
		if name != waiveWholeGolangci && !styleCode.MatchString(name) {
			linters = append(linters, name)
		}
	}
	return linters
}
