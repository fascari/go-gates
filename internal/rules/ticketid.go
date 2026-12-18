package rules

import (
	"go/ast"
	"go/token"
	"regexp"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	codeTicketInTestName = "S9"
)

var (
	ticketInFunc   = regexp.MustCompile(`^Test[A-Za-z0-9_]*[A-Z]{2,}[0-9]{3,}`)
	ticketInString = regexp.MustCompile(`[A-Z]{2,6}-[0-9]{2,6}`)
)

func ticketInTestName() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "ticketintestname",
		Doc:  "reports a ticket id in a test or subtest name",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				if hasTicket(pass, n) {
					pass.Report(diagnostic(n, codeTicketInTestName, "ticket id in a test name; name the behavior"))
				}
			})
			return nil, nil
		},
	}
}

func hasTicket(pass *analysis.Pass, n ast.Node) bool {
	if decl, ok := n.(*ast.FuncDecl); ok {
		return ticketInFunc.MatchString(decl.Name.Name)
	}
	call, ok := n.(*ast.CallExpr)
	return ok && isSubtestWithTicket(pass, call)
}

func isSubtestWithTicket(pass *analysis.Pass, call *ast.CallExpr) bool {
	runs := []string{"(*testing.T).Run", "(*testing.B).Run"}
	if len(call.Args) == 0 || !slices.Contains(runs, calledName(pass, call)) {
		return false
	}
	name, ok := call.Args[0].(*ast.BasicLit)
	return ok && name.Kind == token.STRING && ticketInString.MatchString(name.Value)
}
