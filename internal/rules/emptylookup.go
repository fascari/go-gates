package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	codeEmptyLookup = "S24"
)

type (
	lookup struct {
		body    *ast.BlockStmt
		results *types.Tuple
	}
)

func emptyLookup() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "emptylookup",
		Doc:  "reports a matched error answered with an empty value and no error",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				switch fn := n.(type) {
				case *ast.FuncDecl:
					if fn.Body != nil {
						reportEmptyLookups(pass, fn.Body, pass.TypesInfo.Defs[fn.Name].Type())
					}
				case *ast.FuncLit:
					reportEmptyLookups(pass, fn.Body, pass.TypesInfo.TypeOf(fn))
				default:
				}
			})
			return nil, nil
		},
	}
}

func reportEmptyLookups(pass *analysis.Pass, body *ast.BlockStmt, fn types.Type) {
	signature, ok := fn.(*types.Signature)
	if !ok || signature.Results().Len() < 2 {
		return
	}
	found := lookup{
		body:    body,
		results: signature.Results(),
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.IfStmt:
			if matchesError(pass, stmt.Cond) {
				found.reportEmptySuccess(pass, stmt.Cond, stmt.Body.List)
			}
		case *ast.CaseClause:
			matches := func(cond ast.Expr) bool {
				return matchesError(pass, cond)
			}
			if matched := slices.IndexFunc(stmt.List, matches); matched >= 0 {
				found.reportEmptySuccess(pass, stmt.List[matched], stmt.Body)
			}
		default:
		}
		return true
	})
}

func matchesError(pass *analysis.Pass, cond ast.Expr) bool {
	found := false
	ast.Inspect(cond, func(n ast.Node) bool {
		switch expr := n.(type) {
		case *ast.UnaryExpr:
			return expr.Op != token.NOT
		case *ast.CallExpr:
			found = found || slices.Contains([]string{"errors.Is", "errors.As", "errors.AsType"}, calledName(pass, expr))
		case *ast.BinaryExpr:
			found = found || comparesErrors(pass, expr)
		default:
		}
		return !found
	})
	return found
}

func comparesErrors(pass *analysis.Pass, expr *ast.BinaryExpr) bool {
	if expr.Op != token.EQL {
		return false
	}
	left, right := pass.TypesInfo.TypeOf(expr.X), pass.TypesInfo.TypeOf(expr.Y)
	return left != nil && right != nil && isError(left) && isError(right)
}

func (l lookup) reportEmptySuccess(pass *analysis.Pass, matched ast.Expr, statements []ast.Stmt) {
	results := l.results
	for _, stmt := range statements {
		ret, ok := stmt.(*ast.ReturnStmt)
		if !ok || len(ret.Results) != results.Len() || !isNil(pass, ret.Results[results.Len()-1]) {
			continue
		}
		for i := range results.Len() - 1 {
			if l.isEmptyEntity(pass, ret.Results[i], results.At(i).Type()) {
				found := causedBy(diagnostic(ret, codeEmptyLookup,
					"empty value returned as success; return a not-found error the caller can match"), matched, ret)
				if variable := localVariable(pass, l.body, ret.Results[i]); variable != nil {
					// What filled the variable may have gone.
					found = causedByRemovalIn(found, span(variable.Pos(), ret.End()))
				}
				pass.Report(found)
				break
			}
		}
	}
}

func (l lookup) isEmptyEntity(pass *analysis.Pass, expr ast.Expr, declared types.Type) bool {
	if lit, ok := expr.(*ast.CompositeLit); ok {
		return len(lit.Elts) == 0 && isStruct(pass, lit)
	}
	// A variable nobody assigned is as empty as a literal, even when a failed call got its address.
	if variable := localVariable(pass, l.body, expr); variable != nil && isStructType(variable.Type()) {
		return !slices.ContainsFunc(assignedValues(pass, l.body, variable), func(value ast.Expr) bool {
			lit, isLit := value.(*ast.CompositeLit)
			return !isLit || len(lit.Elts) > 0
		})
	}
	_, isPointer := declared.Underlying().(*types.Pointer)
	return isPointer && isNil(pass, expr)
}

func isNil(pass *analysis.Pass, expr ast.Expr) bool {
	return pass.TypesInfo.Types[expr].IsNil()
}
