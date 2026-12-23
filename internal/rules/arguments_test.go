package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTooManyArguments_ShouldCountEveryParameterButTheContext(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tooManyArguments(), "toomanyarguments/counted")
}

func TestTooManyArguments_ShouldAcceptAMethodAnImportedInterfaceRequires(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), tooManyArguments(), "toomanyarguments/required")
}
