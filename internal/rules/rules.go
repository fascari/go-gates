package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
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
			analyzer: FileName(),
			code:     codeFileName,
			hard:     true,
		},
		{
			analyzer: TestFileName(),
			code:     codeTestFileName,
			hard:     true,
		},
		{
			analyzer: TestifyAssert(),
			code:     codeTestifyAssert,
			hard:     true,
		},
		{
			analyzer: TimeNowInTest(),
			code:     codeTimeNowInTest,
		},
		{
			analyzer: OneLineRow(),
			code:     codeOneLineRow,
			hard:     true,
		},
		{
			analyzer: HandWrittenDouble(),
			code:     codeHandWrittenDouble,
			hardWith: func(project Project) bool {
				return project.GeneratesMocks
			},
		},
		{
			analyzer: ExitOutsideMain(),
			code:     codeExitOutsideMain,
			hard:     true,
		},
		{
			analyzer: TicketInTestName(),
			code:     codeTicketInTestName,
		},
		{
			analyzer: BareIntegerKey(),
			code:     codeBareIntegerKey,
		},
		{
			analyzer: PackageDoc(),
			code:     codePackageDoc,
		},
		{
			analyzer: CollapsedBody(),
			code:     codeCollapsedBody,
			hard:     true,
		},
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

func IsHard(code string, project Project) bool {
	return slices.ContainsFunc(catalog(), func(r rule) bool {
		return r.code == code && (r.hard || (r.hardWith != nil && r.hardWith(project)))
	})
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
