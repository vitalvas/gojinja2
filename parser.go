package gojinja2

import (
	"fmt"
	"strconv"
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
	case "endfor", "endif":
		return nil, nil
	default:
		return nil, p.error(fmt.Sprintf("unknown block type: %s", blockType))
	}

	if err != nil {
		return nil, err
	}

	p.expect(TokenBlockEnd)
	return stmt, nil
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

	p.expect(TokenBlockEnd)

	var body []Statement
	for {
		if p.current().Type == TokenBlockBegin {
			next := p.peek(1)
			if next.Type == TokenIdentifier && next.Value == "endfor" {
				p.advance()
				p.advance()
				break
			}
		}

		if p.isAtEnd() {
			return nil, p.error("unexpected EOF in for loop")
		}

		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			body = append(body, stmt)
		}
	}

	return &ForNode{
		Variables: varNames,
		Iterable:  iterable,
		Body:      body,
	}, nil
}

func (p *Parser) parseIf() (Statement, error) {
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}

	p.expect(TokenBlockEnd)

	var body []Statement
	var elifBranches []*ElifBranch
	var elseBody []Statement

	for {
		if p.current().Type == TokenBlockBegin {
			next := p.peek(1)
			if next.Type == TokenIdentifier {
				//nolint:gocritic // if-else chain is clearest for control flow parsing
				if next.Value == "endif" {
					p.advance()
					p.advance()
					break
				} else if next.Value == "elif" {
					p.advance()
					p.advance()

					elifCondition, err := p.parseExpression()
					if err != nil {
						return nil, err
					}

					p.expect(TokenBlockEnd)

					var elifBody []Statement
					for {
						if p.current().Type == TokenBlockBegin {
							next := p.peek(1)
							if next.Type == TokenIdentifier {
								if next.Value == "endif" || next.Value == "elif" || next.Value == "else" {
									break
								}
							}
						}

						if p.isAtEnd() {
							return nil, p.error("unexpected EOF in elif statement")
						}

						stmt, err := p.parseStatement()
						if err != nil {
							return nil, err
						}
						if stmt != nil {
							elifBody = append(elifBody, stmt)
						}
					}

					elifBranches = append(elifBranches, &ElifBranch{
						Condition: elifCondition,
						Body:      elifBody,
					})
					continue
				} else if next.Value == "else" {
					p.advance()
					p.advance()
					p.expect(TokenBlockEnd)

					for {
						if p.current().Type == TokenBlockBegin {
							next := p.peek(1)
							if next.Type == TokenIdentifier && next.Value == "endif" {
								p.advance()
								p.advance()
								break
							}
						}

						if p.isAtEnd() {
							return nil, p.error("unexpected EOF in if statement")
						}

						stmt, err := p.parseStatement()
						if err != nil {
							return nil, err
						}
						if stmt != nil {
							elseBody = append(elseBody, stmt)
						}
					}
					break
				}
			}
		}

		if p.isAtEnd() {
			return nil, p.error("unexpected EOF in if statement")
		}

		stmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		if stmt != nil {
			body = append(body, stmt)
		}
	}

	return &IfNode{
		Condition:  condition,
		Body:       body,
		ElifBranch: elifBranches,
		ElseBody:   elseBody,
	}, nil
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

	tok := p.current()
	if tok.Type == TokenEq || tok.Type == TokenNe ||
		tok.Type == TokenLt || tok.Type == TokenLe ||
		tok.Type == TokenGt || tok.Type == TokenGe ||
		tok.Type == TokenIn {
		op := tok.Value
		p.advance()
		right, err := p.parseAdditive()
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{Left: left, Operator: op, Right: right}
	}

	return left, nil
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
	expr, err := p.parseTest()
	if err != nil {
		return nil, err
	}

	for p.current().Type == TokenPipe {
		p.advance()

		if p.current().Type != TokenIdentifier {
			return nil, p.error("expected filter name")
		}
		filterName := p.current().Value
		p.advance()

		var args []Expression
		if p.current().Type == TokenLParen {
			p.advance()
			for p.current().Type != TokenRParen {
				arg, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)

				if p.current().Type == TokenComma {
					p.advance()
				}
			}
			p.expect(TokenRParen)
		}

		expr = &FilterExpr{
			Expression: expr,
			FilterName: filterName,
			Arguments:  args,
		}
	}

	return expr, nil
}

func (p *Parser) parseTest() (Expression, error) {
	expr, err := p.parsePostfix()
	if err != nil {
		return nil, err
	}

	if p.current().Type == TokenIs {
		p.advance()

		negated := false
		if p.current().Type == TokenNot {
			negated = true
			p.advance()
		}

		if p.current().Type != TokenIdentifier {
			return nil, p.error("expected test name")
		}
		testName := p.current().Value
		p.advance()

		var args []Expression
		if p.current().Type == TokenLParen {
			p.advance()
			for p.current().Type != TokenRParen {
				arg, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)

				if p.current().Type == TokenComma {
					p.advance()
				}
			}
			p.expect(TokenRParen)
		}

		expr = &TestExpr{
			Expression: expr,
			TestName:   testName,
			Arguments:  args,
			Negated:    negated,
		}
	}

	return expr, nil
}

func (p *Parser) parsePostfix() (Expression, error) {
	expr, err := p.parsePrimary()
	if err != nil {
		return nil, err
	}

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
			p.expect(TokenRBracket)
			expr = &IndexExpr{Object: expr, Index: index}

		case TokenLParen:
			p.advance()
			var args []Expression
			for p.current().Type != TokenRParen {
				arg, err := p.parseExpression()
				if err != nil {
					return nil, err
				}
				args = append(args, arg)

				if p.current().Type == TokenComma {
					p.advance()
				}
			}
			p.expect(TokenRParen)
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
		if tok.Value == "true" {
			return &LiteralExpr{Value: true}, nil
		}
		if tok.Value == "false" {
			return &LiteralExpr{Value: false}, nil
		}
		return &IdentifierExpr{Name: tok.Value}, nil

	case TokenString:
		p.advance()
		return &LiteralExpr{Value: tok.Value}, nil

	case TokenNumber:
		p.advance()
		if val, err := strconv.ParseInt(tok.Value, 10, 64); err == nil {
			return &LiteralExpr{Value: val}, nil
		}
		if val, err := strconv.ParseFloat(tok.Value, 64); err == nil {
			return &LiteralExpr{Value: val}, nil
		}
		return nil, p.error("invalid number")

	case TokenLParen:
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		p.expect(TokenRParen)
		return expr, nil

	case TokenLBracket:
		p.advance()
		var items []interface{}
		for p.current().Type != TokenRBracket {
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			items = append(items, expr)

			if p.current().Type == TokenComma {
				p.advance()
			}
		}
		p.expect(TokenRBracket)
		return &LiteralExpr{Value: items}, nil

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
