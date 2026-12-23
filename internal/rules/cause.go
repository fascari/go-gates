package rules

import (
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	CauseRemoval = "removal"

	causeEdit = "edit"
)

type (
	Violation struct {
		Code   string
		Detail string
	}

	FileVersion struct {
		Name     string
		Text     string
		Siblings []string
	}
)

func causedBy(found analysis.Diagnostic, nodes ...ast.Node) analysis.Diagnostic {
	for _, node := range nodes {
		found = related(found, node, causeEdit)
	}
	return found
}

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

func IsFileRule(code string) bool {
	return slices.Contains([]string{codeFileName, codeTestFileName, codeBucketFile, codeNoTest, CodeUnpaired}, code)
}

// HasLineCause is false for a rule that no line of the file explains, so only its earlier version can.
func HasLineCause(code string) bool {
	return !IsFileRule(code) && !isCommentRule(code) && code != codeDomainImport
}

func isCommentRule(code string) bool {
	return slices.Contains([]string{codeNoReason, codeLongComment, codeTestComment}, code)
}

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
	case codeNoReason, codeLongComment, codeTestComment:
		return slices.ContainsFunc(commentsOf(file, strings.HasSuffix(before.Name, testSuffix)), func(c comment) bool {
			return c.identity() == v.Detail
		})
	case codeExternalCall:
		return !hasBuildConstraint(file)
	default:
		return true
	}
}
