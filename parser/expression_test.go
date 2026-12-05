package parser

import (
	"asteroid/ast"
	"asteroid/lexer"
	"testing"
)

func parse(t *testing.T, input string) *ast.Program {
	t.Helper()
	p := New(lexer.New(input))
	program := p.ParseProgram()
	checkParserErrors(t, p)
	return program
}

func TestOperatorPrecedence(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"-a * b", "((-a) * b)"},
		{"!-a", "(!(-a))"},
		{"a + b + c", "((a + b) + c)"},
		{"a + b - c", "((a + b) - c)"},
		{"a * b * c", "((a * b) * c)"},
		{"a + b / c", "(a + (b / c))"},
		{"a + b * c + d / e - f", "(((a + (b * c)) + (d / e)) - f)"},
		{"3 + 4; -5 * 5", "(3 + 4)((-5) * 5)"},
		{"5 > 4 == 3 < 4", "((5 > 4) == (3 < 4))"},
		{"3 + 4 * 5 == 3 * 1 + 4 * 5", "((3 + (4 * 5)) == ((3 * 1) + (4 * 5)))"},
		{"true != false", "(true != false)"},
		{"3 > 5 == false", "((3 > 5) == false)"},
		{"1 + (2 + 3) + 4", "((1 + (2 + 3)) + 4)"},
		{"-(5 + 5)", "(-(5 + 5))"},
		{"!(true == true)", "(!(true == true))"},
		{"a + add(b * c) + d", "((a + add((b * c))) + d)"},
		{"add(a, b, 1, 2 * 3, 4 + 5, add(6, 7 * 8))", "add(a, b, 1, (2 * 3), (4 + 5), add(6, (7 * 8)))"},
		{"a * [1, 2, 3, 4][b * c] * d", "((a * ([1, 2, 3, 4][(b * c)])) * d)"},
		{"add(a * b[2], b[1], 2 * [1, 2][1])", "add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))"},
	}
	for _, tt := range tests {
		if got := parse(t, tt.input).String(); got != tt.expected {
			t.Errorf("%q: got %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestLetAndReturnValues(t *testing.T) {
	tests := []struct{ input, expected string }{
		{"let x = 5;", "let x = 5;"},
		{"let y = true", "let y = true;"},
		{"let foobar = y;", "let foobar = y;"},
		{"return 5;", "return 5;"},
		{"return x + y", "return (x + y);"},
		{"return;", "return ;"},
	}
	for _, tt := range tests {
		if got := parse(t, tt.input).String(); got != tt.expected {
			t.Errorf("%q: got %q, want %q", tt.input, got, tt.expected)
		}
	}
}

func TestLiterals(t *testing.T) {
	program := parse(t, `5; "hello world"; true; foo; [1, 2 * 2]; {"one": 1, two: 2 + 0}; {}`)
	exprs := make([]ast.Expression, len(program.Statements))
	for i, s := range program.Statements {
		exprs[i] = s.(*ast.ExpressionStatement).Expression
	}
	if v := exprs[0].(*ast.IntegerLiteral).Value; v != 5 {
		t.Errorf("int = %d", v)
	}
	if v := exprs[1].(*ast.StringLiteral).Value; v != "hello world" {
		t.Errorf("string = %q", v)
	}
	if v := exprs[2].(*ast.Boolean).Value; !v {
		t.Errorf("bool = %v", v)
	}
	if v := exprs[3].(*ast.Identifier).Value; v != "foo" {
		t.Errorf("ident = %q", v)
	}
	if a := exprs[4].(*ast.ArrayLiteral); len(a.Elements) != 2 || a.String() != "[1, (2 * 2)]" {
		t.Errorf("array = %s", a)
	}
	if h := exprs[5].(*ast.HashLiteral); h.String() != `{"one": 1, two: (2 + 0)}` {
		t.Errorf("hash = %s", h)
	}
	if h := exprs[6].(*ast.HashLiteral); len(h.Pairs) != 0 {
		t.Errorf("empty hash has %d pairs", len(h.Pairs))
	}
}

func TestIfAndFunctions(t *testing.T) {
	program := parse(t, `if (x < y) { x } else { y }; fn(x, y) { x + y; }; fn() {}; add(1, 2 * 3)`)
	ifx := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.IfExpression)
	if ifx.Condition.String() != "(x < y)" || ifx.Consequence.String() != "x" || ifx.Alternative.String() != "y" {
		t.Errorf("if = %s", ifx)
	}
	fn := program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if len(fn.Parameters) != 2 || fn.Body.String() != "(x + y)" {
		t.Errorf("fn = %s", fn)
	}
	empty := program.Statements[2].(*ast.ExpressionStatement).Expression.(*ast.FunctionLiteral)
	if len(empty.Parameters) != 0 || len(empty.Body.Statements) != 0 {
		t.Errorf("empty fn = %s", empty)
	}
	call := program.Statements[3].(*ast.ExpressionStatement).Expression.(*ast.CallExpression)
	if call.Function.String() != "add" || len(call.Arguments) != 2 {
		t.Errorf("call = %s", call)
	}
}

func TestSpans(t *testing.T) {
	input := "let add = fn(a, b) { a + b; };\nadd(1, [2][0]);"
	program := parse(t, input)
	slice := func(n ast.Node) string { return input[n.Pos().Start:n.Pos().End] }

	let := program.Statements[0].(*ast.LetStatement)
	tests := []struct {
		node ast.Node
		want string
	}{
		{let, "let add = fn(a, b) { a + b; };"},
		{let.Name, "add"},
		{let.Value, "fn(a, b) { a + b; }"},
		{let.Value.(*ast.FunctionLiteral).Body, "{ a + b; }"},
		{let.Value.(*ast.FunctionLiteral).Body.Statements[0], "a + b;"},
		{program.Statements[1], "add(1, [2][0]);"},
		{program.Statements[1].(*ast.ExpressionStatement).Expression.(*ast.CallExpression).Arguments[1], "[2][0]"},
	}
	for _, tt := range tests {
		if got := slice(tt.node); got != tt.want {
			t.Errorf("%T span = %q, want %q", tt.node, got, tt.want)
		}
	}
}

func TestParserErrorPositions(t *testing.T) {
	tests := []struct {
		input   string
		message string
		at      string
	}{
		{"let = 5;", "Expected next token to be 'IDENT' got '=' instead", "="},
		{"let x 5;", "Expected next token to be '=' got 'INT' instead", "5"},
		{"1 + ;", "Unexpected ';': no expression starts with it", ";"},
		{"let a = @;", `Unexpected illegal character "@": no expression starts with it`, "@"},
		{"99999999999999999999", `Could not parse "99999999999999999999" as an integer`, "99999999999999999999"},
	}
	for _, tt := range tests {
		p := New(lexer.New(tt.input))
		p.ParseProgram()
		errs := p.ErrorDetails()
		if len(errs) == 0 {
			t.Errorf("%q: no errors", tt.input)
			continue
		}
		if errs[0].Message != tt.message || tt.input[errs[0].Start:errs[0].End] != tt.at {
			t.Errorf("%q: got %q at %q, want %q at %q", tt.input, errs[0].Message, tt.input[errs[0].Start:errs[0].End], tt.message, tt.at)
		}
	}
}

func TestGroupedSpans(t *testing.T) {
	input := "-(1 + 2) * (3)"
	program := parse(t, input)
	e := program.Statements[0].(*ast.ExpressionStatement).Expression.(*ast.InfixExpression)
	if got := input[e.Start:e.End]; got != input {
		t.Errorf("infix span = %q", got)
	}
	if got := input[e.Left.Pos().Start:e.Left.Pos().End]; got != "-(1 + 2)" {
		t.Errorf("prefix span = %q", got)
	}
}

func TestErrorRecovery(t *testing.T) {
	p := New(lexer.New("let = 5;\nlet x 6;\nlet ok = 7;"))
	program := p.ParseProgram()
	if len(p.Errors()) != 2 {
		t.Errorf("errors = %q, want one per broken statement", p.Errors())
	}
	if len(program.Statements) != 1 || program.Statements[0].String() != "let ok = 7;" {
		t.Errorf("statements = %q", program.String())
	}
}
