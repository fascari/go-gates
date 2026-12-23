package rules

import (
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeAccessorPrefix = "S22"
)

var (
	accessorName = regexp.MustCompile(`^([Gg]et|[Ss]et)[A-Z]`)
	setUpName    = regexp.MustCompile(`^[Ss]etUp`)
)

func accessorPrefix() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "accessorprefix",
		Doc:  "reports a function or method named with a Get or Set prefix",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				fn, ok := n.(*ast.FuncDecl)
				if ok && isAccessor(fn.Name.Name) && !isRequiredMethod(pass, fn) {
					found := diagnostic(fn, codeAccessorPrefix,
						"Get or Set prefix; name the value, or say what the call does, such as Fetch, Compute or Rename")
					pass.Report(causedBy(found, fn.Name))
				}
			})
			return nil, nil
		},
	}
}

func isAccessor(name string) bool {
	return accessorName.MatchString(name) && !setUpName.MatchString(name)
}
