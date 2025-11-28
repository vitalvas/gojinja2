package jinja2

import (
	"fmt"
	"strings"
	"unicode"
)

type Lexer struct {
	input               string
	pos                 int
	line                int
	col                 int
	stripNextTextLeft   bool
	blockStartString    string
	blockEndString      string
	variableStartString string
	variableEndString   string
	commentStartString  string
	commentEndString    string
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:               input,
		pos:                 0,
		line:                1,
		col:                 1,
		blockStartString:    "{%",
		blockEndString:      "%}",
		variableStartString: "{{",
		variableEndString:   "}}",
		commentStartString:  "{#",
		commentEndString:    "#}",
	}
}

func (l *Lexer) SetDelimiters(blockStart, blockEnd, varStart, varEnd, commentStart, commentEnd string) {
	l.blockStartString = blockStart
	l.blockEndString = blockEnd
	l.variableStartString = varStart
	l.variableEndString = varEnd
	l.commentStartString = commentStart
	l.commentEndString = commentEnd
}

func (l *Lexer) Tokenize() ([]Token, error) {
	var tokens []Token

	for l.pos < len(l.input) {
		//nolint:gocritic // if-else chain is appropriate for lexer tokenization
		if l.match(l.variableStartString) {
			leftStrip := l.peek() == '-'
			if leftStrip {
				l.advance(1)
				l.stripPreviousTextRight(&tokens)
			}
			tokens = append(tokens, l.makeToken(TokenVariableBegin, l.variableStartString))

			exprTokens := l.scanExpression(l.variableEndString)
			tokens = append(tokens, exprTokens...)

			rightStrip := false
			if l.peek() == '-' {
				rightStrip = true
				l.advance(1)
			}
			if !l.match(l.variableEndString) {
				return nil, l.error(fmt.Sprintf("expected '%s'", l.variableEndString))
			}
			tokens = append(tokens, l.makeToken(TokenVariableEnd, l.variableEndString))

			if rightStrip {
				l.markNextTextLeftStrip()
			}
		} else if l.match(l.blockStartString) {
			leftStrip := l.peek() == '-'
			if leftStrip {
				l.advance(1)
				l.stripPreviousTextRight(&tokens)
			}
			tokens = append(tokens, l.makeToken(TokenBlockBegin, l.blockStartString))

			exprTokens := l.scanExpression(l.blockEndString)
			tokens = append(tokens, exprTokens...)

			rightStrip := false
			if l.peek() == '-' {
				rightStrip = true
				l.advance(1)
			}
			if !l.match(l.blockEndString) {
				return nil, l.error(fmt.Sprintf("expected '%s'", l.blockEndString))
			}
			tokens = append(tokens, l.makeToken(TokenBlockEnd, l.blockEndString))

			if rightStrip {
				l.markNextTextLeftStrip()
			}
		} else if l.match(l.commentStartString) {
			leftStrip := l.peek() == '-'
			if leftStrip {
				l.advance(1)
				l.stripPreviousTextRight(&tokens)
			}
			rightStrip := l.scanComment()
			if rightStrip {
				l.markNextTextLeftStrip()
			}
		} else {
			text := l.scanText()
			if text != "" {
				tokens = append(tokens, l.makeToken(TokenText, text))
			}
		}
	}

	tokens = append(tokens, l.makeToken(TokenEOF, ""))
	return tokens, nil
}

func (l *Lexer) scanText() string {
	start := l.pos
	for l.pos < len(l.input) {
		if l.peek2(l.variableStartString) || l.peek2(l.blockStartString) || l.peek2(l.commentStartString) {
			break
		}
		l.advance(1)
	}
	text := l.input[start:l.pos]

	if l.stripNextTextLeft {
		text = strings.TrimLeft(text, " \t\r\n")
		l.stripNextTextLeft = false
	}

	return text
}

func (l *Lexer) scanComment() bool {
	rightStrip := false
	for l.pos < len(l.input) {
		if l.peek() == '-' && l.pos+1+len(l.commentEndString) <= len(l.input) && l.input[l.pos+1:l.pos+1+len(l.commentEndString)] == l.commentEndString {
			rightStrip = true
			l.advance(1)
		}
		if l.match(l.commentEndString) {
			return rightStrip
		}
		l.advance(1)
	}
	return rightStrip
}

//nolint:gocyclo // lexer expression scanner requires handling many token types
func (l *Lexer) scanExpression(terminator string) []Token {
	var tokens []Token
	l.skipWhitespace()

	for l.pos < len(l.input) && !l.peek2(terminator) {
		l.skipWhitespace()
		if l.peek2(terminator) {
			break
		}

		if l.peek() == '-' && l.pos+len(terminator)+1 <= len(l.input) && l.input[l.pos+1:l.pos+1+len(terminator)] == terminator {
			break
		}

		ch := l.peek()
		switch {
		case ch == '"' || ch == '\'':
			tokens = append(tokens, l.scanString())
		case unicode.IsDigit(rune(ch)):
			tokens = append(tokens, l.scanNumber())
		case unicode.IsLetter(rune(ch)) || ch == '_':
			tokens = append(tokens, l.scanIdentifierOrKeyword())
		case ch == '.':
			tokens = append(tokens, l.makeToken(TokenDot, "."))
			l.advance(1)
		case ch == ',':
			tokens = append(tokens, l.makeToken(TokenComma, ","))
			l.advance(1)
		case ch == '|':
			tokens = append(tokens, l.makeToken(TokenPipe, "|"))
			l.advance(1)
		case ch == ':':
			tokens = append(tokens, l.makeToken(TokenColon, ":"))
			l.advance(1)
		case ch == '(':
			tokens = append(tokens, l.makeToken(TokenLParen, "("))
			l.advance(1)
		case ch == ')':
			tokens = append(tokens, l.makeToken(TokenRParen, ")"))
			l.advance(1)
		case ch == '[':
			tokens = append(tokens, l.makeToken(TokenLBracket, "["))
			l.advance(1)
		case ch == ']':
			tokens = append(tokens, l.makeToken(TokenRBracket, "]"))
			l.advance(1)
		case ch == '+':
			tokens = append(tokens, l.makeToken(TokenPlus, "+"))
			l.advance(1)
		case ch == '-':
			tokens = append(tokens, l.makeToken(TokenMinus, "-"))
			l.advance(1)
		case ch == '*':
			tokens = append(tokens, l.makeToken(TokenMul, "*"))
			l.advance(1)
		case ch == '/':
			tokens = append(tokens, l.makeToken(TokenDiv, "/"))
			l.advance(1)
		case ch == '%':
			tokens = append(tokens, l.makeToken(TokenMod, "%"))
			l.advance(1)
		case ch == '=' && l.peek2Str("=="):
			tokens = append(tokens, l.makeToken(TokenEq, "=="))
			l.advance(2)
		case ch == '!':
			tokens = append(tokens, l.makeToken(TokenNe, "!="))
			l.advance(2)
		case ch == '<' && l.peek2Str("<="):
			tokens = append(tokens, l.makeToken(TokenLe, "<="))
			l.advance(2)
		case ch == '<':
			tokens = append(tokens, l.makeToken(TokenLt, "<"))
			l.advance(1)
		case ch == '>' && l.peek2Str(">="):
			tokens = append(tokens, l.makeToken(TokenGe, ">="))
			l.advance(2)
		case ch == '>':
			tokens = append(tokens, l.makeToken(TokenGt, ">"))
			l.advance(1)
		case ch == '=':
			tokens = append(tokens, l.makeToken(TokenAssign, "="))
			l.advance(1)
		default:
			l.advance(1)
		}
		l.skipWhitespace()
	}

	return tokens
}

func (l *Lexer) scanString() Token {
	quote := l.peek()
	l.advance(1)
	start := l.pos

	for l.pos < len(l.input) && l.peek() != quote {
		if l.peek() == '\\' {
			l.advance(2)
		} else {
			l.advance(1)
		}
	}

	value := l.input[start:l.pos]
	value = strings.ReplaceAll(value, "\\n", "\n")
	value = strings.ReplaceAll(value, "\\t", "\t")
	value = strings.ReplaceAll(value, "\\\"", "\"")
	value = strings.ReplaceAll(value, "\\'", "'")

	l.advance(1)
	return l.makeToken(TokenString, value)
}

func (l *Lexer) scanNumber() Token {
	start := l.pos
	for l.pos < len(l.input) && (unicode.IsDigit(rune(l.peek())) || l.peek() == '.') {
		l.advance(1)
	}
	return l.makeToken(TokenNumber, l.input[start:l.pos])
}

func (l *Lexer) scanIdentifierOrKeyword() Token {
	start := l.pos
	for l.pos < len(l.input) && (unicode.IsLetter(rune(l.peek())) || unicode.IsDigit(rune(l.peek())) || l.peek() == '_') {
		l.advance(1)
	}
	value := l.input[start:l.pos]

	tokenType := l.keywordType(value)
	return l.makeToken(tokenType, value)
}

func (l *Lexer) keywordType(value string) TokenType {
	keywords := map[string]TokenType{
		"and": TokenAnd,
		"or":  TokenOr,
		"not": TokenNot,
		"in":  TokenIn,
		"is":  TokenIs,
	}
	if tt, ok := keywords[value]; ok {
		return tt
	}
	return TokenIdentifier
}

func (l *Lexer) skipWhitespace() {
	for l.pos < len(l.input) && unicode.IsSpace(rune(l.peek())) {
		l.advance(1)
	}
}

func (l *Lexer) stripPreviousTextRight(tokens *[]Token) {
	if len(*tokens) == 0 {
		return
	}

	lastToken := &(*tokens)[len(*tokens)-1]
	if lastToken.Type == TokenText {
		lastToken.Value = strings.TrimRight(lastToken.Value, " \t\r\n")
	}
}

func (l *Lexer) markNextTextLeftStrip() {
	l.stripNextTextLeft = true
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) peek2(s string) bool {
	if l.pos+len(s) > len(l.input) {
		return false
	}
	return l.input[l.pos:l.pos+len(s)] == s
}

func (l *Lexer) peek2Str(s string) bool {
	return l.peek2(s)
}

func (l *Lexer) match(s string) bool {
	if l.peek2(s) {
		l.advance(len(s))
		return true
	}
	return false
}

func (l *Lexer) advance(n int) {
	for i := 0; i < n && l.pos < len(l.input); i++ {
		if l.input[l.pos] == '\n' {
			l.line++
			l.col = 1
		} else {
			l.col++
		}
		l.pos++
	}
}

func (l *Lexer) makeToken(tokenType TokenType, value string) Token {
	return Token{
		Type:  tokenType,
		Value: value,
		Line:  l.line,
		Col:   l.col,
	}
}

func (l *Lexer) error(msg string) error {
	return fmt.Errorf("lexer error at line %d, col %d: %s", l.line, l.col, msg)
}
