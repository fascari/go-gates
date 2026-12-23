package testloss

import (
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"regexp"
	"slices"
)

var (
	testName = regexp.MustCompile(`^(Test|Fuzz|Example)($|[^a-z])`)
)

type (
	function struct {
		file   string
		name   string
		isTest bool
		tokens map[string]int
		skips  []skip
	}

	skip struct {
		line      int
		isGuarded bool
	}
)

func functionsOf(name, text string) ([]function, error) {
	if text == "" {
		return nil, nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, name, text, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var found []function
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		body := text[fset.Position(fn.Body.Pos()).Offset:fset.Position(fn.Body.End()).Offset]
		found = append(found, function{
			file:   name,
			name:   receiverOf(fn) + fn.Name.Name,
			isTest: testName.MatchString(fn.Name.Name),
			tokens: tokensOf(body),
			skips:  skipsOf(fset, fn),
		})
	}
	return found, nil
}

func receiverOf(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return ""
	}
	receiver := fn.Recv.List[0].Type
	if pointer, ok := receiver.(*ast.StarExpr); ok {
		receiver = pointer.X
	}
	name, ok := receiver.(*ast.Ident)
	if !ok {
		return ""
	}
	return name.Name + "."
}

func tokensOf(body string) map[string]int {
	fset := token.NewFileSet()
	var s scanner.Scanner
	s.Init(fset.AddFile("", fset.Base(), len(body)), []byte(body), nil, 0)
	counts := map[string]int{}
	for {
		_, tok, literal := s.Scan()
		if tok == token.EOF {
			return counts
		}
		if tok.IsLiteral() {
			counts[literal]++
		}
	}
}

// similarity is the share of names and literals two bodies have in common, from 0 to 1.
func similarity(a, b map[string]int) float64 {
	common, total := 0, 0
	for word, count := range a {
		common += min(count, b[word])
		total += count
	}
	for _, count := range b {
		total += count
	}
	if total == 0 {
		return 1
	}
	return 2 * float64(common) / float64(total)
}

func skipsOf(fset *token.FileSet, fn *ast.FuncDecl) []skip {
	var found []skip
	guards := map[ast.Node]bool{}
	handles := testHandles(fn)
	ast.Inspect(fn, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt:
			guards[node.Body] = true
			guards[node.Else] = true
		case *ast.CaseClause:
			guards[node] = true
		case *ast.CallExpr:
			if isSkip(node, handles) {
				found = append(found, skip{
					line:      fset.Position(node.Pos()).Line,
					isGuarded: isInside(guards, node),
				})
			}
		default:
		}
		return true
	})
	return found
}

func isInside(outer map[ast.Node]bool, node ast.Node) bool {
	for candidate := range outer {
		if candidate != nil && candidate.Pos() <= node.Pos() && node.End() <= candidate.End() {
			return true
		}
	}
	return false
}

// testHandles names the parameters that hold a test, because other types have a Skip method too.
func testHandles(fn *ast.FuncDecl) []string {
	var names []string
	ast.Inspect(fn, func(n ast.Node) bool {
		field, ok := n.(*ast.Field)
		if !ok || !isTestingType(field.Type) {
			return true
		}
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
		return true
	})
	return names
}

func isTestingType(expr ast.Expr) bool {
	if pointer, ok := expr.(*ast.StarExpr); ok {
		expr = pointer.X
	}
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := selector.X.(*ast.Ident)
	return ok && pkg.Name == "testing" && slices.Contains([]string{"T", "B", "F", "TB"}, selector.Sel.Name)
}

func isSkip(call *ast.CallExpr, handles []string) bool {
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !slices.Contains([]string{"Skip", "Skipf", "SkipNow"}, method.Sel.Name) {
		return false
	}
	switch target := method.X.(type) {
	case *ast.Ident:
		return slices.Contains(handles, target.Name)
	case *ast.CallExpr:
		getter, isGetter := target.Fun.(*ast.SelectorExpr)
		return isGetter && getter.Sel.Name == "T" && len(target.Args) == 0
	default:
		return false
	}
}
