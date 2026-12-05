package ast

import (
	"asteroid/token"
	"bytes"
	"strings"
)

// Every node in the AST must provide the TokenLiteral() function.
// This token literal function returns the literal value of the token it is associated with.
// String() prints the node back as source, fully parenthesised, which makes
// operator precedence visible in tests. Pos() is the node's source span.
type Node interface {
	TokenLiteral() string
	String() string
	Pos() Span
}

// Span is the byte range of source a node was parsed from: input[Start:End].
type Span struct {
	Start int
	End   int
}

func (s Span) Pos() Span { return s }

// This interface ensures that every statement has a statementNode() method
type Statement interface {
	Node
	statementNode()
}

// This interface ensures that every expression has an expressionNode() method
type Expression interface {
	Node
	expressionNode()
}

// A program is an array of statements.
type Program struct {
	Span
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	// if the program consists of at least one statement
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

func (p *Program) String() string {
	var out bytes.Buffer
	for _, s := range p.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

type LetStatement struct {
	Span
	Token token.Token // token it is associated with
	Name  *Identifier // variable name
	Value Expression  // value of the variable eg. "5"
}

func (ls *LetStatement) statementNode() {}
func (ls *LetStatement) TokenLiteral() string {
	return ls.Token.Literal
}
func (ls *LetStatement) String() string {
	return ls.TokenLiteral() + " " + ls.Name.String() + " = " + str(ls.Value) + ";"
}

// struct defining the structure of a return statement
type ReturnStatement struct {
	Span
	Token       token.Token // token it is associated with
	ReturnValue Expression
}

func (rs *ReturnStatement) statementNode() {}
func (rs *ReturnStatement) TokenLiteral() string {
	return rs.Token.Literal
}
func (rs *ReturnStatement) String() string {
	return rs.TokenLiteral() + " " + str(rs.ReturnValue) + ";"
}

// ExpressionStatement is a statement made of one expression, like `x + 10;`.
type ExpressionStatement struct {
	Span
	Token      token.Token // the first token of the expression
	Expression Expression
}

func (es *ExpressionStatement) statementNode()       {}
func (es *ExpressionStatement) TokenLiteral() string { return es.Token.Literal }
func (es *ExpressionStatement) String() string       { return str(es.Expression) }

// BlockStatement is a list of statements between braces.
type BlockStatement struct {
	Span
	Token      token.Token // the { token
	Statements []Statement
}

func (bs *BlockStatement) statementNode()       {}
func (bs *BlockStatement) TokenLiteral() string { return bs.Token.Literal }
func (bs *BlockStatement) String() string {
	var out bytes.Buffer
	for _, s := range bs.Statements {
		out.WriteString(s.String())
	}
	return out.String()
}

type Identifier struct {
	Span
	Token token.Token // the token.IDENT token
	Value string      // the value of the identifier eg. "x"
}

// The identifier of a let statement is considered to be an expression.
// this keeps things simple
// identifier in other parts of the language do produce values and are hence expressions
// this keeps the number of types of nodes small
// the identifier here represents the name of a variable.
func (i *Identifier) expressionNode() {}
func (i *Identifier) TokenLiteral() string {
	return i.Token.Literal
}
func (i *Identifier) String() string { return i.Value }

type IntegerLiteral struct {
	Span
	Token token.Token
	Value int64
}

func (il *IntegerLiteral) expressionNode()      {}
func (il *IntegerLiteral) TokenLiteral() string { return il.Token.Literal }
func (il *IntegerLiteral) String() string       { return il.Token.Literal }

type StringLiteral struct {
	Span
	Token token.Token
	Value string
}

func (sl *StringLiteral) expressionNode()      {}
func (sl *StringLiteral) TokenLiteral() string { return sl.Token.Literal }
func (sl *StringLiteral) String() string       { return `"` + sl.Token.Literal + `"` }

type Boolean struct {
	Span
	Token token.Token
	Value bool
}

func (b *Boolean) expressionNode()      {}
func (b *Boolean) TokenLiteral() string { return b.Token.Literal }
func (b *Boolean) String() string       { return b.Token.Literal }

// PrefixExpression is <operator><right>, like -5 or !ok.
type PrefixExpression struct {
	Span
	Token    token.Token // the prefix token, eg. !
	Operator string
	Right    Expression
}

func (pe *PrefixExpression) expressionNode()      {}
func (pe *PrefixExpression) TokenLiteral() string { return pe.Token.Literal }
func (pe *PrefixExpression) String() string {
	return "(" + pe.Operator + str(pe.Right) + ")"
}

// InfixExpression is <left> <operator> <right>, like 5 * 5.
type InfixExpression struct {
	Span
	Token    token.Token // the operator token, eg. +
	Left     Expression
	Operator string
	Right    Expression
}

func (ie *InfixExpression) expressionNode()      {}
func (ie *InfixExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *InfixExpression) String() string {
	return "(" + str(ie.Left) + " " + ie.Operator + " " + str(ie.Right) + ")"
}

type IfExpression struct {
	Span
	Token       token.Token // the 'if' token
	Condition   Expression
	Consequence *BlockStatement
	Alternative *BlockStatement
}

func (ie *IfExpression) expressionNode()      {}
func (ie *IfExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IfExpression) String() string {
	s := "if" + str(ie.Condition) + " " + ie.Consequence.String()
	if ie.Alternative != nil {
		s += "else " + ie.Alternative.String()
	}
	return s
}

type FunctionLiteral struct {
	Span
	Token      token.Token // the 'fn' token
	Parameters []*Identifier
	Body       *BlockStatement
}

func (fl *FunctionLiteral) expressionNode()      {}
func (fl *FunctionLiteral) TokenLiteral() string { return fl.Token.Literal }
func (fl *FunctionLiteral) String() string {
	params := make([]string, len(fl.Parameters))
	for i, p := range fl.Parameters {
		params[i] = p.String()
	}
	return fl.TokenLiteral() + "(" + strings.Join(params, ", ") + ") " + fl.Body.String()
}

type CallExpression struct {
	Span
	Token     token.Token // the '(' token
	Function  Expression  // Identifier or FunctionLiteral
	Arguments []Expression
}

func (ce *CallExpression) expressionNode()      {}
func (ce *CallExpression) TokenLiteral() string { return ce.Token.Literal }
func (ce *CallExpression) String() string {
	return str(ce.Function) + "(" + join(ce.Arguments) + ")"
}

type ArrayLiteral struct {
	Span
	Token    token.Token // the '[' token
	Elements []Expression
}

func (al *ArrayLiteral) expressionNode()      {}
func (al *ArrayLiteral) TokenLiteral() string { return al.Token.Literal }
func (al *ArrayLiteral) String() string       { return "[" + join(al.Elements) + "]" }

type IndexExpression struct {
	Span
	Token token.Token // the '[' token
	Left  Expression
	Index Expression
}

func (ie *IndexExpression) expressionNode()      {}
func (ie *IndexExpression) TokenLiteral() string { return ie.Token.Literal }
func (ie *IndexExpression) String() string {
	return "(" + str(ie.Left) + "[" + str(ie.Index) + "])"
}

// HashPair is one key: value entry of a hash literal, in source order.
type HashPair struct {
	Key   Expression
	Value Expression
}

type HashLiteral struct {
	Span
	Token token.Token // the '{' token
	Pairs []HashPair
}

func (hl *HashLiteral) expressionNode()      {}
func (hl *HashLiteral) TokenLiteral() string { return hl.Token.Literal }
func (hl *HashLiteral) String() string {
	pairs := make([]string, len(hl.Pairs))
	for i, p := range hl.Pairs {
		pairs[i] = str(p.Key) + ": " + str(p.Value)
	}
	return "{" + strings.Join(pairs, ", ") + "}"
}

// str prints a node that may be nil.
func str(n Node) string {
	if n == nil {
		return ""
	}
	return n.String()
}

func join(exprs []Expression) string {
	parts := make([]string, len(exprs))
	for i, e := range exprs {
		parts[i] = str(e)
	}
	return strings.Join(parts, ", ")
}
