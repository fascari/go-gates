package rules

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeBareSentinel = "S31"

	bareSentinelName = "baresentinel"
)

func bareSentinel() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: bareSentinelName,
		Doc:  "reports an exported domain operation that returns a sentinel error with no context",
	}
	domains := analyzer.Flags.String(domainsFlag, "", domainsUsage)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		if domainOf(strings.TrimSuffix(pass.Pkg.Path(), "_test"), splitDomains(*domains)) == "" {
			return nil, nil
		}
		inspectSource(pass, func(n ast.Node) {
			fn, ok := n.(*ast.FuncDecl)
			if ok && fn.Body != nil && fn.Name.IsExported() && takesContext(pass, fn) {
				reportBareSentinels(pass, fn.Body)
			}
		})
		return nil, nil
	}
	return analyzer
}

// A function that takes a context runs an operation. Without one it is a rule of the entity, and its caller knows the input.
func takesContext(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	declared, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return false
	}
	params := declared.Signature().Params()
	return params.Len() > 0 && types.TypeString(params.At(0).Type(), nil) == "context.Context"
}

func reportBareSentinels(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch stmt := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(stmt.Results) > 0 && returnsSentinel(pass, body, stmt.Results[len(stmt.Results)-1]) {
				pass.Report(bareReturn(pass, body, stmt))
			}
		default:
		}
		return true
	})
}

func bareReturn(pass *analysis.Pass, body *ast.BlockStmt, stmt *ast.ReturnStmt) analysis.Diagnostic {
	found := causedBy(diagnostic(stmt, codeBareSentinel,
		"sentinel error with no context; wrap it with the operation and its input, using %w"), stmt)
	variable := localVariable(pass, body, stmt.Results[len(stmt.Results)-1])
	if variable == nil {
		return found
	}
	for _, value := range assignedValues(pass, body, variable) {
		found = causedBy(found, value)
	}
	// An assignment with context may have gone.
	return causedByRemovalIn(found, span(variable.Pos(), stmt.End()))
}

func returnsSentinel(pass *analysis.Pass, body *ast.BlockStmt, expr ast.Expr) bool {
	if isSentinel(pass, expr) {
		return true
	}
	variable := localVariable(pass, body, expr)
	if variable == nil {
		return false
	}
	values := assignedValues(pass, body, variable)
	return len(values) > 0 && !slices.ContainsFunc(values, func(value ast.Expr) bool {
		return value == nil || !isSentinel(pass, value)
	})
}

func isSentinel(pass *analysis.Pass, expr ast.Expr) bool {
	name, ok := expr.(*ast.Ident)
	if selector, isSelector := expr.(*ast.SelectorExpr); isSelector {
		name, ok = selector.Sel, true
	}
	if !ok {
		return false
	}
	variable, isVar := pass.TypesInfo.Uses[name].(*types.Var)
	return isVar && variable.Pkg() != nil && variable.Parent() == variable.Pkg().Scope() && isError(variable.Type())
}
