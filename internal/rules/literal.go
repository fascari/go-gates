package rules

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

const (
	codeOneLineLiteral = "S17"
)

func OneLineLiteral() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "onelineliteral",
		Doc:  "reports a struct literal with two named fields on one line",
		Run:  runOneLineLiteral,
	}
}

func runOneLineLiteral(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.CompositeLit)
			if ok && isStruct(pass, lit) && hasTwoFieldsOnOneLine(pass, lit) {
				pass.Report(diagnostic(lit, codeOneLineLiteral,
					"literal with several fields on one line; put each field on its own line"))
			}
			return true
		})
	}
	return nil, nil
}

func isStruct(pass *analysis.Pass, lit *ast.CompositeLit) bool {
	typ := pass.TypesInfo.TypeOf(lit)
	if typ == nil {
		return false
	}
	if ptr, ok := typ.Underlying().(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	_, ok := typ.Underlying().(*types.Struct)
	return ok
}

func hasTwoFieldsOnOneLine(pass *analysis.Pass, lit *ast.CompositeLit) bool {
	seen := map[int]bool{}
	for _, elt := range lit.Elts {
		if _, ok := elt.(*ast.KeyValueExpr); !ok {
			continue
		}
		line := pass.Fset.Position(elt.Pos()).Line
		if seen[line] {
			return true
		}
		seen[line] = true
	}
	return false
}
