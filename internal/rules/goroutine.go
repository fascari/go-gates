package rules

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	codeGoroutineRecover = "S18"
)

type (
	recoverFuncs struct {
		handlers map[types.Object]bool
		guarded  map[types.Object]bool
	}
)

func goroutineRecover() *analysis.Analyzer {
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
	recovering := findRecoverFuncs(pass)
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
	if stmt, isGo := n.(*ast.GoStmt); isGo {
		return stmt.Call.Fun
	}
	call, isCall := n.(*ast.CallExpr)
	if !isCall {
		return nil
	}
	callee, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if ok && startsGoroutine(callee) && len(call.Args) == 1 {
		return call.Args[0]
	}
	return nil
}

func startsGoroutine(fn *types.Func) bool {
	starters := []string{"(*sync.WaitGroup).Go", "(*golang.org/x/sync/errgroup.Group).Go"}
	return slices.Contains(starters, fn.FullName())
}

func containsRecover(pass *analysis.Pass, fn ast.Expr, funcs recoverFuncs) bool {
	if lit, ok := fn.(*ast.FuncLit); ok {
		return defersRecover(pass, lit.Body, funcs.handlers) || callsAny(pass, lit.Body, funcs.guarded)
	}
	callee := typeutil.Callee(pass.TypesInfo, &ast.CallExpr{Fun: fn})
	return callee != nil && funcs.guarded[callee]
}

func findRecoverFuncs(pass *analysis.Pass) recoverFuncs {
	handlers := funcsWhere(pass, func(body *ast.BlockStmt) bool {
		return callsRecoverDirectly(pass, body)
	})
	guarded := funcsWhere(pass, func(body *ast.BlockStmt) bool {
		return defersRecover(pass, body, handlers)
	})
	return recoverFuncs{
		handlers: handlers,
		guarded:  guarded,
	}
}

func funcsWhere(pass *analysis.Pass, matches func(*ast.BlockStmt) bool) map[types.Object]bool {
	found := map[types.Object]bool{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Body != nil && matches(fn.Body) {
				found[pass.TypesInfo.Defs[fn.Name]] = true
			}
		}
	}
	return found
}

func defersRecover(pass *analysis.Pass, body ast.Node, handlers map[types.Object]bool) bool {
	// recover stops a panic only when a deferred function calls it directly, in the panicking goroutine.
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		deferred, ok := n.(*ast.DeferStmt)
		if !ok || found {
			return !found
		}
		if lit, isLit := deferred.Call.Fun.(*ast.FuncLit); isLit {
			found = callsRecoverDirectly(pass, lit.Body)
			return !found
		}
		found = handlers[typeutil.Callee(pass.TypesInfo, deferred.Call)]
		return !found
	})
	return found
}

func callsRecoverDirectly(pass *analysis.Pass, body ast.Node) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested || found {
			return false
		}
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin)
		found = ok && builtin.Name() == "recover"
		return !found
	})
	return found
}

func callsAny(pass *analysis.Pass, body ast.Node, funcs map[types.Object]bool) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if ok && !found {
			found = funcs[typeutil.Callee(pass.TypesInfo, call)]
		}
		return !found
	})
	return found
}
