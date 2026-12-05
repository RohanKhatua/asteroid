package evaluator

import (
	"asteroid/lexer"
	"asteroid/object"
	"asteroid/parser"
	"bytes"
	"io"
	"testing"
)

func testEval(t *testing.T, input string) object.Object {
	t.Helper()
	p := parser.New(lexer.New(input))
	program := p.ParseProgram()
	if errs := p.Errors(); len(errs) > 0 {
		t.Fatalf("%q: parser errors: %v", input, errs)
	}
	env := object.NewEnvironment()
	env.SetOutput(io.Discard)
	return Eval(program, env)
}

// expect checks a value: int → INTEGER, bool → BOOLEAN, string → its
// Inspect() form, nil → NULL.
func expect(t *testing.T, input string, obj object.Object, want any) {
	t.Helper()
	switch want := want.(type) {
	case int:
		i, ok := obj.(*object.Integer)
		if !ok || i.Value != int64(want) {
			t.Errorf("%q: got %s, want %d", input, show(obj), want)
		}
	case bool:
		if obj != nativeBoolToBooleanObject(want) {
			t.Errorf("%q: got %s, want %v", input, show(obj), want)
		}
	case string:
		if obj == nil || obj.Inspect() != want {
			t.Errorf("%q: got %s, want %s", input, show(obj), want)
		}
	case nil:
		if obj != NULL {
			t.Errorf("%q: got %s, want null", input, show(obj))
		}
	}
}

func show(o object.Object) string {
	if o == nil {
		return "<nil>"
	}
	return string(o.Type()) + " " + o.Inspect()
}

func run(t *testing.T, tests []struct {
	input string
	want  any
}) {
	t.Helper()
	for _, tt := range tests {
		expect(t, tt.input, testEval(t, tt.input), tt.want)
	}
}

func TestIntegerExpressions(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{"5", 5}, {"-10", -10}, {"5 + 5 + 5 + 5 - 10", 10}, {"2 * 2 * 2 * 2 * 2", 32},
		{"-50 + 100 + -50", 0}, {"5 * 2 + 10", 20}, {"5 + 2 * 10", 25}, {"50 / 2 * 2 + 10", 60},
		{"2 * (5 + 10)", 30}, {"3 * 3 * 3 + 10", 37}, {"(5 + 10 * 2 + 15 / 3) * 2 + -10", 50}, {"7 / 2", 3},
	})
}

func TestBooleanExpressions(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{"true", true}, {"false", false}, {"1 < 2", true}, {"1 > 2", false}, {"1 == 1", true},
		{"1 != 2", true}, {"true == true", true}, {"true != false", true}, {"(1 < 2) == true", true},
		{"(1 > 2) == true", false}, {"!true", false}, {"!!true", true}, {"!5", false}, {"!!5", true},
		{"!0", false}, {`"a" == "a"`, true}, {`"a" != "b"`, true}, {`1 == "1"`, false},
	})
}

func TestIfElseExpressions(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{"if (true) { 10 }", 10}, {"if (false) { 10 }", nil}, {"if (1) { 10 }", 10},
		{"if (1 < 2) { 10 }", 10}, {"if (1 > 2) { 10 } else { 20 }", 20}, {"if (true) {}", nil},
		{"if (true) { let a = 1; }", nil},
	})
}

func TestReturnStatements(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{"return 10;", 10}, {"return 10; 9;", 10}, {"return 2 * 5; 9;", 10}, {"9; return 2 * 5; 9;", 10},
		{"if (10 > 1) { if (10 > 1) { return 10; } return 1; }", 10},
		{"let f = fn(x) { return x; x + 10; }; f(10);", 10},
		{"let f = fn(x) { let result = x + 10; return result; return 10; }; f(10);", 20},
		{"let f = fn() { return; }; f()", nil},
	})
}

func TestStringsArraysHashes(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{`"Hello" + " " + "World!"`, "Hello World!"},
		{"[1, 2 * 2, 3 + 3]", "[1, 4, 6]"},
		{"[1, 2, 3][0]", 1}, {"[1, 2, 3][1 + 1]", 3}, {"let a = [1, 2, 3]; a[0] + a[1] + a[2]", 6},
		{"[1, 2, 3][3]", nil}, {"[1, 2, 3][-1]", nil},
		{`["a", [true]]`, `["a", [true]]`},
		{`let two = "two"; {"one": 10 - 9, two: 1 + 1, "thr" + "ee": 6 / 2, 4: 4, true: 5}`, `{"one": 1, "two": 2, "three": 3, 4: 4, true: 5}`},
		{`{"foo": 5}["foo"]`, 5}, {`{"foo": 5}["bar"]`, nil}, {`let key = "foo"; {"foo": 5}[key]`, 5},
		{`{}["foo"]`, nil}, {`{5: 5}[5]`, 5}, {`{true: 5}[true]`, 5}, {`{"a": 1, "a": 2}`, `{"a": 2}`},
	})
}

func TestFunctionsAndClosures(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{"fn(x) { x + 2; };", "fn(x) { (x + 2) }"},
		{"let identity = fn(x) { x; }; identity(5);", 5},
		{"let double = fn(x) { x * 2; }; double(5);", 10},
		{"let add = fn(x, y) { x + y; }; add(5 + 5, add(5, 5));", 20},
		{"fn(x) { x; }(5)", 5},
		{"let newAdder = fn(x) { fn(y) { x + y }; }; let addTwo = newAdder(2); addTwo(2);", 4},
		{"let counter = fn(x) { if (x > 100) { return true; } else { counter(x + 1); } }; counter(0);", true},
		{"let fib = fn(n) { if (n < 2) { n } else { fib(n - 1) + fib(n - 2) } }; fib(15)", 610},
		{"let f = fn() {}; f()", nil},
		{"let x = 1; let f = fn() { let x = 2; x }; f() + x", 3},
	})
}

func TestBuiltins(t *testing.T) {
	run(t, []struct {
		input string
		want  any
	}{
		{`len("")`, 0}, {`len("four")`, 4}, {`len([1, 2, 3])`, 3}, {`len([])`, 0},
		{`first([1, 2, 3])`, 1}, {`first([])`, nil}, {`last([1, 2, 3])`, 3}, {`last([])`, nil},
		{`rest([1, 2, 3])`, "[2, 3]"}, {`rest([])`, nil}, {`push([], 1)`, "[1]"},
		{`let a = [1]; let b = push(a, 2); a`, "[1]"},
		{`puts("hi")`, nil},
		{`len`, "builtin function len"},
		{`let map = fn(arr, f) { let iter = fn(arr, acc) { if (len(arr) == 0) { acc } else { iter(rest(arr), push(acc, f(first(arr)))) } }; iter(arr, []) }; map([1, 2, 3], fn(x) { x * 2 })`, "[2, 4, 6]"},
		{`let reduce = fn(arr, init, f) { let iter = fn(arr, result) { if (len(arr) == 0) { result } else { iter(rest(arr), f(result, first(arr))) } }; iter(arr, init) }; reduce([1, 2, 3, 4, 5], 0, fn(a, b) { a + b })`, 15},
	})
}

func TestErrors(t *testing.T) {
	tests := []struct {
		input   string
		message string
		at      string // the source the error points at
	}{
		{"5 + true;", "type mismatch: INTEGER + BOOLEAN", "5 + true"},
		{"5 + true; 5;", "type mismatch: INTEGER + BOOLEAN", "5 + true"},
		{"-true", "unknown operator: -BOOLEAN", "-true"},
		{"true + false;", "unknown operator: BOOLEAN + BOOLEAN", "true + false"},
		{"5; true + false; 5", "unknown operator: BOOLEAN + BOOLEAN", "true + false"},
		{"if (10 > 1) { true + false; }", "unknown operator: BOOLEAN + BOOLEAN", "true + false"},
		{"if (10 > 1) { if (10 > 1) { return true + false; } return 1; }", "unknown operator: BOOLEAN + BOOLEAN", "true + false"},
		{"foobar", "identifier not found: foobar", "foobar"},
		{`"Hello" - "World"`, "unknown operator: STRING - STRING", `"Hello" - "World"`},
		{`{"name": "Monkey"}[fn(x) { x }];`, "unusable as hash key: FUNCTION", `{"name": "Monkey"}[fn(x) { x }]`},
		{`{fn(x) { x }: 1}`, "unusable as hash key: FUNCTION", "fn(x) { x }"},
		{"1[0]", "index operator not supported: INTEGER", "1[0]"},
		{"5 / (2 - 2)", "division by zero", "5 / (2 - 2)"},
		{"let x = 5; x(1)", "not a function: INTEGER", "x(1)"},
		{"let f = fn(a, b) { a }; f(1)", "wrong number of arguments: want=2, got=1", "f(1)"},
		{"len(1)", "argument to `len` not supported, got INTEGER", "len(1)"},
		{`len("one", "two")`, "wrong number of arguments to `len`: want=1, got=2", `len("one", "two")`},
		{"first(1)", "argument to `first` must be ARRAY, got INTEGER", "first(1)"},
		{"push(1, 1)", "argument to `push` must be ARRAY, got INTEGER", "push(1, 1)"},
		{"let f = fn(n) { f(n + 1) }; f(0)", "maximum call depth (2000) exceeded: is the recursion missing a base case?", "f(n + 1)"},
	}
	for _, tt := range tests {
		obj := testEval(t, tt.input)
		err, ok := obj.(*object.Error)
		if !ok {
			t.Errorf("%q: got %s, want an error", tt.input, show(obj))
			continue
		}
		if err.Message != tt.message {
			t.Errorf("%q: message %q, want %q", tt.input, err.Message, tt.message)
		}
		if got := tt.input[err.Start:err.End]; got != tt.at {
			t.Errorf("%q: error points at %q, want %q", tt.input, got, tt.at)
		}
	}
}

func TestPutsWritesToEnvironmentOutput(t *testing.T) {
	program := parser.New(lexer.New(`puts("hello", 1 + 2, [1, "a"]); let f = fn() { puts(true) }; f();`)).ParseProgram()
	env := object.NewEnvironment()
	var out bytes.Buffer
	env.SetOutput(&out)
	Eval(program, env)
	if got, want := out.String(), "hello\n3\n[1, \"a\"]\ntrue\n"; got != want {
		t.Errorf("output %q, want %q", got, want)
	}
}

func TestDeepRecursionWithinLimit(t *testing.T) {
	src := "let sum = fn(n) { if (n == 0) { 0 } else { n + sum(n - 1) } }; sum(1999)"
	expect(t, src, testEval(t, src), 1999000)
}
