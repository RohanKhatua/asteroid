package parser

import (
	"asteroid/ast"
	"asteroid/lexer"
	"testing"
	"time"
)

// Statements at the end of input must not loop forever, with or without a
// semicolon or an expression.
func TestMissingSemicolonAtEOF(t *testing.T) {
	tests := []struct {
		input      string
		statements int
		errors     int
	}{
		{"let x = 5", 1, 0},
		{"return 5", 1, 0},
		{"return", 1, 0},
		{"let y = ", 0, 1},
		{"fn(x) { x", 1, 1},
		{"if (x", 0, 1},
	}
	for _, tt := range tests {
		done := make(chan [2]int, 1)
		go func() {
			p := New(lexer.New(tt.input))
			program := p.ParseProgram()
			done <- [2]int{len(program.Statements), len(p.Errors())}
		}()
		select {
		case got := <-done:
			if got != [2]int{tt.statements, tt.errors} {
				t.Errorf("%q: got %d statements and %d errors, want %d and %d", tt.input, got[0], got[1], tt.statements, tt.errors)
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%q: ParseProgram did not return", tt.input)
		}
	}
}

var _ ast.Node = (*ast.Program)(nil)
