package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
)

const (
	codeDefaultValue = "S44"
)

func defaultValue() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "defaultvalue",
		Doc:  "reports a default written as an if in a file whose Go version has cmp.Or",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				fileVersion := pass.TypesInfo.FileVersions[file]
				if fileVersion != "" && version.Compare(fileVersion, "go1.22") < 0 {
					continue
				}
				reportDefaults(pass, file)
			}
			return nil, nil
		},
	}
}

func reportDefaults(pass *analysis.Pass, file *ast.File) {
	branches := map[ast.Stmt]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		stmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		// An else if runs only when the first condition fails, and cmp.Or cannot say that.
		branches[stmt.Else] = true
		if !branches[stmt] && isDefault(pass, stmt) {
			pass.Report(diagnostic(stmt, codeDefaultValue, "default written as an if; use cmp.Or"))
		}
		return true
	})
}

func isDefault(pass *analysis.Pass, stmt *ast.IfStmt) bool {
	if stmt.Init != nil || stmt.Else != nil || len(stmt.Body.List) != 1 {
		return false
	}
	assign, ok := stmt.Body.List[0].(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return false
	}
	target, value := assign.Lhs[0], assign.Rhs[0]
	if !isPlainPath(target) || !fitsCmpOr(pass, target, value) {
		return false
	}
	if checked := comparedToZero(pass, stmt.Cond, token.EQL); checked != nil {
		return isSame(checked, target) && isSafeToEvaluate(pass, value)
	}
	// The default is already in the target, and the condition reads the value that replaces it.
	checked := comparedToZero(pass, stmt.Cond, token.NEQ)
	return checked != nil && isPlainPath(checked) && isSame(checked, value)
}

func isSame(a, b ast.Expr) bool {
	return types.ExprString(a) == types.ExprString(b)
}

// comparedToZero returns x of x == "", x == 0 or x == nil, in either order. With token.NEQ it reads != instead.
func comparedToZero(pass *analysis.Pass, cond ast.Expr, operator token.Token) ast.Expr {
	expr, ok := ast.Unparen(cond).(*ast.BinaryExpr)
	if !ok || expr.Op != operator {
		return nil
	}
	if isZero(pass, expr.Y) {
		return expr.X
	}
	if isZero(pass, expr.X) {
		return expr.Y
	}
	return nil
}

func isZero(pass *analysis.Pass, expr ast.Expr) bool {
	literal, ok := expr.(*ast.BasicLit)
	return isNil(pass, expr) || (ok && isZeroLiteral(literal))
}

func isPlainPath(expr ast.Expr) bool {
	switch path := expr.(type) {
	case *ast.Ident:
		return true
	case *ast.SelectorExpr:
		return isPlainPath(path.X)
	default:
		return false
	}
}

// cmp.Or takes values of one comparable type, which leaves out functions, slices and maps.
// An if that keeps the first of two errors is no default.
func fitsCmpOr(pass *analysis.Pass, target, value ast.Expr) bool {
	wanted := pass.TypesInfo.TypeOf(target)
	return wanted != nil && types.Comparable(wanted) && !isError(wanted) && types.Identical(wanted, pass.TypesInfo.TypeOf(value))
}

// cmp.Or always evaluates the fallback, so one that calls, indexes or follows a pointer stays in its if.
func isSafeToEvaluate(pass *analysis.Pass, fallback ast.Expr) bool {
	if pass.TypesInfo.Types[fallback].Value != nil {
		return true
	}
	switch expr := ast.Unparen(fallback).(type) {
	case *ast.Ident:
		return !isNil(pass, expr)
	case *ast.SelectorExpr:
		selection, isField := pass.TypesInfo.Selections[expr]
		if !isField {
			return true
		}
		return selection.Kind() == types.FieldVal && !selection.Indirect() && isSafeToEvaluate(pass, expr.X)
	default:
		return false
	}
}
