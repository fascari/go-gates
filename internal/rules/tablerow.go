package rules

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeOneLineRow = "S6"
)

func OneLineRow() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "onelinerow",
		Doc:  "reports a table row written on one line",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				row, ok := n.(*ast.CompositeLit)
				if ok && isNamedRow(row) && isOnOneLine(pass, row) {
					pass.Report(diagnostic(row, codeOneLineRow, "table row must be a multiline literal"))
				}
			})
			return nil, nil
		},
	}
}

func isNamedRow(row *ast.CompositeLit) bool {
	if row.Type != nil || len(row.Elts) == 0 {
		return false
	}
	field, ok := row.Elts[0].(*ast.KeyValueExpr)
	if !ok {
		return false
	}
	key, ok := field.Key.(*ast.Ident)
	return ok && key.Name == "name"
}

func isOnOneLine(pass *analysis.Pass, row *ast.CompositeLit) bool {
	return pass.Fset.Position(row.Lbrace).Line == pass.Fset.Position(row.Rbrace).Line
}
