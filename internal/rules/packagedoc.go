package rules

import (
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codePackageDoc    = "S11"
	messagePackageDoc = "package doc comment; the package name is the documentation"
)

func PackageDoc() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "packagedoc",
		Doc:  "reports a package doc comment, since the package name is the documentation",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				if file.Doc == nil || isTestFile(pass, file) {
					continue
				}
				if strings.HasPrefix(file.Doc.Text(), "Package ") {
					pass.Report(diagnostic(file.Doc, codePackageDoc, messagePackageDoc))
				}
			}
			return nil, nil
		},
	}
}
