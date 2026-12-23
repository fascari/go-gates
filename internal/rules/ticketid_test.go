package rules

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

func TestTicketInTestName_ShouldReportTicketIDsInTestNames(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), ticketInTestName(), "ticketintestname")
}
