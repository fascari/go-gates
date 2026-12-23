package rules

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"golang.org/x/tools/go/analysis/analysistest"
)

func TestCommentWithoutReason_ShouldReportACommentThatStatesNone(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), commentWithoutReason(),
		"commentwithoutreason/optional", "commentwithoutreason/annotation")
}

func TestComments_ShouldAcceptOnlyALicenseAtTheTopOfTheFile(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), commentWithoutReason(), "licenseheader/accepted")
	analysistest.Run(t, analysistest.TestData(), longComment(), "licenseheader/accepted", "licenseheader/reported")
}

func TestLongComment_ShouldCountOnlyTheProseBetweenAnnotations(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), longComment(), "longcomment/annotation")
}

func TestAcceptedComments_ShouldAcceptTheCodeOfACgoPreamble(t *testing.T) {
	path := filepath.Join(analysistest.TestData(), "src", "commentwithoutreason", "cgo", "loan.go")
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments|parser.SkipObjectResolution)
	require.NoError(t, err)

	found := commentsOf(file, false)

	require.Len(t, found, 1)
	require.True(t, acceptedComments(file, false)[found[0].group])
}

func TestCommentWithoutReason_ShouldAcceptTheDocsTheLinterOfTheProjectRequires(t *testing.T) {
	analyzer := commentWithoutReason()
	require.NoError(t, analyzer.Flags.Set(docsRequiredFlag, "true"))

	analysistest.Run(t, analysistest.TestData(), analyzer, "commentwithoutreason/required")
}

func TestLongComment_ShouldReportMoreThanTwoLines(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), longComment(), "longcomment")
}

func TestTestComment_ShouldReportEveryCommentOfATestFile(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), testComment(), "testcomment")
}
