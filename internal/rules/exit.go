package rules

import (
	"go/ast"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	codeExitOutsideMain = "S8"
)

func exitOutsideMain() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "exitoutsidemain",
		Doc:  "reports os.Exit and log.Fatal outside package main",
		Run:  runExitOutsideMain,
	}
}

func runExitOutsideMain(pass *analysis.Pass) (any, error) {
	if pass.Pkg.Name() == "main" {
		return nil, nil
	}
	exits := []string{"os.Exit", "log.Fatal", "log.Fatalf", "log.Fatalln"}
	for _, file := range pass.Files {
		if isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if ok && slices.Contains(exits, calledName(pass, call)) {
				pass.Report(diagnostic(call, codeExitOutsideMain, "exit outside package main skips deferred cleanup"))
			}
			return true
		})
	}
	return nil, nil
}
