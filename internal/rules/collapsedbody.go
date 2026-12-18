package rules

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeCollapsedBody    = "S13"
	messageCollapsedBody = "body collapsed onto the signature line; one statement per line"
)

func CollapsedBody() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "collapsedbody",
		Doc:  "reports a function or closure body written on one line",
		Run:  runCollapsedBody,
	}
}

func runCollapsedBody(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			body := bodyOf(n)
			if body != nil && len(body.List) > 0 && isOnOneLine(pass, body.Lbrace, body.Rbrace) {
				pass.Report(diagnosticAt(body.Lbrace, codeCollapsedBody, messageCollapsedBody))
			}
			return true
		})
	}
	return nil, nil
}

func bodyOf(n ast.Node) *ast.BlockStmt {
	if decl, ok := n.(*ast.FuncDecl); ok {
		return decl.Body
	}
	if lit, ok := n.(*ast.FuncLit); ok {
		return lit.Body
	}
	return nil
}
