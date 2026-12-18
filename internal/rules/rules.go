package rules

import (
	"go/ast"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

type (
	rule struct {
		analyzer *analysis.Analyzer
		code     string
		hard     bool
	}
)

func catalog() []rule {
	return []rule{
		{
			analyzer: NestedAppend(),
			code:     codeNestedAppend,
			hard:     true,
		},
		{
			analyzer: OneLineLiteral(),
			code:     codeOneLineLiteral,
			hard:     true,
		},
		{
			analyzer: GoroutineRecover(),
			code:     codeGoroutineRecover,
			hard:     false,
		},
	}
}

func All() []*analysis.Analyzer {
	rules := catalog()
	analyzers := make([]*analysis.Analyzer, 0, len(rules))
	for _, r := range rules {
		analyzers = append(analyzers, r.analyzer)
	}
	return analyzers
}

func IsHard(code string) bool {
	return slices.ContainsFunc(catalog(), func(r rule) bool {
		return r.code == code && r.hard
	})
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
