package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestFileWithoutTest_ShouldReportATestFileThatHoldsOnlyHelpers(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), fileWithoutTest(), "filewithouttest")
}

func TestUnpairedTestFile_ShouldReportATestFileNamedAfterNoSource(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unpairedTestFile(), "unpairedtestfile/unpaired")
}

func TestUnpairedTestFile_ShouldAcceptAPackageOfTestsOnly(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), unpairedTestFile(), "unpairedtestfile/testsonly")
}
