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
