package rules

import (
	"go/ast"
	"go/types"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeDecodeError = "S35"
)

var (
	decodeCall = regexp.MustCompile(`^(Decode|DecodeElement|Unmarshal|UnmarshalRead|ParseForm|ParseMultipartForm)$`)
)

func decodeError() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "decodeerror",
		Doc:  "reports an HTTP handler that rejects a request it cannot decode and never reads the error",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				switch fn := n.(type) {
				case *ast.FuncDecl:
					if fn.Body != nil && writesResponse(pass, fn.Type) {
						reportDecodeErrors(pass, fn.Body)
					}
				case *ast.FuncLit:
					if writesResponse(pass, fn.Type) {
						reportDecodeErrors(pass, fn.Body)
					}
				default:
				}
			})
			return nil, nil
		},
	}
}

func writesResponse(pass *analysis.Pass, fn *ast.FuncType) bool {
	for _, field := range fn.Params.List {
		if types.TypeString(pass.TypesInfo.TypeOf(field.Type), nil) == "net/http.ResponseWriter" {
			return true
		}
	}
	return false
}

func reportDecodeErrors(pass *analysis.Pass, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncLit); ok {
			return !writesResponse(pass, fn.Type)
		}
		stmt, ok := n.(*ast.IfStmt)
		if !ok {
			return true
		}
		failed := failedError(pass, stmt.Cond)
		if failed != nil && !mentions(pass, stmt.Body, failed) && isDecode(pass, lastAssigned(pass, body, stmt.Cond)) {
			pass.Report(diagnostic(stmt, codeDecodeError,
				"request rejected and its decode error lost; log the error, or nobody can tell why it was refused"))
		}
		return true
	})
}

// lastAssigned returns the value of the last assignment to the error that cond tests, because err is often reused.
func lastAssigned(pass *analysis.Pass, body *ast.BlockStmt, cond ast.Expr) ast.Expr {
	failed := failedError(pass, cond)
	var last ast.Expr
	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || assign.Pos() >= cond.Pos() {
			return true
		}
		for _, target := range assign.Lhs {
			if writesTo(pass, target, failed) {
				last = assign.Rhs[len(assign.Rhs)-1]
			}
		}
		return true
	})
	return last
}

func isDecode(pass *analysis.Pass, value ast.Expr) bool {
	call, ok := value.(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := calledFunc(pass, call)
	return fn != nil && decodeCall.MatchString(fn.Name())
}
