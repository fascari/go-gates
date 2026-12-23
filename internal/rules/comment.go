package rules

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	codeNoReason    = "S45"
	codeLongComment = "S46"
	codeTestComment = "S47"

	noReasonName      = "commentwithoutreason"
	docsRequiredFlag  = "docsrequired"
	docsRequiredUsage = "accept a one-line doc comment on an exported declaration"

	maxCommentLines = 2
)

var (
	reasonWord     = regexp.MustCompile(`(?i)\b(because|so|otherwise|unless|until)\b`)
	postponedWork  = regexp.MustCompile(`^(//|/\*)\s*(TODO|FIXME)\b`)
	toolAnnotation = regexp.MustCompile(`^//\s*@[A-Za-z]`)
	licenseNotice  = regexp.MustCompile(`\b(Copyright|SPDX-License-Identifier)\b`)
	exampleOutput  = regexp.MustCompile(`(?i)^(//|/\*)\s*(unordered )?output:`)
	directives     = []*regexp.Regexp{
		regexp.MustCompile(`^//[a-z0-9]+:[a-z0-9]`),
		regexp.MustCompile(`^(//|/\*)line .*:\d+`),
		regexp.MustCompile(`^//(export|extern) \S`),
		regexp.MustCompile(`^//(nolint\b|\s*nolint:|\s*#nosec\b|\s*\+build\s)`),
	}
)

type (
	comment struct {
		group *ast.CommentGroup
		start token.Pos
		text  string
		lines int
		nth   int
	}
)

func commentWithoutReason() *analysis.Analyzer {
	analyzer := &analysis.Analyzer{
		Name: noReasonName,
		Doc:  "reports a comment that gives no reason",
	}
	areDocsRequired := analyzer.Flags.Bool(docsRequiredFlag, false, docsRequiredUsage)
	analyzer.Run = func(pass *analysis.Pass) (any, error) {
		for _, file := range pass.Files {
			required := map[*ast.CommentGroup]bool{}
			if *areDocsRequired {
				required = exportedDocs(file)
			}
			for _, c := range violationsOf(pass, file, codeNoReason) {
				if !required[c.group] || c.lines > 1 {
					reportComment(pass, c, codeNoReason)
				}
			}
		}
		return nil, nil
	}
	return analyzer
}

func DocCommentsArguments(areRequired bool) []string {
	return []string{fmt.Sprintf("-%s.%s=%t", noReasonName, docsRequiredFlag, areRequired)}
}

func longComment() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "longcomment",
		Doc:  "reports a comment longer than two lines",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				for _, c := range violationsOf(pass, file, codeLongComment) {
					reportComment(pass, c, codeLongComment)
				}
			}
			return nil, nil
		},
	}
}

func testComment() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "testcomment",
		Doc:  "reports a comment in a test file",
		Run: func(pass *analysis.Pass) (any, error) {
			for _, file := range pass.Files {
				for _, c := range violationsOf(pass, file, codeTestComment) {
					reportComment(pass, c, codeTestComment)
				}
			}
			return nil, nil
		},
	}
}

func violationsOf(pass *analysis.Pass, file *ast.File, code string) []comment {
	isTest := isTestFile(pass, file)
	accepted := acceptedComments(file, isTest)
	return slices.DeleteFunc(commentsOf(file, isTest), func(c comment) bool {
		return accepted[c.group] || c.violates(isTest) != code
	})
}

func reportComment(pass *analysis.Pass, c comment, code string) {
	messages := map[string]string{
		codeNoReason:    "comment gives no reason; delete it, or state the reason the code cannot show",
		codeLongComment: "comment longer than two lines; keep only the reason the code cannot show",
		codeTestComment: "comment in a test; delete it, and let the test name and the code say it",
	}
	pass.Report(related(diagnosticAt(c.start, code, messages[code]), c.group, c.identity()))
}

func commentsOf(file *ast.File, isTest bool) []comment {
	seen := map[string]int{}
	var found []comment
	for _, group := range file.Comments {
		written := proseOf(group, isTest)
		if len(written) == 0 {
			continue
		}
		texts := make([]string, 0, len(written))
		for _, line := range written {
			texts = append(texts, line.Text)
		}
		text := strings.Join(texts, "\n")
		seen[text]++
		found = append(found, comment{
			group: group,
			start: written[0].Pos(),
			text:  text,
			lines: strings.Count(text, "\n") + 1,
			nth:   seen[text],
		})
	}
	return found
}

func proseOf(group *ast.CommentGroup, isTest bool) []*ast.Comment {
	isForTools := func(line *ast.Comment) bool {
		return isDirective(line) || (!isTest && toolAnnotation.MatchString(line.Text))
	}
	var prose []*ast.Comment
	isAfterTools := true
	for _, line := range group.List {
		switch {
		case isForTools(line):
			prose = withoutEmptyEnd(prose)
			isAfterTools = true
		case line.Text != "//" || !isAfterTools:
			prose = append(prose, line)
			isAfterTools = false
		default:
		}
	}
	return withoutEmptyEnd(prose)
}

// gofmt puts an empty line before a directive, so that line is not the text of the author.
func withoutEmptyEnd(lines []*ast.Comment) []*ast.Comment {
	for len(lines) > 0 && lines[len(lines)-1].Text == "//" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

func isDirective(line *ast.Comment) bool {
	return slices.ContainsFunc(directives, func(form *regexp.Regexp) bool {
		return form.MatchString(line.Text)
	})
}

// identity counts equal comments, so a second copy is new and one that only moved is not.
func (c comment) identity() string {
	return fmt.Sprintf("%d %s", c.nth, c.text)
}

func (c comment) violates(isTest bool) string {
	isPostponed := postponedWork.MatchString(c.text)
	switch {
	case isTest && !isPostponed:
		return codeTestComment
	case c.lines > maxCommentLines:
		return codeLongComment
	case !isPostponed && !reasonWord.MatchString(c.text):
		return codeNoReason
	default:
		return ""
	}
}

func acceptedComments(file *ast.File, isTest bool) map[*ast.CommentGroup]bool {
	accepted := map[*ast.CommentGroup]bool{
		file.Doc: !isTest,
	}
	if !isTest {
		accepted[licenseOf(file)] = true
	}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.GenDecl:
			acceptImportComments(accepted, decl)
		case *ast.FuncDecl:
			if isTest && decl.Body != nil && strings.HasPrefix(decl.Name.Name, "Example") {
				accepted[outputOf(file, decl.Body)] = true
			}
		default:
		}
	}
	return accepted
}

func licenseOf(file *ast.File) *ast.CommentGroup {
	for _, group := range file.Comments {
		if group == file.Doc || group.Pos() > file.Package {
			return nil
		}
		if len(proseOf(group, false)) == 0 {
			continue
		}
		isLicense := slices.ContainsFunc(group.List, func(line *ast.Comment) bool {
			return licenseNotice.MatchString(line.Text)
		})
		if isLicense {
			return group
		}
		return nil
	}
	return nil
}

func acceptImportComments(accepted map[*ast.CommentGroup]bool, decl *ast.GenDecl) {
	for _, spec := range decl.Specs {
		imported, ok := spec.(*ast.ImportSpec)
		if !ok {
			return
		}
		isBlank := imported.Name != nil && imported.Name.Name == "_"
		if !isBlank && imported.Path.Value != `"C"` {
			continue
		}
		accepted[imported.Doc] = true
		accepted[imported.Comment] = true
		if len(decl.Specs) == 1 {
			accepted[decl.Doc] = true
		}
	}
}

func outputOf(file *ast.File, body *ast.BlockStmt) *ast.CommentGroup {
	var last *ast.CommentGroup
	for _, group := range file.Comments {
		if group.Pos() > body.Lbrace && group.End() <= body.Rbrace {
			last = group
		}
	}
	if last == nil || !exampleOutput.MatchString(last.List[0].Text) {
		return nil
	}
	return last
}

func exportedDocs(file *ast.File) map[*ast.CommentGroup]bool {
	docs := map[*ast.CommentGroup]bool{}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			docs[decl.Doc] = decl.Name.IsExported() && hasExportedReceiver(decl)
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				addSpecDocs(docs, decl, spec)
			}
		default:
		}
	}
	return docs
}

func addSpecDocs(docs map[*ast.CommentGroup]bool, decl *ast.GenDecl, spec ast.Spec) {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		if spec.Name.IsExported() {
			docs[spec.Doc], docs[decl.Doc] = true, true
		}
	case *ast.ValueSpec:
		if slices.ContainsFunc(spec.Names, (*ast.Ident).IsExported) {
			docs[spec.Doc], docs[decl.Doc] = true, true
		}
	default:
	}
}

func hasExportedReceiver(fn *ast.FuncDecl) bool {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return true
	}
	receiver := fn.Recv.List[0].Type
	for {
		switch part := receiver.(type) {
		case *ast.StarExpr:
			receiver = part.X
		case *ast.ParenExpr:
			receiver = part.X
		case *ast.IndexExpr:
			receiver = part.X
		case *ast.IndexListExpr:
			receiver = part.X
		case *ast.Ident:
			return part.IsExported()
		default:
			return false
		}
	}
}
