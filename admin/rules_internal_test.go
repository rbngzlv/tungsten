package admin

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// What only a program can get wrong, by sending a value of another shape:
// the form never does, so "This value is not valid." is enough.
var shapeRules = []string{"boolean", "repeater", "string"}

// Every rule the server can answer a form with has a sentence in every
// language. A rule without one reads "This value is not valid.", and the
// languages, compared with each other, all lacked it.
func TestEveryRuleHasItsSentence(t *testing.T) {
	rules := sentRules(t)
	if len(rules) < 30 || rules["min_items"] == "" || rules["max_length"] == "" || rules["unique"] == "" {
		t.Fatalf("the rules found in the code: %v", rules)
	}
	locales, err := filepath.Glob("ui/src/locales/*.ts")
	if err != nil || len(locales) < 7 {
		t.Fatalf("locales: %v %v", locales, err)
	}
	for _, file := range locales {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for rule, at := range rules {
			if !strings.Contains(string(text), "case '"+rule+"':") {
				t.Errorf("%s has no sentence for %q, sent at %s", file, rule, at)
			}
		}
	}
}

// sentRules are the rules named in the package's code, with where: the ones
// given to fieldErrors.add and to an importError, and the ones a function
// answers beside a value, "" for none.
func sentRules(t *testing.T) map[string]string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	rules, set := map[string]string{}, token.NewFileSet()
	found := func(e ast.Expr) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return
		}
		rule, _ := strconv.Unquote(lit.Value)
		for _, shape := range shapeRules {
			if rule == shape {
				return
			}
		}
		if rule != "" {
			rules[rule] = set.Position(lit.Pos()).String()
		}
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				if sel, ok := n.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "add" && len(n.Args) == 3 {
					found(n.Args[1])
				}
			case *ast.CompositeLit:
				if of, ok := n.Type.(*ast.Ident); ok && of.Name == "importError" && len(n.Elts) == 4 {
					found(n.Elts[2])
				}
			case *ast.FuncType:
				return true
			case *ast.FuncDecl:
				answered(n.Type, n.Body, found)
			case *ast.FuncLit:
				answered(n.Type, n.Body, found)
			}
			return true
		})
	}
	return rules
}

// answered passes on the strings a function of type (any, string), such as
// a field's reader, or (string, any) answers in the string's place.
func answered(of *ast.FuncType, body *ast.BlockStmt, found func(ast.Expr)) {
	if body == nil || of.Results == nil || len(of.Results.List) != 2 {
		return
	}
	at := -1
	first, _ := of.Results.List[0].Type.(*ast.Ident)
	second, _ := of.Results.List[1].Type.(*ast.Ident)
	switch {
	case first == nil || second == nil:
	case first.Name == "any" && second.Name == "string":
		at = 1
	case first.Name == "string" && second.Name == "any":
		at = 0
	}
	if at < 0 {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if _, inner := n.(*ast.FuncLit); inner {
			return false
		}
		if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) == 2 {
			found(ret.Results[at])
		}
		return true
	})
}
