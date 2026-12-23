package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeLogWithoutError = "S33"
)

var (
	failureLogMethod = regexp.MustCompile(`^(Warn|Warning|Error)(f|w|ln|Context)?$`)
)

func logWithoutError() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "logwithouterror",
		Doc:  "reports a warning or error log in a failure branch that never reads the error",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				stmt, ok := n.(*ast.IfStmt)
				if !ok {
					return
				}
				failed := failedError(pass, stmt.Cond)
				if failed != nil && !mentions(pass, stmt.Body, failed) {
					reportBlindLogs(pass, stmt)
				}
			})
			return nil, nil
		},
	}
}

// failedError returns the variable that err != nil tests, also when && adds a condition.
func failedError(pass *analysis.Pass, cond ast.Expr) types.Object {
	expr, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok {
		return nil
	}
	if expr.Op == token.LAND {
		if left := failedError(pass, expr.X); left != nil {
			return left
		}
		return failedError(pass, expr.Y)
	}
	name, ok := expr.X.(*ast.Ident)
	if !ok || expr.Op != token.NEQ || !isNil(pass, expr.Y) {
		return nil
	}
	variable := pass.TypesInfo.Uses[name]
	if variable == nil || !isError(variable.Type()) {
		return nil
	}
	return variable
}

func mentions(pass *analysis.Pass, node ast.Node, variable types.Object) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		name, ok := n.(*ast.Ident)
		found = found || (ok && pass.TypesInfo.Uses[name] == variable)
		return !found
	})
	return found
}

func reportBlindLogs(pass *analysis.Pass, branch *ast.IfStmt) {
	ast.Inspect(branch.Body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt:
			return failedError(pass, node.Cond) == nil
		case *ast.CallExpr:
			fn := calledFunc(pass, node)
			if fn != nil && failureLogMethod.MatchString(fn.Name()) && logs(pass, node) && len(errorsIn(pass, node)) == 0 {
				found := diagnostic(node, codeLogWithoutError,
					"failure logged without its error; add the error, or the cause is lost")
				// Another line of the branch may have read the error and gone.
				pass.Report(causedByRemovalIn(causedBy(found, node, branch.Cond), branch.Body))
			}
		default:
		}
		return true
	})
}
