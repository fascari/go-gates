package rules

import (
	"go/build"
	"io"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeFileName     = "S1"
	codeTestFileName = "S2"

	maxPlatformSuffixes = 2
)

type (
	fileRule struct {
		code      string
		message   string
		forbidden func(path string) bool
	}
)

func fileName() *analysis.Analyzer {
	return fileAnalyzer("filename", "reports a file name with an underscore other than the _test.go suffix", fileRule{
		code:      codeFileName,
		message:   "file name has an underscore; concatenate words",
		forbidden: hasUnderscore,
	})
}

func testFileName() *analysis.Analyzer {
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
				if rule.forbidden(tokenFile.Name()) {
					pass.Report(diagnosticAt(tokenFile.Pos(0), rule.code, rule.message))
				}
			}
			return nil, nil
		},
	}
}

func hasUnderscore(path string) bool {
	name := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".go"), "_test")
	return strings.Contains(withoutPlatform(name), "_")
}

func withoutPlatform(name string) string {
	for range maxPlatformSuffixes {
		cut := strings.LastIndex(name, "_")
		if cut < 0 || !isPlatform(name[cut+1:]) {
			break
		}
		name = name[:cut]
	}
	return name
}

// go/build owns the lists of known systems and architectures, and it keeps them private.
// A name that carries one of them stops matching a context built for a system that does not exist.
func isPlatform(word string) bool {
	unknown := build.Context{
		GOOS:   "nosuchos",
		GOARCH: "nosucharch",
		OpenFile: func(string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("package p\n")), nil
		},
	}
	matches, err := unknown.MatchFile("", "x_"+word+".go")
	return err == nil && !matches
}

func isForbiddenTestName(path string) bool {
	base := filepath.Base(path)
	return base == "export_test.go" || strings.HasSuffix(base, "_internal_test.go")
}
