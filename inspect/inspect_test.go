package inspect

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	res := Inspect(`let s = "hi";`)
	want := []Token{
		{"LET", "let", 0, 3}, {"IDENT", "s", 4, 5}, {"=", "=", 6, 7},
		{"STRING", "hi", 8, 12}, {";", ";", 12, 13}, {"EOF", "", 13, 13},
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

func TestTreeSpansAndRoles(t *testing.T) {
	src := "let add = fn(a, b) { a + b };\nputs(add(1, 2));"
	res := Inspect(src)
	if len(res.Errors) != 0 {
		t.Fatalf("errors: %+v", res.Errors)
	}
	let := res.Program.Children[0]
	if let.Kind != "LetStatement" || src[let.Start:let.End] != "let add = fn(a, b) { a + b };" {
		t.Errorf("let = %+v", let)
	}
	fn := let.Children[1]
	if fn.Kind != "FunctionLiteral" || fn.Role != "value" || fn.Value != "fn(a, b)" {
		t.Errorf("fn = %+v", fn)
	}
	body := fn.Children[2]
	if body.Role != "body" || src[body.Start:body.End] != "{ a + b }" {
		t.Errorf("body = %+v", body)
	}
	// every node's span lies inside its parent's
	var walk func(n Node)
	walk = func(n Node) {
		for _, c := range n.Children {
			if c.Start < n.Start || c.End > n.End {
				t.Errorf("%s [%d,%d) outside %s [%d,%d)", c.Kind, c.Start, c.End, n.Kind, n.Start, n.End)
			}
			walk(c)
		}
	}
	walk(res.Program)
}

func TestEvaluation(t *testing.T) {
	tests := []struct {
		src, output, value, typ string
	}{
		{`puts("a"); puts(1, 2); 3 * 3`, "a\n1\n2\n", "9", "INTEGER"},
		{`let x = 1;`, "", "", ""},
		{`{"a": [1, "b"]}`, "", `{"a": [1, "b"]}`, "HASH"},
		{`"str"`, "", "str", "STRING"},
	}
	for _, tt := range tests {
		ev := Inspect(tt.src).Eval
		if ev == nil || ev.Output != tt.output || ev.Value != tt.value || ev.Type != tt.typ || ev.Error != nil {
			t.Errorf("%q: got %+v", tt.src, ev)
		}
	}
}

func TestRuntimeErrorHasSpan(t *testing.T) {
	src := "puts(1);\nlet x = 5 + true;"
	ev := Inspect(src).Eval
	if ev == nil || ev.Error == nil {
		t.Fatalf("eval = %+v", ev)
	}
	if ev.Output != "1\n" || ev.Error.Message != "type mismatch: INTEGER + BOOLEAN" || src[ev.Error.Start:ev.Error.End] != "5 + true" {
		t.Errorf("eval = %+v, error = %+v", ev, ev.Error)
	}
}

func TestParseErrorsSkipEvaluation(t *testing.T) {
	src := "let = 5;\nlet y = 3"
	res := Inspect(src)
	if res.Eval != nil {
		t.Errorf("evaluated a program with parse errors")
	}
	if len(res.Errors) != 1 || res.Errors[0].Message != "Expected next token to be 'IDENT' got '=' instead" || src[res.Errors[0].Start:res.Errors[0].End] != "=" {
		t.Errorf("errors = %+v", res.Errors)
	}
}

func TestOutputIsCapped(t *testing.T) {
	src := `let loop = fn(n) { if (n > 0) { puts("` + strings.Repeat("x", 100) + `"); loop(n - 1) } }; loop(1000)`
	ev := Inspect(src).Eval
	if ev == nil || !ev.Truncated || len(ev.Output) != MaxOutput {
		t.Errorf("output %d bytes, truncated=%v", len(ev.Output), ev.Truncated)
	}
}

func TestEmptyJSON(t *testing.T) {
	b, err := json.Marshal(Inspect(""))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"tokens":[{"type":"EOF","literal":"","start":0,"end":0}],"program":{"kind":"Program","start":0,"end":0},"errors":[],"eval":{"output":""}}`
	if string(b) != want {
		t.Errorf("got  %s\nwant %s", b, want)
	}
}

func TestParseDoesNotEvaluate(t *testing.T) {
	res := Parse(`puts("x"); 1 + 1`)
	if res.Eval != nil || len(res.Program.Children) != 2 {
		t.Errorf("got %+v", res)
	}
}
