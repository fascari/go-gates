package rules

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeElse = "S21"
)

func elseBranch() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "elsebranch",
		Doc:  "reports an else branch",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				ast.Inspect(file, func(n ast.Node) bool {
					stmt, ok := n.(*ast.IfStmt)
					if ok && stmt.Else != nil {
						pass.Report(diagnostic(stmt.Else, codeElse,
							"else branch; return early, set the default first or use a switch"))
					}
					return true
				})
			}
			return nil, nil
		},
	}
}
