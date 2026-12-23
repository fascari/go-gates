package rules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
)

const (
	// CauseRemoval marks lines that cause a finding only when the change removes or rewrites some of them.
	CauseRemoval = "removal"

	causeEdit = "edit"
)

type (
	// Violation is what a gate knows about a finding when it asks whether the change made it.
	Violation struct {
		Code   string
		Detail string
	}

	// FileVersion is a file as it was before the change, with the names of the files next to it.
	FileVersion struct {
		Name     string
		Text     string
		Siblings []string
	}
)

// causedBy names the code that makes a finding, for a rule that would hold with its reported line untouched.
func causedBy(found analysis.Diagnostic, nodes ...ast.Node) analysis.Diagnostic {
	for _, node := range nodes {
		found = related(found, node, causeEdit)
	}
	return found
}

// causedByRemovalIn is for code whose absence makes a finding, such as the read of an error.
func causedByRemovalIn(found analysis.Diagnostic, node ast.Node) analysis.Diagnostic {
	return related(found, node, CauseRemoval)
}

func related(found analysis.Diagnostic, node ast.Node, cause string) analysis.Diagnostic {
	found.Related = append(found.Related, analysis.RelatedInformation{
		Pos:     node.Pos(),
		End:     node.End(),
		Message: cause,
	})
	return found
}

func span(from, to token.Pos) ast.Node {
	return &ast.BadStmt{
		From: from,
		To:   to,
	}
}

// IsFileRule tells the rules about a name, which hold again whenever the file gets another one.
func IsFileRule(code string) bool {
	return slices.Contains([]string{codeFileName, codeTestFileName, codeBucketFile, codeNoTest, CodeUnpaired}, code)
}

// HasLineCause is false for a rule that no line of the file explains, so only its earlier version can.
func HasLineCause(code string) bool {
	return !IsFileRule(code) && code != codeDomainImport
}

// HeldIn tells whether the file broke the rule before the change, as far as the whole file decides it.
func (v Violation) HeldIn(before FileVersion) bool {
	mode := parser.ParseComments | parser.SkipObjectResolution
	file, err := parser.ParseFile(token.NewFileSet(), before.Name, before.Text, mode)
	if err != nil {
		return false
	}
	switch v.Code {
	case codeNoTest:
		return !slices.ContainsFunc(file.Decls, isTest)
	case CodeUnpaired:
		return !hasBuildConstraint(file) && isUnpaired(before.Name, before.Siblings)
	case codeDomainImport:
		return slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
			return spec.Path.Value == v.Detail
		})
	case codeExternalCall:
		return !hasBuildConstraint(file)
	default:
		return true
	}
}
