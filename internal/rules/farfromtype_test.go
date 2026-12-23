package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestFarFromType_ShouldReportEachTypeOncePerFile(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), farFromType(), "farfromtype")
}
