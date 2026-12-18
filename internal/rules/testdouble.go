package rules

import (
	"go/ast"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeHandWrittenDouble = "S7"
	doubleMessage         = "hand-written test double; generate the mock, or follow the project pattern"
)

var (
	doubleName = regexp.MustCompile(`^(fake|stub|mock)[A-Za-z0-9_]*$`)
)

func handWrittenDouble() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "handwrittendouble",
		Doc:  "reports a fake, stub or mock struct written by hand in a test",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectTests(pass, func(n ast.Node) {
				spec, ok := n.(*ast.TypeSpec)
				if !ok {
					return
				}
				_, isStruct := spec.Type.(*ast.StructType)
				if isStruct && IsDoubleName(spec.Name.Name) {
					pass.Report(diagnostic(spec, codeHandWrittenDouble, doubleMessage))
				}
			})
			return nil, nil
		},
	}
}

func IsDoubleName(name string) bool {
	return doubleName.MatchString(name)
}
