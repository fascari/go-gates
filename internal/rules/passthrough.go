package rules

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codePassThrough = "S30"
)

func passThrough() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "passthrough",
		Doc:  "reports an unexported function that only forwards to another and has one caller",
		Run: func(pass *analysis.Pass) (any, error) {
			called, used := countUses(pass)
			// A file for one platform or Go version forwards so that its counterpart can do more.
			isPlain := func(pass *analysis.Pass, file *ast.File) bool {
				name := strings.TrimSuffix(pass.Fset.File(file.Pos()).Name(), ".go")
				return !isTestFile(pass, file) && !hasBuildConstraint(file) && withoutPlatform(name) == name
			}
			inspectFiles(pass, func(n ast.Node) {
				fn, ok := n.(*ast.FuncDecl)
				if !ok || fn.Name.IsExported() || !onlyForwards(pass, fn) {
					return
				}
				declared := pass.TypesInfo.Defs[fn.Name]
				if called[declared] == 1 && used[declared] == 1 {
					found := diagnostic(fn, codePassThrough,
						"function with one caller that only forwards; write its line at the caller")
					pass.Report(causedBy(found, span(fn.Pos(), fn.End())))
				}
			}, isPlain)
			return nil, nil
		},
	}
}

// A function used as a value needs its name, so calls are counted apart from every other use.
func countUses(pass *analysis.Pass) (called, used map[types.Object]int) {
	called, used = map[types.Object]int{}, map[types.Object]int{}
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch expr := n.(type) {
			case *ast.CallExpr:
				if fn := calledFunc(pass, expr); fn != nil {
					called[fn.Origin()]++
				}
			case *ast.Ident:
				if fn, ok := pass.TypesInfo.Uses[expr].(*types.Func); ok {
					used[fn.Origin()]++
				}
			default:
			}
			return true
		})
	}
	return called, used
}

func onlyForwards(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return false
	}
	var expr ast.Expr
	switch stmt := fn.Body.List[0].(type) {
	case *ast.ExprStmt:
		expr = stmt.X
	case *ast.ReturnStmt:
		if len(stmt.Results) == 1 {
			expr = stmt.Results[0]
		}
	default:
	}
	call, ok := expr.(*ast.CallExpr)
	if !ok || calledFunc(pass, call) == nil {
		return false
	}
	// Any other argument, such as a query or a limit, is something the function hides from its caller.
	for _, arg := range call.Args {
		if !isParameter(pass, fn, arg) {
			return false
		}
	}
	return true
}

func isParameter(pass *analysis.Pass, fn *ast.FuncDecl, arg ast.Expr) bool {
	name, ok := arg.(*ast.Ident)
	if !ok {
		return false
	}
	used := pass.TypesInfo.Uses[name]
	return used != nil && used.Pos() >= fn.Type.Params.Pos() && used.Pos() < fn.Type.Params.End()
}
