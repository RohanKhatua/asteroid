package lexer

import (
	"asteroid/token"
	"testing"
)

// Every token's Start/End must slice its literal back out of the input.
func TestTokenPositions(t *testing.T) {
	input := "let five = 5;\n\tlet eq = 10 == 10 != 9;\nfn(x) { x }"
	l := New(input)
	for {
		tok := l.NextToken()
		if tok.Type == token.EOF {
			if tok.Start != len(input) || tok.End != len(input) {
				t.Fatalf("EOF at [%d,%d), want [%d,%d)", tok.Start, tok.End, len(input), len(input))
			}
			return
		}
		if got := input[tok.Start:tok.End]; got != tok.Literal {
			t.Fatalf("%s token at [%d,%d) slices %q, want %q", tok.Type, tok.Start, tok.End, got, tok.Literal)
		}
	}
}

func TestTokenPositionsSpecificOffsets(t *testing.T) {
	l := New("  let x")
	want := []struct{ start, end int }{{2, 5}, {6, 7}, {7, 7}}
	for i, w := range want {
		tok := l.NextToken()
		if tok.Start != w.start || tok.End != w.end {
			t.Errorf("token %d (%s): got [%d,%d), want [%d,%d)", i, tok.Type, tok.Start, tok.End, w.start, w.end)
		}
	}
}

func TestStringsBracketsAndColons(t *testing.T) {
	input := `"foobar" "foo bar" [1, 2]; {"a": 1} "open`
	want := []struct {
		typ token.TokenType
		lit string
	}{
		{token.STRING, "foobar"}, {token.STRING, "foo bar"},
		{token.LBRACKET, "["}, {token.INT, "1"}, {token.COMMA, ","}, {token.INT, "2"}, {token.RBRACKET, "]"},
		{token.SEMICOLON, ";"}, {token.LBRACE, "{"}, {token.STRING, "a"}, {token.COLON, ":"},
		{token.INT, "1"}, {token.RBRACE, "}"}, {token.STRING, "open"}, {token.EOF, ""},
	}
	l := New(input)
	for i, w := range want {
		tok := l.NextToken()
		if tok.Type != w.typ || tok.Literal != w.lit {
			t.Fatalf("token %d: got %s %q, want %s %q", i, tok.Type, tok.Literal, w.typ, w.lit)
		}
	}
	// a string token's span includes its quotes
	l = New(`x = "hi";`)
	l.NextToken()
	l.NextToken()
	if tok := l.NextToken(); tok.Start != 4 || tok.End != 8 {
		t.Errorf("string span = [%d,%d), want [4,8)", tok.Start, tok.End)
	}
}

func TestUnterminatedStringSpan(t *testing.T) {
	l := New(`"abc`)
	if tok := l.NextToken(); tok.Start != 0 || tok.End != 4 {
		t.Errorf("span = [%d,%d), want [0,4)", tok.Start, tok.End)
	}
}
