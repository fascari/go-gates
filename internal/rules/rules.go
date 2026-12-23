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

// A rule is added to one of the four lists here only, so the vet tool and the gate always agree on what runs and what fails.
func catalog() []rule {
	return slices.Concat(sourceRules(), designRules(), behaviorRules(), testRules())
}

func sourceRules() []rule {
	return []rule{
		{
			analyzer: fileName(),
			code:     codeFileName,
			hard:     true,
		},
		{
			analyzer: exitOutsideMain(),
			code:     codeExitOutsideMain,
			hard:     true,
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
		{
			analyzer: commentWithoutReason(),
			code:     codeNoReason,
			hard:     true,
		},
		{
			analyzer: longComment(),
			code:     codeLongComment,
			hard:     true,
		},
	}
}

func designRules() []rule {
	return []rule{
		{
			analyzer: tooManyArguments(),
			code:     codeTooManyArguments,
			hard:     true,
		},
		{
			analyzer: domainImport(),
			code:     codeDomainImport,
			hard:     true,
		},
		{
			analyzer: elseBranch(),
			code:     codeElse,
			hard:     true,
		},
		{
			analyzer: accessorPrefix(),
			code:     codeAccessorPrefix,
			hard:     true,
		},
		{
			analyzer: logAndReturn(),
			code:     codeLogAndReturn,
			hard:     true,
		},
		{
			analyzer: logWithoutError(),
			code:     codeLogWithoutError,
			hard:     true,
		},
		{
			analyzer: emptyLookup(),
			code:     codeEmptyLookup,
			hard:     true,
		},
		{
			analyzer: bucketFile(),
			code:     codeBucketFile,
			hard:     true,
		},
		{
			analyzer: farFromType(),
			code:     codeFarFromType,
		},
		{
			analyzer: passThrough(),
			code:     codePassThrough,
			hard:     true,
		},
		{
			analyzer: bareSentinel(),
			code:     codeBareSentinel,
			hard:     true,
		},
	}
}

func behaviorRules() []rule {
	return []rule{
		{
			analyzer: decodeError(),
			code:     codeDecodeError,
		},
		{
			analyzer: queryWrites(),
			code:     codeQueryWrites,
			hard:     true,
		},
		{
			analyzer: embeddedField(),
			code:     codeEmbeddedField,
		},
		{
			analyzer: enumZero(),
			code:     codeEnumZero,
		},
		{
			analyzer: discardedResult(),
			code:     codeDiscardedResult,
		},
		{
			analyzer: repeatedLiteral(),
			code:     codeRepeatedLiteral,
		},
		{
			analyzer: defaultValue(),
			code:     codeDefaultValue,
		},
	}
}

func testRules() []rule {
	return []rule{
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
			analyzer: ticketInTestName(),
			code:     codeTicketInTestName,
		},
		{
			analyzer: bareIntegerKey(),
			code:     codeBareIntegerKey,
		},
		{
			analyzer: fileWithoutTest(),
			code:     codeNoTest,
			hard:     true,
		},
		{
			analyzer: unpairedTestFile(),
			code:     CodeUnpaired,
			hard:     true,
		},
		{
			analyzer: externalCallInTest(),
			code:     codeExternalCall,
			hard:     true,
		},
		{
			analyzer: productionConstant(),
			code:     codeProductionConstant,
		},
		{
			analyzer: oneElement(),
			code:     codeOneElement,
		},
		{
			analyzer: partialCompare(),
			code:     codePartialCompare,
			hard:     true,
		},
		{
			analyzer: testComment(),
			code:     codeTestComment,
			hard:     true,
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

func Codes() []string {
	rules := catalog()
	codes := make([]string, 0, len(rules))
	for _, r := range rules {
		codes = append(codes, r.code)
	}
	return codes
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
	inspectFiles(pass, visit, isTestFile)
}

func inspectSource(pass *analysis.Pass, visit func(ast.Node)) {
	inspectFiles(pass, visit, func(pass *analysis.Pass, file *ast.File) bool {
		return !isTestFile(pass, file)
	})
}

func inspectFiles(pass *analysis.Pass, visit func(ast.Node), wanted func(*analysis.Pass, *ast.File) bool) {
	for _, file := range pass.Files {
		if !wanted(pass, file) {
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
