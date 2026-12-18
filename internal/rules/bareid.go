package rules

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeBareIntegerKey = "S10"
)

var (
	positiveInteger = regexp.MustCompile(`^[1-9][0-9]*$`)
)

func BareIntegerKey() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "bareintegerkey",
		Doc:  "reports an ID field set to an integer literal in a test",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				field, ok := n.(*ast.KeyValueExpr)
				if ok && isIDKey(field.Key) && isPositiveLiteral(field.Value) {
					pass.Report(diagnostic(field, codeBareIntegerKey, "bare integer key; use a named constant or factory output"))
				}
			})
			return nil, nil
		},
	}
}

func isIDKey(key ast.Expr) bool {
	name, ok := key.(*ast.Ident)
	return ok && (strings.HasSuffix(name.Name, "ID") || strings.HasSuffix(name.Name, "Id"))
}

func isPositiveLiteral(value ast.Expr) bool {
	literal, ok := value.(*ast.BasicLit)
	return ok && literal.Kind == token.INT && positiveInteger.MatchString(literal.Value)
}
