package rules

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	codeGoroutineRecover = "S18"
)

// recover works only in the goroutine that panicked, so a goroutine counts as contained when its
// function, or a function of the package that it calls, calls recover.
func GoroutineRecover() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "goroutinerecover",
		Doc:  "reports a goroutine that does not recover from a panic",
		Run:  runGoroutineRecover,
	}
}

func runGoroutineRecover(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	recovering := recoveringFuncs(pass)
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			fn := goroutineBody(pass, n)
			if fn != nil && !containsRecover(pass, fn, recovering) {
				pass.Report(diagnostic(n, codeGoroutineRecover,
					"goroutine without recover() in its body; a panic here ends the process, contain it and return an error"))
			}
			return true
		})
	}
	return nil, nil
}

func goroutineBody(pass *analysis.Pass, n ast.Node) ast.Expr {
	switch n := n.(type) {
	case *ast.GoStmt:
		return n.Call.Fun
	case *ast.CallExpr:
		callee, ok := typeutil.Callee(pass.TypesInfo, n).(*types.Func)
		if ok && startsGoroutine(callee) && len(n.Args) == 1 {
			return n.Args[0]
		}
	default:
		return nil
	}
	return nil
}

func startsGoroutine(fn *types.Func) bool {
	switch fn.FullName() {
	case "(*sync.WaitGroup).Go", "(*golang.org/x/sync/errgroup.Group).Go":
		return true
	default:
		return false
	}
}

func containsRecover(pass *analysis.Pass, fn ast.Expr, recovering map[types.Object]bool) bool {
	if lit, ok := fn.(*ast.FuncLit); ok {
		return callsRecover(pass, lit.Body, recovering)
	}
	callee := typeutil.Callee(pass.TypesInfo, &ast.CallExpr{Fun: fn})
	return callee != nil && recovering[callee]
}

func recoveringFuncs(pass *analysis.Pass) map[types.Object]bool {
	found := map[types.Object]bool{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Body != nil && callsRecover(pass, fn.Body, nil) {
				found[pass.TypesInfo.Defs[fn.Name]] = true
			}
		}
	}
	return found
}

func callsRecover(pass *analysis.Pass, body ast.Node, recovering map[types.Object]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || found {
			return !found
		}
		callee := typeutil.Callee(pass.TypesInfo, call)
		if builtin, ok := callee.(*types.Builtin); ok && builtin.Name() == "recover" {
			found = true
		}
		if callee != nil && recovering[callee] {
			found = true
		}
		return !found
	})
	return found
}
