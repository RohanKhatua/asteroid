package parser

import (
	"asteroid/ast"
	"asteroid/lexer"
	"asteroid/token"
	"fmt"
	"strconv"
)

// Operator precedences, lowest first. A Pratt parser keeps parsing infix
// operators while the next one binds tighter than the one it started with.
const (
	_ int = iota
	LOWEST
	EQUALS      // ==
	LESSGREATER // > or <
	SUM         // +
	PRODUCT     // *
	PREFIX      // -X or !X
	CALL        // myFunction(X)
	INDEX       // array[index]
)

var precedences = map[token.TokenType]int{
	token.EQ:       EQUALS,
	token.NOT_EQ:   EQUALS,
	token.LT:       LESSGREATER,
	token.GT:       LESSGREATER,
	token.PLUS:     SUM,
	token.MINUS:    SUM,
	token.SLASH:    PRODUCT,
	token.ASTERISK: PRODUCT,
	token.LPAREN:   CALL,
	token.LBRACKET: INDEX,
}

type (
	prefixParseFn func() ast.Expression
	infixParseFn  func(ast.Expression) ast.Expression
)

// Error is a parser error with the span of the token it was found at.
type Error struct {
	Message string
	Start   int
	End     int
}

type Parser struct {
	l *lexer.Lexer

	curToken  token.Token
	peekToken token.Token
	errors    []Error

	prefixParseFns map[token.TokenType]prefixParseFn
	infixParseFns  map[token.TokenType]infixParseFn
}

func New(l *lexer.Lexer) *Parser {
	p := &Parser{l: l,
		errors: []Error{}}

	p.prefixParseFns = map[token.TokenType]prefixParseFn{
		token.IDENT:       p.parseIdentifier,
		token.INT:         p.parseIntegerLiteral,
		token.STRING:      p.parseStringLiteral,
		token.TRUE:        p.parseBoolean,
		token.FALSE:       p.parseBoolean,
		token.EXCLAMATION: p.parsePrefixExpression,
		token.MINUS:       p.parsePrefixExpression,
		token.LPAREN:      p.parseGroupedExpression,
		token.IF:          p.parseIfExpression,
		token.FUNCTION:    p.parseFunctionLiteral,
		token.LBRACKET:    p.parseArrayLiteral,
		token.LBRACE:      p.parseHashLiteral,
	}
	p.infixParseFns = map[token.TokenType]infixParseFn{
		token.LPAREN:   p.parseCallExpression,
		token.LBRACKET: p.parseIndexExpression,
	}
	for _, op := range []token.TokenType{token.PLUS, token.MINUS, token.SLASH, token.ASTERISK, token.EQ, token.NOT_EQ, token.LT, token.GT} {
		p.infixParseFns[op] = p.parseInfixExpression
	}

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

// Parses the program - constructs an AST and an array of statements
func (p *Parser) ParseProgram() *ast.Program {
	// construct the root node of an AST
	program := &ast.Program{}
	program.Statements = []ast.Statement{}

	// Iterate over every token until we reach EOF
	for p.curToken.Type != token.EOF {
		errs := len(p.errors)
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		} else if len(p.errors) > errs {
			// recover: skip the rest of the broken statement, so one mistake
			// is reported once rather than again for each leftover token
			for !p.curTokenIs(token.SEMICOLON) && !p.curTokenIs(token.EOF) {
				p.nextToken()
			}
		}
		if p.curTokenIs(token.EOF) {
			break
		}
		p.nextToken()
	}
	program.End = p.curToken.End

	return program
}

// parses a single statement. It returns a nil interface (not a typed nil
// pointer) when the statement fails to parse.
func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.LET:
		if s := p.parseLetStatement(); s != nil {
			return s
		}
	case token.RETURN:
		if s := p.parseReturnStatement(); s != nil {
			return s
		}
	default:
		if s := p.parseExpressionStatement(); s != nil {
			return s
		}
	}
	return nil
}

func (p *Parser) parseLetStatement() *ast.LetStatement {
	stmt := &ast.LetStatement{Token: p.curToken}
	stmt.Start = p.curToken.Start

	// check if next token is an identifier
	if !p.expectPeek(token.IDENT) {
		return nil
	}

	// if it is indeed an identifier
	stmt.Name = &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Span: span(p.curToken)}

	if !p.expectPeek(token.ASSIGN) {
		return nil
	}

	p.nextToken()
	stmt.Value = p.parseExpression(LOWEST)
	if stmt.Value == nil {
		return nil
	}

	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	stmt.End = p.curToken.End

	return stmt
}

func (p *Parser) parseReturnStatement() *ast.ReturnStatement {
	stmt := &ast.ReturnStatement{Token: p.curToken}
	stmt.Start = p.curToken.Start

	// a bare `return;`, or `return` before } or the end, returns null
	switch {
	case p.peekTokenIs(token.SEMICOLON):
		p.nextToken()
	case p.peekTokenIs(token.RBRACE) || p.peekTokenIs(token.EOF):
	default:
		p.nextToken()
		stmt.ReturnValue = p.parseExpression(LOWEST)
		if stmt.ReturnValue == nil {
			return nil
		}
		if p.peekTokenIs(token.SEMICOLON) {
			p.nextToken()
		}
	}
	stmt.End = p.curToken.End

	return stmt
}

func (p *Parser) parseExpressionStatement() *ast.ExpressionStatement {
	stmt := &ast.ExpressionStatement{Token: p.curToken}
	stmt.Start = p.curToken.Start

	stmt.Expression = p.parseExpression(LOWEST)
	if stmt.Expression == nil {
		return nil
	}

	// semicolons are optional after an expression statement, so `5 + 5` works in a REPL
	if p.peekTokenIs(token.SEMICOLON) {
		p.nextToken()
	}
	stmt.End = p.curToken.End

	return stmt
}

// parseExpression is the heart of the Pratt parser.
func (p *Parser) parseExpression(precedence int) ast.Expression {
	prefix := p.prefixParseFns[p.curToken.Type]
	if prefix == nil {
		p.noPrefixParseFnError(p.curToken)
		return nil
	}
	leftExp := prefix()

	for leftExp != nil && !p.peekTokenIs(token.SEMICOLON) && precedence < p.peekPrecedence() {
		infix := p.infixParseFns[p.peekToken.Type]
		if infix == nil {
			return leftExp
		}
		p.nextToken()
		leftExp = infix(leftExp)
	}

	return leftExp
}

func (p *Parser) parseIdentifier() ast.Expression {
	return &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Span: span(p.curToken)}
}

func (p *Parser) parseIntegerLiteral() ast.Expression {
	value, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.addError(p.curToken, fmt.Sprintf("Could not parse %q as an integer", p.curToken.Literal))
		return nil
	}
	return &ast.IntegerLiteral{Token: p.curToken, Value: value, Span: span(p.curToken)}
}

func (p *Parser) parseStringLiteral() ast.Expression {
	return &ast.StringLiteral{Token: p.curToken, Value: p.curToken.Literal, Span: span(p.curToken)}
}

func (p *Parser) parseBoolean() ast.Expression {
	return &ast.Boolean{Token: p.curToken, Value: p.curTokenIs(token.TRUE), Span: span(p.curToken)}
}

func (p *Parser) parsePrefixExpression() ast.Expression {
	expr := &ast.PrefixExpression{Token: p.curToken, Operator: p.curToken.Literal}
	expr.Start = p.curToken.Start

	p.nextToken()
	expr.Right = p.parseExpression(PREFIX)
	if expr.Right == nil {
		return nil
	}
	expr.End = p.curToken.End // includes a closing ) of a grouped right side

	return expr
}

func (p *Parser) parseInfixExpression(left ast.Expression) ast.Expression {
	expr := &ast.InfixExpression{Token: p.curToken, Operator: p.curToken.Literal, Left: left}
	expr.Start = left.Pos().Start

	precedence := p.curPrecedence()
	p.nextToken()
	expr.Right = p.parseExpression(precedence)
	if expr.Right == nil {
		return nil
	}
	expr.End = p.curToken.End // includes a closing ) of a grouped right side

	return expr
}

func (p *Parser) parseGroupedExpression() ast.Expression {
	p.nextToken()

	expr := p.parseExpression(LOWEST)
	if expr == nil || !p.expectPeek(token.RPAREN) {
		return nil
	}

	return expr
}

func (p *Parser) parseIfExpression() ast.Expression {
	expr := &ast.IfExpression{Token: p.curToken}
	expr.Start = p.curToken.Start

	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	p.nextToken()
	expr.Condition = p.parseExpression(LOWEST)
	if expr.Condition == nil || !p.expectPeek(token.RPAREN) || !p.expectPeek(token.LBRACE) {
		return nil
	}
	expr.Consequence = p.parseBlockStatement()

	if p.peekTokenIs(token.ELSE) {
		p.nextToken()
		if !p.expectPeek(token.LBRACE) {
			return nil
		}
		expr.Alternative = p.parseBlockStatement()
	}
	expr.End = p.curToken.End

	return expr
}

// parseBlockStatement parses from { to the matching }, leaving curToken on }.
func (p *Parser) parseBlockStatement() *ast.BlockStatement {
	block := &ast.BlockStatement{Token: p.curToken, Statements: []ast.Statement{}}
	block.Start = p.curToken.Start

	p.nextToken()
	for !p.curTokenIs(token.RBRACE) && !p.curTokenIs(token.EOF) {
		if stmt := p.parseStatement(); stmt != nil {
			block.Statements = append(block.Statements, stmt)
		}
		p.nextToken()
	}
	if p.curTokenIs(token.EOF) {
		p.addError(p.curToken, "Expected '}' to close the block, got end of input")
	}
	block.End = p.curToken.End

	return block
}

func (p *Parser) parseFunctionLiteral() ast.Expression {
	fn := &ast.FunctionLiteral{Token: p.curToken}
	fn.Start = p.curToken.Start

	if !p.expectPeek(token.LPAREN) {
		return nil
	}
	params, ok := p.parseFunctionParameters()
	if !ok || !p.expectPeek(token.LBRACE) {
		return nil
	}
	fn.Parameters = params
	fn.Body = p.parseBlockStatement()
	fn.End = p.curToken.End

	return fn
}

func (p *Parser) parseFunctionParameters() ([]*ast.Identifier, bool) {
	params := []*ast.Identifier{}

	if p.peekTokenIs(token.RPAREN) {
		p.nextToken()
		return params, true
	}

	if !p.expectPeek(token.IDENT) {
		return nil, false
	}
	params = append(params, &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Span: span(p.curToken)})

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		if !p.expectPeek(token.IDENT) {
			return nil, false
		}
		params = append(params, &ast.Identifier{Token: p.curToken, Value: p.curToken.Literal, Span: span(p.curToken)})
	}

	if !p.expectPeek(token.RPAREN) {
		return nil, false
	}

	return params, true
}

func (p *Parser) parseCallExpression(function ast.Expression) ast.Expression {
	call := &ast.CallExpression{Token: p.curToken, Function: function}
	call.Start = function.Pos().Start
	args, ok := p.parseExpressionList(token.RPAREN)
	if !ok {
		return nil
	}
	call.Arguments = args
	call.End = p.curToken.End
	return call
}

func (p *Parser) parseArrayLiteral() ast.Expression {
	array := &ast.ArrayLiteral{Token: p.curToken}
	array.Start = p.curToken.Start
	elems, ok := p.parseExpressionList(token.RBRACKET)
	if !ok {
		return nil
	}
	array.Elements = elems
	array.End = p.curToken.End
	return array
}

// parseExpressionList parses comma-separated expressions up to the end token.
func (p *Parser) parseExpressionList(end token.TokenType) ([]ast.Expression, bool) {
	list := []ast.Expression{}

	if p.peekTokenIs(end) {
		p.nextToken()
		return list, true
	}

	p.nextToken()
	e := p.parseExpression(LOWEST)
	if e == nil {
		return nil, false
	}
	list = append(list, e)

	for p.peekTokenIs(token.COMMA) {
		p.nextToken()
		p.nextToken()
		e := p.parseExpression(LOWEST)
		if e == nil {
			return nil, false
		}
		list = append(list, e)
	}

	if !p.expectPeek(end) {
		return nil, false
	}

	return list, true
}

func (p *Parser) parseIndexExpression(left ast.Expression) ast.Expression {
	expr := &ast.IndexExpression{Token: p.curToken, Left: left}
	expr.Start = left.Pos().Start

	p.nextToken()
	expr.Index = p.parseExpression(LOWEST)
	if expr.Index == nil || !p.expectPeek(token.RBRACKET) {
		return nil
	}
	expr.End = p.curToken.End

	return expr
}

func (p *Parser) parseHashLiteral() ast.Expression {
	hash := &ast.HashLiteral{Token: p.curToken}
	hash.Start = p.curToken.Start

	for !p.peekTokenIs(token.RBRACE) {
		p.nextToken()
		key := p.parseExpression(LOWEST)
		if key == nil || !p.expectPeek(token.COLON) {
			return nil
		}
		p.nextToken()
		value := p.parseExpression(LOWEST)
		if value == nil {
			return nil
		}
		hash.Pairs = append(hash.Pairs, ast.HashPair{Key: key, Value: value})

		if !p.peekTokenIs(token.RBRACE) && !p.expectPeek(token.COMMA) {
			return nil
		}
	}

	if !p.expectPeek(token.RBRACE) {
		return nil
	}
	hash.End = p.curToken.End

	return hash
}

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}

func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}

func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		// if the next token's type does not match our expectation - we add it to the list of errors.
		p.peekError(t)
		return false
	}
}

func (p *Parser) peekPrecedence() int {
	if p, ok := precedences[p.peekToken.Type]; ok {
		return p
	}
	return LOWEST
}

func (p *Parser) curPrecedence() int {
	if p, ok := precedences[p.curToken.Type]; ok {
		return p
	}
	return LOWEST
}

// Helper fucntions to get all the errors encountered by the parser
func (p *Parser) Errors() []string {
	msgs := make([]string, len(p.errors))
	for i, e := range p.errors {
		msgs[i] = e.Message
	}
	return msgs
}

// ErrorDetails returns the errors with the source span each was found at.
func (p *Parser) ErrorDetails() []Error {
	return p.errors
}

// peek error accepts the wrong token that was seen and adds an error
func (p *Parser) peekError(t token.TokenType) {
	msg := fmt.Sprintf("Expected next token to be '%s' got '%s' instead", t, p.peekToken.Type)
	p.addError(p.peekToken, msg)
}

func (p *Parser) noPrefixParseFnError(t token.Token) {
	what := "'" + string(t.Type) + "'"
	if t.Type == token.ILLEGAL {
		what = fmt.Sprintf("illegal character %q", t.Literal)
	}
	p.addError(t, fmt.Sprintf("Unexpected %s: no expression starts with it", what))
}

func (p *Parser) addError(t token.Token, msg string) {
	p.errors = append(p.errors, Error{Message: msg, Start: t.Start, End: t.End})
}

func span(t token.Token) ast.Span {
	return ast.Span{Start: t.Start, End: t.End}
}
