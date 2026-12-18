package rules

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeTestifyAssert = "S3"
	testifyAssertPath = "github.com/stretchr/testify/assert"
)

func testifyAssert() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "testifyassert",
		Doc:  "reports a call into testify assert in a test",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return
				}
				fn := calledFunc(pass, call)
				if fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == testifyAssertPath {
					pass.Report(diagnostic(call, codeTestifyAssert, "use require, assert lets the test continue after a failure"))
				}
			})
			return nil, nil
		},
	}
}
