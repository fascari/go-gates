package rules

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeDiscardedResult = "S41"
)

func discardedResult() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "discardedresult",
		Doc:  "reports an entity loaded and discarded only to learn whether it exists",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				assign, ok := n.(*ast.AssignStmt)
				if ok && discardsEntity(pass, assign) {
					pass.Report(diagnostic(assign, codeDiscardedResult,
						"entity loaded and discarded; ask what the caller needs, such as Exists"))
				}
			})
			return nil, nil
		},
	}
}

func discardsEntity(pass *analysis.Pass, assign *ast.AssignStmt) bool {
	if len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
		return false
	}
	blank, ok := assign.Lhs[0].(*ast.Ident)
	call, isCall := assign.Rhs[0].(*ast.CallExpr)
	if !ok || !isCall || blank.Name != "_" {
		return false
	}
	fn := calledFunc(pass, call)
	if fn == nil || !queryName.MatchString(fn.Name()) || !isOwnCode(pass, fn) {
		return false
	}
	results := fn.Signature().Results()
	return results.Len() == 2 && isStructType(results.At(0).Type()) && isError(results.At(1).Type())
}

// isOwnCode leaves out other modules, which may offer no cheaper question.
func isOwnCode(pass *analysis.Pass, fn *types.Func) bool {
	if fn.Pkg() == nil {
		return false
	}
	if fn.Pkg() == pass.Pkg || pass.Module == nil {
		return fn.Pkg() == pass.Pkg
	}
	return strings.HasPrefix(fn.Pkg().Path()+"/", pass.Module.Path+"/")
}
