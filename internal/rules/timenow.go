package rules

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeTimeNowInTest = "S5"
)

func timeNowInTest() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "timenowintest",
		Doc:  "reports time.Now in a test",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				call, ok := n.(*ast.CallExpr)
				if ok && calledName(pass, call) == "time.Now" {
					pass.Report(diagnostic(call, codeTimeNowInTest, "time.Now in a test; inject the clock"))
				}
			})
			return nil, nil
		},
	}
}
