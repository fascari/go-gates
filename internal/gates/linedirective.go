package gates

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"slices"
)

const (
	codeLineDirective = "S42"
)

var (
	lineDirective = regexp.MustCompile(`^(//|/\*)line .*:\d+`)
)

// lineDirectives reads the files itself, because a directive moves every finding of the analyzers to the file it names.
func (c *checker) lineDirectives(scope map[string]bool) []finding {
	var found []finding
	for name := range scope {
		// Positions here ignore the directives, which is what makes them visible.
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(c.root, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			continue
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				if lineDirective.MatchString(comment.Text) {
					found = append(found, c.classify(vetDiagnostic{
						Category: codeLineDirective,
						Message:  "line directive in a file written by hand hides it from every check; remove it",
					}, name, fset.PositionFor(comment.Pos(), false).Line))
				}
			}
		}
	}
	slices.SortFunc(found, compareFindings)
	return found
}
