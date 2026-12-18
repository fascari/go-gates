package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

type (
	Project struct {
		GeneratesMocks bool
	}

	rule struct {
		analyzer *analysis.Analyzer
		code     string
		hard     bool
		hardWith func(Project) bool
	}
)

// A rule is added here only, so the vet tool and the gate always agree on what runs and what fails.
func catalog() []rule {
	return []rule{
		{
			analyzer: fileName(),
			code:     codeFileName,
			hard:     true,
		},
		{
			analyzer: testFileName(),
			code:     codeTestFileName,
			hard:     true,
		},
		{
			analyzer: testifyAssert(),
			code:     codeTestifyAssert,
			hard:     true,
		},
		{
			analyzer: timeNowInTest(),
			code:     codeTimeNowInTest,
		},
		{
			analyzer: oneLineRow(),
			code:     codeOneLineRow,
			hard:     true,
		},
		{
			analyzer: handWrittenDouble(),
			code:     codeHandWrittenDouble,
			hardWith: func(project Project) bool {
				return project.GeneratesMocks
			},
		},
		{
			analyzer: exitOutsideMain(),
			code:     codeExitOutsideMain,
			hard:     true,
		},
		{
			analyzer: ticketInTestName(),
			code:     codeTicketInTestName,
		},
		{
			analyzer: bareIntegerKey(),
			code:     codeBareIntegerKey,
		},
		{
			analyzer: packageDoc(),
			code:     codePackageDoc,
		},
		{
			analyzer: collapsedBody(),
			code:     codeCollapsedBody,
			hard:     true,
		},
		{
			analyzer: nestedAppend(),
			code:     codeNestedAppend,
			hard:     true,
		},
		{
			analyzer: oneLineLiteral(),
			code:     codeOneLineLiteral,
			hard:     true,
		},
		{
			analyzer: goroutineRecover(),
			code:     codeGoroutineRecover,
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

func HardCodes(project Project) map[string]bool {
	rules := catalog()
	hard := make(map[string]bool, len(rules))
	for _, r := range rules {
		hard[r.code] = r.hard || (r.hardWith != nil && r.hardWith(project))
	}
	return hard
}

func diagnostic(node ast.Node, code, message string) analysis.Diagnostic {
	return diagnosticAt(node.Pos(), code, message)
}

func diagnosticAt(pos token.Pos, code, message string) analysis.Diagnostic {
	return analysis.Diagnostic{
		Pos:      pos,
		Category: code,
		Message:  message,
	}
}

func isOnOneLine(pass *analysis.Pass, from, to token.Pos) bool {
	return pass.Fset.Position(from).Line == pass.Fset.Position(to).Line
}

func inspectTests(pass *analysis.Pass, visit func(ast.Node)) {
	for _, file := range pass.Files {
		if !isTestFile(pass, file) {
			continue
		}
		ast.Inspect(file, func(n ast.Node) bool {
			visit(n)
			return true
		})
	}
}

func calledFunc(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn, _ := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	return fn
}

func calledName(pass *analysis.Pass, call *ast.CallExpr) string {
	fn := calledFunc(pass, call)
	if fn == nil {
		return ""
	}
	return fn.FullName()
}

func isTestFile(pass *analysis.Pass, file *ast.File) bool {
	return strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go")
}
