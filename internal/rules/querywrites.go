package rules

import (
	"fmt"
	"go/ast"
	"go/constant"
	"regexp"

	"golang.org/x/tools/go/analysis"
)

const (
	codeQueryWrites = "S36"
)

var (
	queryName = regexp.MustCompile(`^([Ff]ind|[Gg]et|[Ll]ist|[Ll]oad|[Rr]ead|[Ll]ookup|[Ff]etch|[Nn]ext|[Cc]urrent|` +
		`[Cc]ount|[Ii]s|[Hh]as|[Cc]an|[Ee]xists|[Ss]earch|[Ss]elect)([A-Z]|$)`)
	writeStatement = regexp.MustCompile(`(?i)^\s*(insert|update|delete|replace|merge|truncate|drop|alter|create)\s`)
	sqlMethod      = regexp.MustCompile(`^(Must)?(Exec|Query|QueryRow|NamedExec|NamedQuery|Get|Select|Raw)(x|Context|xContext)?$`)
	gormWrite      = regexp.MustCompile(`^\(\*gorm\.io/gorm\.DB\)\.` +
		`(Create|CreateInBatches|Save|Updates?|UpdateColumns?|Delete|FirstOrCreate)$`)
)

func queryWrites() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "querywrites",
		Doc:  "reports a function named like a query that writes to a database",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				fn, ok := n.(*ast.FuncDecl)
				if !ok || fn.Body == nil || !queryName.MatchString(fn.Name.Name) {
					return
				}
				if write := databaseWrite(pass, fn.Body); write != nil {
					found := diagnostic(fn, codeQueryWrites,
						fmt.Sprintf("%s reads as a query and writes; name what it does, such as Reserve or Mark", fn.Name.Name))
					pass.Report(causedBy(found, fn.Name, write))
				}
			})
			return nil, nil
		},
	}
}

func databaseWrite(pass *analysis.Pass, body *ast.BlockStmt) *ast.CallExpr {
	var found *ast.CallExpr
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && found == nil && isDatabaseWrite(pass, call) {
			found = call
		}
		return found == nil
	})
	return found
}

func isDatabaseWrite(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn := calledFunc(pass, call)
	if fn == nil {
		return false
	}
	if gormWrite.MatchString(fn.FullName()) {
		return true
	}
	if !sqlMethod.MatchString(fn.Name()) {
		return false
	}
	for _, arg := range call.Args {
		value := pass.TypesInfo.Types[arg].Value
		if value != nil && value.Kind() == constant.String && writeStatement.MatchString(constant.StringVal(value)) {
			return true
		}
	}
	return false
}
