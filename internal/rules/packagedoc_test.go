package rules

import (
	"testing"
)

func TestPackageDoc_ShouldFlagOnlyAPackageDocComment(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
	}{
		{
			name: "should report a doc comment that starts with Package",
			files: map[string]string{
				sourceFile: `// Package sample does things. // want "package doc comment"
package sample
`,
			},
		},
		{
			name: "should accept a package without one, another kind of doc comment and a test file",
			files: map[string]string{
				sourceFile: `// Helper does things.
package sample
`,
				"plain.go": emptyPackage,
				testFile: `// Package sample tests things.
package sample
`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runAnalyzer(t, packageDoc(), tt.files)
		})
	}
}
