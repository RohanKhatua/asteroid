package inspect

import (
	"encoding/json"
	"testing"
)

func TestTokens(t *testing.T) {
	src := "let x = 5;"
	res := Inspect(src)
	want := []Token{
		{"LET", "let", 0, 3}, {"IDENT", "x", 4, 5}, {"=", "=", 6, 7},
		{"INT", "5", 8, 9}, {";", ";", 9, 10}, {"EOF", "", 10, 10},
	}
	if len(res.Tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d: %+v", len(res.Tokens), len(want), res.Tokens)
	}
	for i, w := range want {
		if res.Tokens[i] != w {
			t.Errorf("token %d: got %+v, want %+v", i, res.Tokens[i], w)
		}
	}
}

func TestProgramTree(t *testing.T) {
	src := "let add = fn(a, b) { a + b };\nadd(1, 2);\nreturn 10;"
	res := Inspect(src)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %v", res.Errors)
	}
	kids := res.Program.Children
	kinds := []string{"LetStatement", "Skipped", "ReturnStatement"}
	if len(kids) != len(kinds) {
		t.Fatalf("got %d children, want %d: %+v", len(kids), len(kinds), kids)
	}
	for i, k := range kinds {
		if kids[i].Kind != k {
			t.Errorf("child %d: got %s, want %s", i, kids[i].Kind, k)
		}
	}

	let := kids[0]
	if got := src[let.Start:let.End]; got != "let add = fn(a, b) { a + b };" {
		t.Errorf("let span = %q", got)
	}
	if len(let.Children) != 2 || let.Children[0].Value != "add" || let.Children[1].Value != "fn(a, b) { a + b }" {
		t.Errorf("let children = %+v", let.Children)
	}
	if kids[1].Value != "add(1, 2);" {
		t.Errorf("skipped value = %q", kids[1].Value)
	}
	ret := kids[2]
	if src[ret.Start:ret.End] != "return 10;" || len(ret.Children) != 1 || ret.Children[0].Value != "10" {
		t.Errorf("return = %+v", ret)
	}
}

func TestParserErrorsAndMissingSemicolon(t *testing.T) {
	res := Inspect("let = 5;\nlet y = 3  ")
	if len(res.Errors) != 1 || res.Errors[0] != "Expected next token to be 'IDENT' got '=' instead" {
		t.Errorf("errors = %q", res.Errors)
	}
	kids := res.Program.Children
	if len(kids) != 2 || kids[0].Kind != "Skipped" || kids[1].Kind != "LetStatement" {
		t.Fatalf("children = %+v", kids)
	}
	if kids[1].End != len("let = 5;\nlet y = 3") {
		t.Errorf("let without semicolon should end at its last token, got end %d", kids[1].End)
	}
}

func TestEmptyAndJSON(t *testing.T) {
	res := Inspect("")
	b, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"tokens":[{"type":"EOF","literal":"","start":0,"end":0}],"program":{"kind":"Program","start":0,"end":0},"errors":[]}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}
