package rules

import (
	"go/ast"
	"go/types"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	codeLogAndReturn = "S23"
)

var (
	logMethod  = regexp.MustCompile(`^(Debug|Info|Warn|Warning|Error|Log|Print)(f|w|ln|Context|Attrs)?$`)
	loggerType = regexp.MustCompile(`(^|\.)(Logger|Log|SugaredLogger|Entry)$`)
)

type (
	// errorTrail follows the errors of one block. An error wrapped in a new variable keeps its origin.
	errorTrail struct {
		origin map[types.Object]types.Object
		logged map[types.Object]ast.Node
	}
)

func logAndReturn() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "logandreturn",
		Doc:  "reports an error that is logged and then returned by the same block",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				switch fn := n.(type) {
				case *ast.FuncDecl:
					if fn.Body != nil {
						reportLoggedReturns(pass, fn.Body, namedErrors(pass, fn.Type))
					}
				case *ast.FuncLit:
					reportLoggedReturns(pass, fn.Body, namedErrors(pass, fn.Type))
				default:
				}
			})
			return nil, nil
		},
	}
}

func namedErrors(pass *analysis.Pass, fn *ast.FuncType) []types.Object {
	var named []types.Object
	if fn.Results == nil {
		return nil
	}
	for _, field := range fn.Results.List {
		for _, name := range field.Names {
			if variable := pass.TypesInfo.Defs[name]; variable != nil && isError(variable.Type()) {
				named = append(named, variable)
			}
		}
	}
	return named
}

func reportLoggedReturns(pass *analysis.Pass, body *ast.BlockStmt, named []types.Object) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			reportLoggedReturn(pass, node.List, named)
		case *ast.CaseClause:
			reportLoggedReturn(pass, node.Body, named)
		default:
		}
		return true
	})
}

func reportLoggedReturn(pass *analysis.Pass, statements []ast.Stmt, named []types.Object) {
	trail := errorTrail{
		origin: map[types.Object]types.Object{},
		logged: map[types.Object]ast.Node{},
	}
	for _, stmt := range statements {
		ret, ok := stmt.(*ast.ReturnStmt)
		if !ok {
			trail.follow(pass, stmt)
			continue
		}
		returned := errorsIn(pass, ret)
		if len(ret.Results) == 0 {
			returned = named
		}
		for _, err := range returned {
			if call, wasLogged := trail.logged[trail.originOf(err)]; wasLogged {
				found := diagnostic(call, codeLogAndReturn,
					"error logged and returned; return it with context and let one boundary log it")
				// Between the two, code that ended the block or replaced the error may have gone.
				pass.Report(causedByRemovalIn(causedBy(found, call, ret), span(call.Pos(), ret.End())))
				break
			}
		}
		return
	}
}

func (t errorTrail) follow(pass *analysis.Pass, stmt ast.Stmt) {
	if assign, ok := stmt.(*ast.AssignStmt); ok {
		t.assign(pass, assign)
		return
	}
	ast.Inspect(stmt, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.BlockStmt:
			// What a block that returns logged belongs to its own return.
			return !endsInReturn(node)
		case *ast.CallExpr:
			if !logs(pass, node) {
				return true
			}
			found := errorsIn(pass, node)
			for _, err := range found {
				t.logged[t.originOf(err)] = node
			}
		default:
		}
		return true
	})
}

func (t errorTrail) assign(pass *analysis.Pass, assign *ast.AssignStmt) {
	var source types.Object
	for _, value := range assign.Rhs {
		if used := errorsIn(pass, value); len(used) > 0 {
			source = t.originOf(used[0])
		}
	}
	for _, target := range assign.Lhs {
		name, ok := target.(*ast.Ident)
		if !ok {
			continue
		}
		variable := pass.TypesInfo.ObjectOf(name)
		if variable == nil || !isError(variable.Type()) {
			continue
		}
		if source == nil {
			delete(t.origin, variable)
			delete(t.logged, variable)
			continue
		}
		t.origin[variable] = source
	}
}

func (t errorTrail) originOf(err types.Object) types.Object {
	if source, ok := t.origin[err]; ok {
		return source
	}
	return err
}

func endsInReturn(block *ast.BlockStmt) bool {
	if len(block.List) == 0 {
		return false
	}
	_, ok := block.List[len(block.List)-1].(*ast.ReturnStmt)
	return ok
}

func logs(pass *analysis.Pass, expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := calledFunc(pass, call)
	if fn == nil || !logMethod.MatchString(fn.Name()) {
		return false
	}
	if receiver := fn.Signature().Recv(); receiver != nil {
		return loggerType.MatchString(types.TypeString(receiver.Type(), nil))
	}
	return fn.Pkg() != nil && slices.Contains([]string{"log", "log/slog"}, fn.Pkg().Path())
}

func errorsIn(pass *analysis.Pass, node ast.Node) []types.Object {
	var found []types.Object
	ast.Inspect(node, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if variable, isVar := pass.TypesInfo.Uses[ident].(*types.Var); isVar && isError(variable.Type()) {
			found = append(found, variable)
		}
		return true
	})
	return found
}

func isError(t types.Type) bool {
	return types.Identical(t, types.Universe.Lookup("error").Type())
}
