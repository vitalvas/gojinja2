package gojinja2

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Parser struct {
	tokens []Token
	pos    int
}

func NewParser(tokens []Token) *Parser {
	return &Parser{
		tokens: tokens,
		pos:    0,
	}
}

func (p *Parser) Parse() (*ASTTemplate, error) {
	var nodes []Statement

	for !p.isAtEnd() {
		node, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if node != nil {
			nodes = append(nodes, node)
		}
	}

	return &ASTTemplate{Nodes: nodes}, nil
}

func (p *Parser) parseStatement() (Statement, error) {
	tok := p.current()

	switch tok.Type {
	case TokenText:
		p.advance()
		return &TextNode{Text: tok.Value}, nil

	case TokenVariableBegin:
		return p.parseVariable()

	case TokenBlockBegin:
		return p.parseBlock()

	case TokenEOF:
		return nil, nil

	default:
		return nil, p.error(fmt.Sprintf("unexpected token: %s", tok.Type))
	}
}

func (p *Parser) parseVariable() (Statement, error) {
	if err := p.expect(TokenVariableBegin); err != nil {
		return nil, err
	}

	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	if err := p.expect(TokenVariableEnd); err != nil {
		return nil, err
	}

	return &VariableNode{Expression: expr}, nil
}

func (p *Parser) parseBlock() (Statement, error) {
	if err := p.expect(TokenBlockBegin); err != nil {
		return nil, err
	}

	tok := p.current()
	if tok.Type != TokenIdentifier {
		return nil, p.error("expected block type identifier")
	}

	blockType := tok.Value
	p.advance()

	var stmt Statement
	var err error

	switch blockType {
	case "for":
		stmt, err = p.parseFor()
	case "if":
		stmt, err = p.parseIf()
	case "set":
		stmt, err = p.parseSet()
	case "include":
		stmt, err = p.parseInclude()
	case "endfor", "endif", "else", "elif":
		return nil, p.error(fmt.Sprintf("unexpected block: %s", blockType))
	default:
		return nil, p.error(fmt.Sprintf("unknown block type: %s", blockType))
	}

	if err != nil {
		return nil, err
	}

	return stmt, p.expect(TokenBlockEnd)
}

func (p *Parser) parseFor() (Statement, error) {
	// Parse variable names (supports tuple unpacking like: key, value)
	var varNames []string

	for {
		if p.current().Type != TokenIdentifier {
			return nil, p.error("expected variable name")
		}
		varNames = append(varNames, p.current().Value)
		p.advance()

		// Check if there's a comma for tuple unpacking
		if p.current().Type == TokenComma {
			p.advance()
			continue
		}
		break
	}

	if p.current().Type != TokenIn {
		return nil, p.error("expected 'in'")
	}
	p.advance()

	iterable, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	body, _, err := p.parseBody("for loop", "endfor")
	if err != nil {
		return nil, err
	}

	return &ForNode{
		Variables: varNames,
		Iterable:  iterable,
		Body:      body,
	}, nil
}

// parseBody consumes the header end and reads up to a matching branch or end tag.
func (p *Parser) parseBody(label string, ends ...string) ([]Statement, string, error) {
	if err := p.expect(TokenBlockEnd); err != nil {
		return nil, "", err
	}
	var body []Statement
	for !p.isAtEnd() {
		if p.current().Type == TokenBlockBegin {
			next := p.peek(1)
			if next.Type == TokenIdentifier && slices.Contains(ends, next.Value) {
				p.advance()
				p.advance()
				return body, next.Value, nil
			}
		}
		stmt, err := p.parseStatement()
		if err != nil {
			return nil, "", err
		}
		body = append(body, stmt)
	}
	return nil, "", p.error(fmt.Sprintf("unexpected EOF in %s", label))
}

func (p *Parser) parseIf() (Statement, error) {
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	body, branch, err := p.parseBody("if statement", "elif", "else", "endif")
	if err != nil {
		return nil, err
	}
	node := &IfNode{Condition: condition, Body: body}
	for branch == "elif" {
		condition, err = p.parseExpression()
		if err != nil {
			return nil, err
		}
		body, branch, err = p.parseBody("elif statement", "elif", "else", "endif")
		if err != nil {
			return nil, err
		}
		node.ElifBranch = append(node.ElifBranch, &ElifBranch{Condition: condition, Body: body})
	}
	if branch == "else" {
		node.ElseBody, _, err = p.parseBody("if statement", "endif")
		if err != nil {
			return nil, err
		}
	}
	return node, nil
}

func (p *Parser) parseSet() (Statement, error) {
	if p.current().Type != TokenIdentifier {
		return nil, p.error("expected variable name")
	}
	varName := p.current().Value
	p.advance()

	if p.current().Type != TokenAssign {
		return nil, p.error("expected '='")
	}
	p.advance()

	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	return &SetNode{
		Variable: varName,
		Value:    value,
	}, nil
}

func (p *Parser) parseInclude() (Statement, error) {
	template, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	return &IncludeNode{
		Template: template,
	}, nil
}

func (p *Parser) parseExpression() (Expression, error) {
	return p.parseOr()
}

func (p *Parser) parseOr() (Expression, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}

	for p.current().Type == TokenOr {
		op := p.current().Value
		p.advance()
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Operator: op, Right: right}
	}

	return left, nil
}

func (p *Parser) parseAnd() (Expression, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}

	for p.current().Type == TokenAnd {
		op := p.current().Value
		p.advance()
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Operator: op, Right: right}
	}

	return left, nil
}

func (p *Parser) parseNot() (Expression, error) {
	if p.current().Type == TokenNot {
		p.advance()
		operand, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Operator: "not", Operand: operand}, nil
	}
	return p.parseComparison()
}

func (p *Parser) parseComparison() (Expression, error) {
	left, err := p.parseAdditive()
	if err != nil {
		return nil, err
	}

	var chain ComparisonExpr
	for {
		tok := p.current()
		switch tok.Type {
		case TokenNot:
			if p.peek(1).Type != TokenIn {
				return finishComparison(left, &chain), nil
			}
			p.advance()
			tok.Value = "not in"
		case TokenEq, TokenNe, TokenLt, TokenLe, TokenGt, TokenGe, TokenIn:
		default:
			return finishComparison(left, &chain), nil
		}
		p.advance()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		chain.Steps = append(chain.Steps, ComparisonStep{Operator: tok.Value, Right: right})
	}
}

func finishComparison(left Expression, chain *ComparisonExpr) Expression {
	switch len(chain.Steps) {
	case 0:
		return left
	case 1:
		return &BinaryExpr{Left: left, Operator: chain.Steps[0].Operator, Right: chain.Steps[0].Right}
	default:
		chain.Left = left
		return chain
	}
}

func (p *Parser) parseAdditive() (Expression, error) {
	left, err := p.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()
		if tok.Type != TokenPlus && tok.Type != TokenMinus {
			break
		}
		op := tok.Value
		p.advance()
		right, err := p.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Operator: op, Right: right}
	}

	return left, nil
}

func (p *Parser) parseMultiplicative() (Expression, error) {
	left, err := p.parseFilter()
	if err != nil {
		return nil, err
	}

	for {
		tok := p.current()
		if tok.Type != TokenMul && tok.Type != TokenDiv && tok.Type != TokenMod {
			break
		}
		op := tok.Value
		p.advance()
		right, err := p.parseFilter()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Operator: op, Right: right}
	}

	return left, nil
}

func (p *Parser) parseFilter() (Expression, error) {
	expr, err := p.parseSigned()
	if err != nil {
		return nil, err
	}
	for p.current().Type == TokenIs || p.current().Type == TokenPipe {
		isTest := p.current().Type == TokenIs
		p.advance()
		negated := isTest && p.current().Type == TokenNot
		if negated {
			p.advance()
		}
		if p.current().Type != TokenIdentifier {
			if isTest {
				return nil, p.error("expected test name")
			}
			return nil, p.error("expected filter name")
		}
		name := p.current().Value
		p.advance()
		var args []Expression
		if p.current().Type == TokenLParen {
			args, err = p.parseArguments(TokenRParen)
			if err != nil {
				return nil, err
			}
		}
		if isTest {
			expr = &TestExpr{Expression: expr, TestName: name, Arguments: args, Negated: negated}
		} else {
			expr = &FilterExpr{Expression: expr, FilterName: name, Arguments: args}
		}
		expr, err = p.parsePostfix(expr)
		if err != nil {
			return nil, err
		}
	}
	return expr, nil
}

func (p *Parser) parseSigned() (Expression, error) {
	if tok := p.current(); tok.Type == TokenMinus || tok.Type == TokenPlus {
		p.advance()
		if tok.Type == TokenMinus && p.current().Type == TokenNumber && p.current().Value == "9223372036854775808" {
			p.advance()
			return &LiteralExpr{Value: int64(-1 << 63)}, nil
		}
		operand, err := p.parseSigned()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{Operator: tok.Value, Operand: operand}, nil
	}
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}
	return p.parsePostfix(expr)
}

func (p *Parser) parseArguments(end TokenType) ([]Expression, error) {
	p.advance()
	var args []Expression
	for p.current().Type != end {
		arg, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		args = append(args, arg)
		if p.current().Type == end {
			break
		}
		if err := p.expect(TokenComma); err != nil {
			return nil, err
		}
	}
	p.advance()
	return args, nil
}

func (p *Parser) parsePostfix(expr Expression) (Expression, error) {

	for {
		tok := p.current()
		switch tok.Type {
		case TokenDot:
			p.advance()
			if p.current().Type != TokenIdentifier {
				return nil, p.error("expected attribute name")
			}
			attr := p.current().Value
			p.advance()
			expr = &AttributeExpr{Object: expr, Attribute: attr}

		case TokenLBracket:
			p.advance()
			index, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			if err := p.expect(TokenRBracket); err != nil {
				return nil, err
			}
			expr = &IndexExpr{Object: expr, Index: index}

		case TokenLParen:
			args, err := p.parseArguments(TokenRParen)
			if err != nil {
				return nil, err
			}
			expr = &CallExpr{Callee: expr, Arguments: args}

		default:
			return expr, nil
		}
	}
}

func (p *Parser) parsePrimary() (Expression, error) {
	tok := p.current()

	switch tok.Type {
	case TokenIdentifier:
		p.advance()
		switch tok.Value {
		case "true", "True":
			return &LiteralExpr{Value: true}, nil
		case "false", "False":
			return &LiteralExpr{Value: false}, nil
		case "none", "None":
			return &LiteralExpr{}, nil
		}
		return &IdentifierExpr{Name: tok.Value}, nil

	case TokenString:
		p.advance()
		return &LiteralExpr{Value: tok.Value}, nil

	case TokenNumber:
		p.advance()
		if strings.ContainsAny(tok.Value, ".eE") {
			if val, err := strconv.ParseFloat(tok.Value, 64); err == nil {
				return &LiteralExpr{Value: val}, nil
			}
		} else if val, err := strconv.ParseInt(tok.Value, 10, 64); err == nil {
			return &LiteralExpr{Value: val}, nil
		}
		return nil, p.error("invalid number")

	case TokenLParen:
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return expr, p.expect(TokenRParen)

	case TokenLBracket:
		items, err := p.parseArguments(TokenRBracket)
		if err != nil {
			return nil, err
		}
		return &ListExpr{Items: items}, nil

	default:
		return nil, p.error(fmt.Sprintf("unexpected token in expression: %s", tok.Type))
	}
}

func (p *Parser) current() Token {
	if p.pos >= len(p.tokens) {
		return Token{Type: TokenEOF}
	}
	return p.tokens[p.pos]
}

func (p *Parser) peek(offset int) Token {
	pos := p.pos + offset
	if pos >= len(p.tokens) {
		return Token{Type: TokenEOF}
	}
	return p.tokens[pos]
}

func (p *Parser) advance() {
	if p.pos < len(p.tokens) {
		p.pos++
	}
}

func (p *Parser) expect(tokenType TokenType) error {
	if p.current().Type != tokenType {
		return p.error(fmt.Sprintf("expected %s, got %s", tokenType, p.current().Type))
	}
	p.advance()
	return nil
}

func (p *Parser) isAtEnd() bool {
	return p.current().Type == TokenEOF
}

func (p *Parser) error(msg string) error {
	tok := p.current()
	return fmt.Errorf("parse error at line %d, col %d: %s", tok.Line, tok.Col, msg)
}
