package rules

import (
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeFileName     = "S1"
	codeTestFileName = "S2"
)

type (
	fileRule struct {
		code      string
		message   string
		forbidden func(base string) bool
	}
)

func FileName() *analysis.Analyzer {
	return fileAnalyzer("filename", "reports a file name with an underscore other than the _test.go suffix", fileRule{
		code:      codeFileName,
		message:   "file name has an underscore; concatenate words",
		forbidden: hasUnderscore,
	})
}

func TestFileName() *analysis.Analyzer {
	return fileAnalyzer("testfilename", "reports export_test.go and _internal_test.go files", fileRule{
		code:      codeTestFileName,
		message:   "forbidden test file name; test whitebox in the same package instead",
		forbidden: isForbiddenTestName,
	})
}

func fileAnalyzer(name, doc string, rule fileRule) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: name,
		Doc:  doc,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				tokenFile := pass.Fset.File(file.Pos())
				if rule.forbidden(filepath.Base(tokenFile.Name())) {
					pass.Report(diagnosticAt(tokenFile.Pos(0), rule.code, rule.message))
				}
			}
			return nil, nil
		},
	}
}

func hasUnderscore(base string) bool {
	name := strings.TrimSuffix(strings.TrimSuffix(base, ".go"), "_test")
	return strings.Contains(name, "_")
}

func isForbiddenTestName(base string) bool {
	return base == "export_test.go" || strings.HasSuffix(base, "_internal_test.go")
}
