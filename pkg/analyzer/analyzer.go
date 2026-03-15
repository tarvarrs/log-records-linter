package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
	Name:     "loglint",
	Doc:      "Проверяет лог-записи в коде на соответствие установленным правилам",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	i := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	i.Preorder(nodeFilter, func(node ast.Node) {
		call := node.(*ast.CallExpr)

		msgArg, msgIndex := extractLogMessageArg(pass, call)
		if msgArg == nil {
			return
		}

		if checkConcatenationAndArgs(pass, call, msgArg, msgIndex) {
			return
		}

		if msg, ok := stringConstantValue(pass, msgArg); ok {
			checkRules(pass, msgArg, msg)
		}
	})

	return nil, nil
}

func extractLogMessageArg(pass *analysis.Pass, call *ast.CallExpr) (ast.Expr, int) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return nil, 0
	}

	obj := pass.TypesInfo.Uses[sel.Sel]
	if obj == nil {
		return nil, 0
	}

	fn, ok := obj.(*types.Func)
	if !ok {
		return nil, 0
	}

	pkg := fn.Pkg()
	if pkg == nil {
		return nil, 0
	}

	pkgPath := pkg.Path()
	isSlog := pkgPath == "log/slog" || pkgPath == "log"
	isZap := pkgPath == "go.uber.org/zap"

	if !isSlog && !isZap {
		return nil, 0
	}

	fnName := fn.Name()
	msgIndex := 0

	if isSlog && strings.HasSuffix(fnName, "Context") {
		msgIndex = 1
	}

	if len(call.Args) > msgIndex {
		return call.Args[msgIndex], msgIndex
	}

	return nil, 0
}

func stringConstantValue(pass *analysis.Pass, expr ast.Expr) (string, bool) {
	tv, ok := pass.TypesInfo.Types[expr]
	if !ok || tv.Value == nil {
		return "", false
	}
	
	if tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value), true
	}
	return "", false
}

func checkRules(pass *analysis.Pass, expr ast.Expr, msg string) {
	if len(msg) == 0 {
		return
	}

	runes := []rune(msg)

	firstRune := runes[0]
	if unicode.IsLetter(firstRune) && !unicode.IsLower(firstRune) {
		pass.Reportf(expr.Pos(), "log message does not meet the standards")
	}

	hasInvalidChars := false
	for _, r := range runes {
		if r == 32 {
			continue
		}
		if r >= 48 && r <= 57 {
			continue
		}
		if (r >= 65 && r <= 90) || (r >= 97 && r <= 122) {
			continue
		}
		hasInvalidChars = true
		break
	}
	if hasInvalidChars {
		pass.Reportf(expr.Pos(), "log message does not meet the standards")
	}
}

func checkConcatenationAndArgs(pass *analysis.Pass, call *ast.CallExpr, msgArg ast.Expr, msgIndex int) bool {
	if binExpr, ok := msgArg.(*ast.BinaryExpr); ok && binExpr.Op == token.ADD {
		pass.Reportf(msgArg.Pos(), "log message does not meet the standards")
		return true
	}

	if len(call.Args) > msgIndex+1 {
		pass.Reportf(call.Pos(), "log message does not meet the standards")
		return true
	}

	return false
}
