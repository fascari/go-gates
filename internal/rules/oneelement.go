package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeOneElement = "S38"
)

var (
	testifyLength = regexp.MustCompile(`testify/(require|assert)\.(Assertions\)\.)?Lenf?$`)
)

func oneElement() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "oneelement",
		Doc:  "reports a test that checks the length of a list of structs and then a field of one element",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				if block, ok := n.(*ast.BlockStmt); ok {
					reportOneElement(pass, block)
				}
			})
			return nil, nil
		},
	}
}

func reportOneElement(pass *analysis.Pass, block *ast.BlockStmt) {
	measured := map[types.Object]bool{}
	ast.Inspect(block, func(n ast.Node) bool {
		if inner, ok := n.(*ast.BlockStmt); ok && inner != block {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok {
			if list := measuredList(pass, call); list != nil {
				measured[list] = true
			}
		}
		operands := comparedOperands(pass, n)
		for _, operand := range operands {
			if list := listOfField(pass, operand); list != nil && measured[list] {
				pass.Report(diagnostic(n, codeOneElement,
					"length and one field of a list checked; compare the whole list, or a wrong element passes"))
				delete(measured, list)
			}
		}
		return true
	})
}

func measuredList(pass *analysis.Pass, call *ast.CallExpr) types.Object {
	name, isIdent := call.Fun.(*ast.Ident)
	isLen := isIdent && name.Name == "len"
	if !isLen && !testifyLength.MatchString(calledName(pass, call)) {
		return nil
	}
	for _, arg := range call.Args {
		if list := structList(pass, arg); list != nil {
			return list
		}
	}
	return nil
}

func structList(pass *analysis.Pass, expr ast.Expr) types.Object {
	name, ok := expr.(*ast.Ident)
	if !ok || pass.TypesInfo.Uses[name] == nil {
		return nil
	}
	list, ok := pass.TypesInfo.Uses[name].Type().Underlying().(*types.Slice)
	if !ok || !isStructType(list.Elem()) {
		return nil
	}
	return pass.TypesInfo.Uses[name]
}

// listOfField returns the list of an operand such as loans[0].ID.
func listOfField(pass *analysis.Pass, expr ast.Expr) types.Object {
	field, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	element, ok := field.X.(*ast.IndexExpr)
	if !ok {
		return nil
	}
	index, ok := element.Index.(*ast.BasicLit)
	if !ok || index.Kind != token.INT {
		return nil
	}
	return structList(pass, element.X)
}
