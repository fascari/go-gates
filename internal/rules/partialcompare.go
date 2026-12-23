package rules

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codePartialCompare = "S32"
)

var (
	testifyComparison = regexp.MustCompile(`testify/(require|assert)\.(Assertions\)\.)?(Equal(Values)?|ElementsMatch|Subset)f?$`)
	libraryComparison = regexp.MustCompile(`^(reflect\.DeepEqual|(slices|maps)\.Equal|.*/go-cmp/cmp\.(Diff|Equal))$`)
)

func partialCompare() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "partialcompare",
		Doc:  "reports a test that reduces a list of structs to some of their fields and compares only those",
		Run: func(pass *analysis.Pass) (any, error) {
			compared := comparedVariables(pass)
			inspectTests(pass, func(n ast.Node) {
				loop, ok := n.(*ast.RangeStmt)
				if !ok {
					return
				}
				if comparison := compared[reducedInto(pass, loop)]; comparison != nil {
					found := diagnostic(loop, codePartialCompare,
						"list of structs reduced to some fields; compare the whole list")
					pass.Report(causedBy(found, loop, comparison))
				}
			})
			return nil, nil
		},
	}
}

// comparedVariables keeps the first comparison of each variable, since a later one adds no violation.
func comparedVariables(pass *analysis.Pass) map[types.Object]*ast.CallExpr {
	compared := map[types.Object]*ast.CallExpr{}
	inspectTests(pass, func(n ast.Node) {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isComparison(calledName(pass, call)) {
			return
		}
		for _, arg := range call.Args {
			name, isIdent := arg.(*ast.Ident)
			if !isIdent {
				continue
			}
			if used := pass.TypesInfo.Uses[name]; used != nil && compared[used] == nil {
				compared[used] = call
			}
		}
	})
	return compared
}

func isComparison(name string) bool {
	return testifyComparison.MatchString(name) || libraryComparison.MatchString(name)
}

// reducedInto returns the variable that receives the fields, or nil when the loop does something else.
func reducedInto(pass *analysis.Pass, loop *ast.RangeStmt) types.Object {
	item, ok := loop.Value.(*ast.Ident)
	if !ok || len(loop.Body.List) != 1 {
		return nil
	}
	variable := pass.TypesInfo.Defs[item]
	assign, ok := loop.Body.List[0].(*ast.AssignStmt)
	if !ok || variable == nil || !isStructType(variable.Type()) || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
		return nil
	}
	target, field := assign.Lhs[0], assign.Rhs[0]
	if index, isIndex := target.(*ast.IndexExpr); isIndex {
		target = index.X
	}
	if call, isCall := field.(*ast.CallExpr); isCall && isAppend(pass, call) && len(call.Args) == 2 {
		field = call.Args[1]
	}
	name, ok := target.(*ast.Ident)
	if !ok || !isFieldOf(pass, field, variable) {
		return nil
	}
	return pass.TypesInfo.Uses[name]
}

func isStructType(t types.Type) bool {
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		t = pointer.Elem()
	}
	_, ok := t.Underlying().(*types.Struct)
	return ok
}

func isFieldOf(pass *analysis.Pass, expr ast.Expr, variable types.Object) bool {
	if conversion, ok := expr.(*ast.CallExpr); ok && len(conversion.Args) == 1 && pass.TypesInfo.Types[conversion.Fun].IsType() {
		expr = conversion.Args[0]
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	owner, ok := selector.X.(*ast.Ident)
	return ok && pass.TypesInfo.Uses[owner] == variable
}
