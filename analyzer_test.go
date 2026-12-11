package structlines_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/rizkyekoputra/structlines"
)

func TestAnalyzer(t *testing.T) {
	analysistest.RunWithSuggestedFixes(t, analysistest.TestData(), structlines.Analyzer, "a")
}
