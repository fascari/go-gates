package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const (
	codeRepeatedLiteral = "S43"

	repeatedLiteralFormat = "%s repeated side by side says nothing at the call; name each value with a constant or a field"
)

func repeatedLiteral() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "repeatedliteral",
		Doc:  "reports identical bare literals side by side in one call",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				call, ok := n.(*ast.CallExpr)
				if !ok || repeatsByDesign(pass, call) {
					return
				}
				if literal := repeatedArgument(pass, call); literal != "" {
					pass.Report(diagnostic(call, codeRepeatedLiteral,
						fmt.Sprintf(repeatedLiteralFormat, literal)))
				}
			})
			return nil, nil
		},
	}
}

// A flag with no default and no help text takes two empty strings, and a date at midnight takes several zeros.
func repeatsByDesign(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := calledFunc(pass, call)
	return fn != nil && fn.Pkg() != nil && (fn.Pkg().Path() == "flag" || fn.FullName() == "time.Date")
}

func repeatedArgument(pass *analysis.Pass, call *ast.CallExpr) string {
	// A builtin such as make has a type of its own at each call, and its arguments have a known order.
	if fun := pass.TypesInfo.Types[call.Fun]; fun.IsBuiltin() || fun.IsType() {
		return ""
	}
	signature, ok := pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)
	if !ok {
		return ""
	}
	fixed := len(call.Args)
	if signature.Variadic() {
		fixed = min(fixed, signature.Params().Len()-1)
	}
	previous := ""
	for _, arg := range call.Args[:fixed] {
		literal := bareLiteral(pass, arg)
		if literal != "" && literal == previous {
			return literal
		}
		previous = literal
	}
	return ""
}

// bareLiteral returns the text of an argument that says nothing about its meaning, or nothing for any other argument.
func bareLiteral(pass *analysis.Pass, arg ast.Expr) string {
	switch expr := ast.Unparen(arg).(type) {
	case *ast.BasicLit:
		if isZeroLiteral(expr) {
			return pass.TypesInfo.Types[expr].Value.ExactString()
		}
	case *ast.Ident:
		object := pass.TypesInfo.Uses[expr]
		for _, name := range []string{"nil", "true", "false"} {
			if object != nil && object == types.Universe.Lookup(name) {
				return name
			}
		}
	default:
	}
	return ""
}

func isZeroLiteral(literal *ast.BasicLit) bool {
	switch literal.Kind {
	case token.STRING:
		return literal.Value == `""` || literal.Value == "``"
	case token.INT:
		return literal.Value == "0"
	default:
		return false
	}
}
