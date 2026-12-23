package rules

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const (
	codeTooManyArguments = "S19"

	maxArguments = 3

	tooManyArgumentsFormat = "%d parameters besides the context, at most %d; group them in a struct with named fields"
)

func tooManyArguments() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "toomanyarguments",
		Doc:  "reports a function with more than three parameters, not counting context.Context",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				fn, ok := n.(*ast.FuncDecl)
				if !ok {
					return
				}
				if count := countArguments(pass, fn); count > maxArguments && !isRequiredMethod(pass, fn) {
					found := diagnostic(fn, codeTooManyArguments, fmt.Sprintf(tooManyArgumentsFormat, count, maxArguments))
					pass.Report(causedBy(found, span(fn.Pos(), fn.Type.Params.End())))
				}
			})
			return nil, nil
		},
	}
}

func countArguments(pass *analysis.Pass, fn *ast.FuncDecl) int {
	signature, ok := pass.TypesInfo.Defs[fn.Name].Type().(*types.Signature)
	if !ok {
		return 0
	}
	count := 0
	params := signature.Params()
	for i := range params.Len() {
		if types.TypeString(params.At(i).Type(), nil) != "context.Context" {
			count++
		}
	}
	return count
}
