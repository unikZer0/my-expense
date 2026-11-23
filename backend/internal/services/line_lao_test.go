package services

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestLaoBotTranslationsCoverAllLocalizedReplies(t *testing.T) {
	for _, file := range []string{"line_worker.go", "line_saved.go", "line_income.go"} {
		source, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(source, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := call.Fun.(*ast.Ident)
			if !ok || name.Name != "lineText" || len(call.Args) < 1 {
				return true
			}
			literal, ok := call.Args[0].(*ast.BasicLit)
			if !ok {
				return true
			}
			en, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			translated := lineText(en, "Thai", "lo")
			if translated == en || !strings.ContainsAny(translated, "ກຂຄງຈສຊຍດຕຖທນບປຜຝພຟມຢຣລວຫອຮ") {
				t.Errorf("missing Lao bot reply: %q", en)
			}
			return true
		})
	}
	if lineText("Saved:\n", "Thai", "en") != "Saved:\n" || lineText("Saved:\n", "Thai", "th") != "Thai" {
		t.Fatal("existing languages changed")
	}
}
