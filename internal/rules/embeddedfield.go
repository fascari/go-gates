package rules

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
)

const (
	codeEmbeddedField = "S39"
)

func embeddedField() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "embeddedfield",
		Doc:  "reports an exported struct that embeds a type",
		Run: func(pass *analysis.Pass) (any, error) {
			inspectSource(pass, func(n ast.Node) {
				spec, ok := n.(*ast.TypeSpec)
				if !ok || !spec.Name.IsExported() {
					return
				}
				declared, ok := spec.Type.(*ast.StructType)
				if !ok {
					return
				}
				for _, field := range declared.Fields.List {
					if len(field.Names) == 0 {
						pass.Report(diagnostic(field, codeEmbeddedField,
							fmt.Sprintf("%s embeds a type and exports all its methods; use a named field", spec.Name.Name)))
					}
				}
			})
			return nil, nil
		},
	}
}
