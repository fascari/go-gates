package rules

import (
	"go/ast"
	"go/build/constraint"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeNoTest   = "S26"
	CodeUnpaired = "S27"

	testSuffix = "_test.go"
)

var (
	testFunc = regexp.MustCompile(`^(Test|Benchmark|Fuzz|Example)`)
)

func fileWithoutTest() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "filewithouttest",
		Doc:  "reports a test file that holds no test",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if isTestFile(pass, file) && !slices.ContainsFunc(file.Decls, isTest) {
					pass.Report(diagnostic(file, codeNoTest,
						"test file with no test; move its helpers to the test file that uses them, or to a <pkg>test package"))
				}
			}
			return nil, nil
		},
	}
}

func unpairedTestFile() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "unpairedtestfile",
		Doc:  "reports a test file that matches no source file of its directory",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if !isTestFile(pass, file) || hasBuildConstraint(file) {
					continue
				}
				path := pass.Fset.File(file.Pos()).Name()
				siblings, err := namesIn(filepath.Dir(path))
				if err != nil {
					return nil, err
				}
				if isUnpaired(path, siblings) {
					pass.Report(diagnostic(file, CodeUnpaired,
						"test file with no source file of the same name; name it after the file it tests"))
				}
			}
			return nil, nil
		},
	}
}

func isTest(decl ast.Decl) bool {
	fn, ok := decl.(*ast.FuncDecl)
	return ok && testFunc.MatchString(fn.Name.Name)
}

func namesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, err
}

func isUnpaired(path string, siblings []string) bool {
	subject := strings.TrimSuffix(filepath.Base(path), testSuffix)
	if subject == "example" {
		return false
	}
	hasSource := false
	for _, name := range siblings {
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, testSuffix) {
			continue
		}
		hasSource = true
		if withoutPlatform(strings.TrimSuffix(name, ".go")) == withoutPlatform(subject) {
			return false
		}
	}
	return hasSource
}

// A tagged test file cannot take the name of its source file when the default suite already uses it.
func hasBuildConstraint(file *ast.File) bool {
	for _, group := range file.Comments {
		if group.Pos() > file.Package {
			break
		}
		isConstraint := func(comment *ast.Comment) bool {
			return constraint.IsGoBuild(comment.Text)
		}
		if slices.ContainsFunc(group.List, isConstraint) {
			return true
		}
	}
	return false
}
