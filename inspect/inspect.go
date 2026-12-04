// Package inspect runs Asteroid's lexer and parser over a program and returns
// what each stage produced as plain, JSON-ready data. The browser playground
// (cmd/wasm) calls it to show the token stream and the syntax tree.
package inspect

import (
	"asteroid/ast"
	"asteroid/lexer"
	"asteroid/parser"
	"asteroid/token"
	"sort"
)

// Token is one token from the lexer. Start and End are byte offsets.
type Token struct {
	Type    string `json:"type"`
	Literal string `json:"literal"`
	Start   int    `json:"start"`
	End     int    `json:"end"`
}

// Node is one node of the syntax tree, with the byte span of source it covers.
type Node struct {
	Kind     string `json:"kind"`
	Value    string `json:"value,omitempty"`
	Note     string `json:"note,omitempty"`
	Start    int    `json:"start"`
	End      int    `json:"end"`
	Children []Node `json:"children,omitempty"`
}

// Result is everything the lexer and parser produced for one program.
type Result struct {
	Tokens  []Token  `json:"tokens"`
	Program Node     `json:"program"`
	Errors  []string `json:"errors"`
}

const (
	noteExpression = "expression not parsed yet: the parser skips to the semicolon"
	noteSkipped    = "not part of any statement: the parser only knows let and return so far"
)

// Inspect lexes and parses src.
func Inspect(src string) Result {
	toks := lex(src)
	p := parser.New(lexer.New(src))
	program := p.ParseProgram()

	res := Result{
		Tokens:  make([]Token, len(toks)),
		Program: Node{Kind: "Program", Start: 0, End: len(src), Children: []Node{}},
		Errors:  append([]string{}, p.Errors()...),
	}
	for i, t := range toks {
		res.Tokens[i] = Token{Type: string(t.Type), Literal: t.Literal, Start: t.Start, End: t.End}
	}

	// Index tokens by start offset so a statement's token can be found in the stream.
	at := make(map[int]int, len(toks))
	for i, t := range toks {
		if _, seen := at[t.Start]; !seen {
			at[t.Start] = i
		}
	}

	covered := make([]bool, len(toks))
	var stmts []Node
	for _, s := range program.Statements {
		// A statement that failed to parse comes back as a typed nil pointer
		// (parseLetStatement returns a nil *ast.LetStatement), which is not
		// == nil as an ast.Statement. Its tokens show up as Skipped instead.
		if ls, ok := s.(*ast.LetStatement); ok && ls == nil {
			continue
		}
		if rs, ok := s.(*ast.ReturnStatement); ok && rs == nil {
			continue
		}
		n, first, last := statementNode(src, s, toks, at)
		for i := first; i <= last && i < len(toks); i++ {
			covered[i] = true
		}
		stmts = append(stmts, n)
	}

	// Runs of tokens the parser passed over become Skipped nodes, so the tree
	// accounts for the whole program.
	nodes := stmts
	for i := 0; i < len(toks); i++ {
		if covered[i] || toks[i].Type == token.EOF {
			continue
		}
		j := i
		for j+1 < len(toks) && !covered[j+1] && toks[j+1].Type != token.EOF {
			j++
		}
		nodes = append(nodes, Node{
			Kind: "Skipped", Note: noteSkipped,
			Value: text(src, toks[i].Start, toks[j].End),
			Start: toks[i].Start, End: toks[j].End,
		})
		i = j
	}
	sort.SliceStable(nodes, func(a, b int) bool { return nodes[a].Start < nodes[b].Start })
	res.Program.Children = append(res.Program.Children, nodes...)
	return res
}

// statementNode builds the node for a parsed statement and returns the
// indexes of its first and last tokens. The parser keeps only a statement's
// first token, so its extent is found the way the parser found it: up to the
// next semicolon, or EOF.
func statementNode(src string, s ast.Statement, toks []token.Token, at map[int]int) (Node, int, int) {
	var first int
	switch s := s.(type) {
	case *ast.LetStatement:
		first = at[s.Token.Start]
	case *ast.ReturnStatement:
		first = at[s.Token.Start]
	}
	last := first
	for last < len(toks)-1 && toks[last].Type != token.SEMICOLON && toks[last].Type != token.EOF {
		last++
	}
	end := toks[last].End
	if toks[last].Type == token.EOF && last > first {
		end = toks[last-1].End // a missing semicolon: end at the last real token
	}
	n := Node{Start: toks[first].Start, End: end}

	// the expression is everything between the lead tokens and the semicolon
	exprFrom := first + 1
	switch s := s.(type) {
	case *ast.LetStatement:
		n.Kind = "LetStatement"
		n.Value = s.Name.Value
		n.Children = append(n.Children, Node{
			Kind: "Identifier", Value: s.Name.Value,
			Start: s.Name.Token.Start, End: s.Name.Token.End,
		})
		exprFrom = first + 3 // let <name> =
	case *ast.ReturnStatement:
		n.Kind = "ReturnStatement"
	}
	exprTo := last - 1 // the semicolon (or EOF) is not part of the expression
	if exprFrom <= exprTo {
		n.Children = append(n.Children, Node{
			Kind: "Expression", Note: noteExpression,
			Value: text(src, toks[exprFrom].Start, toks[exprTo].End),
			Start: toks[exprFrom].Start, End: toks[exprTo].End,
		})
	}
	return n, first, last
}

func lex(src string) []token.Token {
	l := lexer.New(src)
	var toks []token.Token
	for {
		t := l.NextToken()
		toks = append(toks, t)
		if t.Type == token.EOF {
			return toks
		}
	}
}

func text(src string, start, end int) string {
	if start < 0 || end > len(src) || start > end {
		return ""
	}
	return src[start:end]
}
