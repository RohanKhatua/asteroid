// Package inspect runs Asteroid's lexer, parser and evaluator over a program
// and returns what each stage produced as plain, JSON-ready data. The browser
// playground (cmd/wasm) calls it to show the tokens, the syntax tree and the
// result.
package inspect

import (
	"asteroid/ast"
	"asteroid/evaluator"
	"asteroid/lexer"
	"asteroid/object"
	"asteroid/parser"
	"asteroid/token"
	"bytes"
	"strconv"
	"strings"
)

// MaxOutput caps how much a program can print with puts.
const MaxOutput = 64 << 10

// Token is one token from the lexer. Start and End are byte offsets.
type Token struct {
	Type    string `json:"type"`
	Literal string `json:"literal"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
}

// Node is one node of the syntax tree, with the byte span of source it covers.
// Role says what the node is to its parent (condition, body, argument…).
type Node struct {
	Kind     string `json:"kind"`
	Value    string `json:"value,omitempty"`
	Role     string `json:"role,omitempty"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Children []Node `json:"children,omitempty"`
}

// Problem is an error with the span of source it points at.
type Problem struct {
	Message string `json:"message"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
}

// Evaluation is what running the program produced. It is absent when the
// program has parse errors.
type Evaluation struct {
	Output    string   `json:"output"`
	Truncated bool     `json:"truncated,omitempty"`
	Value     string   `json:"value,omitempty"` // Inspect() of the final value
	Type      string   `json:"type,omitempty"`  // its object type, "" if the program has no value
	Error     *Problem `json:"error,omitempty"`
}

// Result is everything the three stages produced for one program.
type Result struct {
	Tokens  []Token     `json:"tokens"`
	Program Node        `json:"program"`
	Errors  []Problem   `json:"errors"`
	Eval    *Evaluation `json:"eval,omitempty"`
}

// Inspect lexes, parses and (if it parsed cleanly) evaluates src.
func Inspect(src string) Result { return run(src, true) }

// Parse lexes and parses src without evaluating it. The playground uses it
// to still show tokens and the tree for a program whose run timed out.
func Parse(src string) Result { return run(src, false) }

func run(src string, evaluate bool) Result {
	res := Result{Errors: []Problem{}}

	l := lexer.New(src)
	for {
		t := l.NextToken()
		res.Tokens = append(res.Tokens, Token{Type: string(t.Type), Literal: t.Literal, Start: t.Start, End: t.End})
		if t.Type == token.EOF {
			break
		}
	}

	p := parser.New(lexer.New(src))
	program := p.ParseProgram()
	res.Program = node(program, "")
	res.Program.Start, res.Program.End = 0, len(src)
	for _, e := range p.ErrorDetails() {
		res.Errors = append(res.Errors, Problem{Message: e.Message, Start: e.Start, End: e.End})
	}
	if len(res.Errors) > 0 || !evaluate {
		return res
	}

	env := object.NewEnvironment()
	out := &limitedBuffer{max: MaxOutput}
	env.SetOutput(out)
	value := evaluator.Eval(program, env)

	ev := &Evaluation{Output: out.String(), Truncated: out.truncated}
	if e, ok := value.(*object.Error); ok {
		ev.Error = &Problem{Message: e.Message, Start: e.Start, End: e.End}
	} else if value != nil {
		ev.Value = value.Inspect()
		ev.Type = string(value.Type())
	}
	res.Eval = ev
	return res
}

func node(n ast.Node, role string) Node {
	pos := n.Pos()
	out := Node{Role: role, Start: pos.Start, End: pos.End}
	add := func(role string, c ast.Node) {
		if c != nil {
			out.Children = append(out.Children, node(c, role))
		}
	}

	switch n := n.(type) {
	case *ast.Program:
		out.Kind = "Program"
		for _, s := range n.Statements {
			add("", s)
		}
	case *ast.LetStatement:
		out.Kind = "LetStatement"
		out.Value = n.Name.Value
		add("name", n.Name)
		add("value", n.Value)
	case *ast.ReturnStatement:
		out.Kind = "ReturnStatement"
		if n.ReturnValue != nil {
			add("value", n.ReturnValue)
		}
	case *ast.ExpressionStatement:
		out.Kind = "ExpressionStatement"
		add("", n.Expression)
	case *ast.BlockStatement:
		out.Kind = "BlockStatement"
		for _, s := range n.Statements {
			add("", s)
		}
	case *ast.Identifier:
		out.Kind = "Identifier"
		out.Value = n.Value
	case *ast.IntegerLiteral:
		out.Kind = "IntegerLiteral"
		out.Value = n.Token.Literal
	case *ast.StringLiteral:
		out.Kind = "StringLiteral"
		out.Value = strconv.Quote(n.Value)
	case *ast.Boolean:
		out.Kind = "Boolean"
		out.Value = n.Token.Literal
	case *ast.PrefixExpression:
		out.Kind = "PrefixExpression"
		out.Value = n.Operator
		add("right", n.Right)
	case *ast.InfixExpression:
		out.Kind = "InfixExpression"
		out.Value = n.Operator
		add("left", n.Left)
		add("right", n.Right)
	case *ast.IfExpression:
		out.Kind = "IfExpression"
		add("condition", n.Condition)
		add("then", n.Consequence)
		if n.Alternative != nil {
			add("else", n.Alternative)
		}
	case *ast.FunctionLiteral:
		out.Kind = "FunctionLiteral"
		params := make([]string, len(n.Parameters))
		for i, p := range n.Parameters {
			params[i] = p.Value
			add("parameter", p)
		}
		out.Value = "fn(" + strings.Join(params, ", ") + ")"
		add("body", n.Body)
	case *ast.CallExpression:
		out.Kind = "CallExpression"
		add("function", n.Function)
		for _, a := range n.Arguments {
			add("argument", a)
		}
	case *ast.ArrayLiteral:
		out.Kind = "ArrayLiteral"
		out.Value = strconv.Itoa(len(n.Elements)) + " elements"
		for _, e := range n.Elements {
			add("", e)
		}
	case *ast.IndexExpression:
		out.Kind = "IndexExpression"
		add("left", n.Left)
		add("index", n.Index)
	case *ast.HashLiteral:
		out.Kind = "HashLiteral"
		out.Value = strconv.Itoa(len(n.Pairs)) + " pairs"
		for _, p := range n.Pairs {
			add("key", p.Key)
			add("value", p.Value)
		}
	default:
		out.Kind = "Unknown"
	}
	return out
}

// limitedBuffer keeps the first max bytes written to it and drops the rest.
type limitedBuffer struct {
	bytes.Buffer
	max       int
	truncated bool
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := b.max - b.Len(); len(p) > room {
		b.truncated = true
		if room > 0 {
			b.Buffer.Write(p[:room])
		}
		return len(p), nil
	}
	return b.Buffer.Write(p)
}
