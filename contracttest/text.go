//stability:spec v0.1

package contracttest

import (
	"go/ast"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
)

// TextOf finds the literal text in a module's source, by package directory:
// what errors.New gets, and the first literal that a call to one of the named
// functions or methods gets. It fails the test for a call whose text is built
// at run time, because that can't have a contract; use a template. A function
// that passes its own format parameter on is fine. It skips the directories in
// skip, relative to root.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
func TextOf(t *testing.T, root string, printers, skip []string) (text map[string][]string) {
	t.Helper()
	text = map[string][]string{}
	for _, dir := range goDirs(t, root) {
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			t.Fatal(err)
		}
		rel = filepath.ToSlash(rel)
		if slices.Contains(skip, rel) {
			continue
		}
		for path, file := range parseDir(t, dir) {
			ast.Inspect(file, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok || !prints(call, printers) {
					return true
				}
				found, ok := firstLiteral(call.Args)
				if !ok {
					t.Errorf("%s: a call prints text built at run time; use a template", path)
					return true
				}
				if found != "" && !slices.Contains(text[rel], found) {
					text[rel] = append(text[rel], found)
				}
				return true
			})
		}
	}
	return text
}

func prints(call *ast.CallExpr, printers []string) bool {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		return slices.Contains(printers, fun.Name)
	case *ast.SelectorExpr:
		pkg, ok := fun.X.(*ast.Ident)
		if ok && pkg.Name == "errors" {
			return fun.Sel.Name == "New"
		}
		return slices.Contains(printers, fun.Sel.Name)
	}
	return false
}

// firstLiteral returns the first argument that is a literal text, or "" and
// true for a call that passes on a parameter named format.
func firstLiteral(args []ast.Expr) (text string, ok bool) {
	for _, arg := range args {
		text, ok = literal(arg)
		if ok && text != "" {
			return text, true
		}
		ident, isIdent := arg.(*ast.Ident)
		if isIdent && ident.Name == "format" {
			return "", true
		}
	}
	return "", false
}

// literal evaluates literals and sums of them.
func literal(expr ast.Expr) (text string, ok bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		text, err := strconv.Unquote(e.Value)
		return text, err == nil
	case *ast.BinaryExpr:
		x, okX := literal(e.X)
		y, okY := literal(e.Y)
		return x + y, okX && okY
	}
	return "", false
}
