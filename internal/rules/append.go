package rules

import (
	"go/ast"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	codeNestedAppend = "S15"
)

func NestedAppend() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "nestedappend",
		Doc:  "reports a nested append in a file whose Go version has slices.Concat",
		Run:  runNestedAppend,
	}
}

func runNestedAppend(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		// A build constraint can lower a file's version below the one in go.mod.
		fileVersion := pass.TypesInfo.FileVersions[file]
		if fileVersion != "" && version.Compare(fileVersion, "go1.22") < 0 {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && isNestedAppend(pass, call) {
				pass.Report(diagnostic(call, codeNestedAppend, "nested append; use slices.Concat"))
			}
			return true
		})
	}
	return nil, nil
}

func isNestedAppend(pass *analysis.Pass, call *ast.CallExpr) bool {
	if !isAppend(pass, call) || len(call.Args) == 0 {
		return false
	}
	inner, ok := call.Args[0].(*ast.CallExpr)
	return ok && isAppend(pass, inner)
}

func isAppend(pass *analysis.Pass, call *ast.CallExpr) bool {
	builtin, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Builtin)
	return ok && builtin.Name() == "append"
}
