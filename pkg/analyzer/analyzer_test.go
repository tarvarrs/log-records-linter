package analyzer_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
	"github.com/tarvarrs/log-records-linter/pkg/analyzer"
)

func TestAllRules(t *testing.T) {
	testdata := analysistest.TestData()

	analysistest.Run(t, testdata, analyzer.Analyzer, "a")
}
