package parser

import (
	"asteroid/ast"
	"asteroid/lexer"
	"testing"
	"time"
)

// A let or return without a closing semicolon used to loop forever at EOF.
func TestMissingSemicolonAtEOF(t *testing.T) {
	for _, input := range []string{"let x = 5", "return 5", "let y = "} {
		done := make(chan *ast.Program, 1)
		go func() { done <- New(lexer.New(input)).ParseProgram() }()
		select {
		case program := <-done:
			if len(program.Statements) != 1 {
				t.Errorf("%q: got %d statements, want 1", input, len(program.Statements))
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("%q: ParseProgram did not return", input)
		}
	}
}
