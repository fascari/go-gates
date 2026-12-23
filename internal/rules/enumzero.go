package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeEnumZero = "S40"
)

var (
	zeroName = regexp.MustCompile(`(?i)(^_$|unknown|none|unspecified|undefined|invalid|unset|empty|zero|default)`)
)

func enumZero() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "enumzero",
		Doc:  "reports a numeric enum whose first member is zero and does not stand for unknown",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				group, ok := n.(*ast.GenDecl)
				if !ok || group.Tok != token.CONST || len(group.Specs) < 2 {
					return
				}
				first, ok := group.Specs[0].(*ast.ValueSpec)
				if ok && startsAtZero(pass, first) {
					pass.Report(diagnostic(first, codeEnumZero,
						fmt.Sprintf("%s is zero, so a value nobody set reads as it; start at iota + 1, or keep zero for unknown",
							first.Names[0].Name)))
				}
			})
			return nil, nil
		},
	}
}

func startsAtZero(pass *analysis.Pass, first *ast.ValueSpec) bool {
	if len(first.Values) != 1 || zeroName.MatchString(first.Names[0].Name) {
		return false
	}
	value, ok := first.Values[0].(*ast.Ident)
	if !ok || value.Name != "iota" {
		return false
	}
	_, isNamed := types.Unalias(pass.TypesInfo.Defs[first.Names[0]].Type()).(*types.Named)
	return isNamed
}
