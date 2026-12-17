package rules

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

func All() []*analysis.Analyzer {
	return []*analysis.Analyzer{
		NestedAppend(),
		OneLineLiteral(),
		GoroutineRecover(),
	}
}

func IsHard(code string) bool {
	switch code {
	case codeNestedAppend, codeOneLineLiteral:
		return true
	default:
		return false
	}
}

func diagnostic(node ast.Node, code, message string) analysis.Diagnostic {
	return analysis.Diagnostic{
		Pos:      node.Pos(),
		Category: code,
		Message:  message,
	}
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go")
}
