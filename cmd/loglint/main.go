// package loglint
package main

import (
	"golang.org/x/tools/go/analysis/singlechecker"
	"github.com/tarvarrs/log-records-linter/pkg/analyzer"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
