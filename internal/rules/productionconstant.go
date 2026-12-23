package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeProductionConstant = "S37"

	productionConstantFormat = "test expects %s of the code it tests; write the required value, or a wrong constant passes"
)

func productionConstant() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "productionconstant",
		Doc:  "reports a test that expects a constant of the code it tests instead of the required value",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				operands := comparedOperands(pass, n)
				for _, operand := range operands {
					if constant := testedConstant(pass, operand); constant != nil {
						pass.Report(diagnostic(n, codeProductionConstant,
							fmt.Sprintf(productionConstantFormat, constant.Name())))
						return
					}
				}
			})
			return nil, nil
		},
	}
}

func comparedOperands(pass *analysis.Pass, n ast.Node) []ast.Expr {
	switch node := n.(type) {
	case *ast.CallExpr:
		if isComparison(calledName(pass, node)) {
			return node.Args
		}
	case *ast.BinaryExpr:
		if node.Op == token.EQL || node.Op == token.NEQ {
			return []ast.Expr{node.X, node.Y}
		}
	default:
	}
	return nil
}

// testedConstant accepts a constant of a named type, since an enum member is the value the test means.
func testedConstant(pass *analysis.Pass, expr ast.Expr) *types.Const {
	name, ok := expr.(*ast.Ident)
	if selector, isSelector := expr.(*ast.SelectorExpr); isSelector {
		name, ok = selector.Sel, true
	}
	if !ok {
		return nil
	}
	declared, ok := pass.TypesInfo.Uses[name].(*types.Const)
	if !ok || declared.Pkg() == nil || declared.Parent() != declared.Pkg().Scope() {
		return nil
	}
	_, isBasic := declared.Type().(*types.Basic)
	isTested := declared.Pkg().Path() == strings.TrimSuffix(pass.Pkg.Path(), "_test")
	if !isBasic || !isTested || strings.HasSuffix(pass.Fset.Position(declared.Pos()).Filename, testSuffix) {
		return nil
	}
	return declared
}
