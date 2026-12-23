package rules

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// assignedValues returns what a function assigns to a variable, with nil for a value from a call with several results.
func assignedValues(pass *analysis.Pass, body *ast.BlockStmt, variable types.Object) []ast.Expr {
	var values []ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		var targets, sources []ast.Expr
		switch stmt := n.(type) {
		case *ast.AssignStmt:
			targets, sources = stmt.Lhs, stmt.Rhs
		case *ast.ValueSpec:
			if len(stmt.Values) == 0 {
				return true
			}
			for _, name := range stmt.Names {
				targets = append(targets, name)
			}
			sources = stmt.Values
		default:
			return true
		}
		for i, target := range targets {
			if writesTo(pass, target, variable) {
				values = append(values, sourceAt(sources, i, len(targets)))
			}
		}
		return true
	})
	return values
}

func sourceAt(sources []ast.Expr, index, targets int) ast.Expr {
	if len(sources) != targets {
		return nil
	}
	return sources[index]
}

func writesTo(pass *analysis.Pass, target ast.Expr, variable types.Object) bool {
	switch expr := target.(type) {
	case *ast.Ident:
		return pass.TypesInfo.ObjectOf(expr) == variable
	case *ast.SelectorExpr:
		return writesTo(pass, expr.X, variable)
	default:
		return false
	}
}

func localVariable(pass *analysis.Pass, body *ast.BlockStmt, expr ast.Expr) types.Object {
	name, ok := expr.(*ast.Ident)
	if !ok {
		return nil
	}
	variable, ok := pass.TypesInfo.Uses[name].(*types.Var)
	if !ok || variable.Pos() < body.Pos() || variable.Pos() >= body.End() {
		return nil
	}
	return variable
}
