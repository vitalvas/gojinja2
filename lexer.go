package gojinja2

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Lexer struct {
	input      string
	pos        int
	line       int
	col        int
	delimiters Delimiters
}

var defaultDelimiters = Delimiters{
	BlockStart:    "{%",
	BlockEnd:      "%}",
	VariableStart: "{{",
	VariableEnd:   "}}",
	CommentStart:  "{#",
	CommentEnd:    "#}",
}

func NewLexer(input string) *Lexer {
	return &Lexer{input: input, line: 1, col: 1, delimiters: defaultDelimiters}
}

// Delimiters configures the start and end markers the lexer recognizes for
// block, variable, and comment constructs.
type Delimiters struct {
	BlockStart    string
	BlockEnd      string
	VariableStart string
	VariableEnd   string
	CommentStart  string
	CommentEnd    string
}

func (l *Lexer) SetDelimiters(d Delimiters) {
	l.delimiters = d
}

// opener returns the longest matching marker when delimiters share a prefix.
func (l *Lexer) opener() string {
	var start string
	for _, marker := range [...]string{l.delimiters.VariableStart, l.delimiters.BlockStart, l.delimiters.CommentStart} {
		if len(marker) > len(start) && l.peek2(marker) {
			start = marker
		}
	}
	return start
}

func (l *Lexer) Tokenize() ([]Token, error) {
	d := l.delimiters
	if d.BlockStart == "" || d.BlockEnd == "" || d.VariableStart == "" || d.VariableEnd == "" || d.CommentStart == "" || d.CommentEnd == "" {
		return nil, l.error("delimiters must be non-empty")
	}
	if d.BlockStart == d.VariableStart || d.BlockStart == d.CommentStart || d.VariableStart == d.CommentStart {
		return nil, l.error("opening delimiters must be distinct")
	}
	var tokens []Token
	for l.pos < len(l.input) {
		start := l.opener()
		if start == "" {
			tok := l.makeToken(TokenText, "")
			begin := l.pos
			for l.pos < len(l.input) && start == "" {
				l.advance(1)
				start = l.opener()
			}
			tok.Value = l.input[begin:l.pos]
			if start != "" && strings.HasPrefix(l.input[l.pos+len(start):], "-") {
				tok.Value = strings.TrimRightFunc(tok.Value, unicode.IsSpace)
			}
			if tok.Value != "" {
				tokens = append(tokens, tok)
			}
			continue
		}

		begin, end, terminator := TokenVariableBegin, TokenVariableEnd, d.VariableEnd
		if start == d.BlockStart {
			begin, end, terminator = TokenBlockBegin, TokenBlockEnd, d.BlockEnd
		}
		tok := l.makeToken(begin, start)
		l.advance(len(start))
		l.match("-")
		if start == d.CommentStart {
			n := strings.Index(l.input[l.pos:], d.CommentEnd)
			if n < 0 {
				return nil, l.error("unterminated comment")
			}
			trim := n > 0 && l.input[l.pos+n-1] == '-'
			l.advance(n + len(d.CommentEnd))
			if trim {
				l.skipWhitespace()
			}
			continue
		}
		tokens = append(tokens, tok)
		var err error
		tokens, err = l.scanExpression(terminator, tokens)
		if err != nil {
			return nil, err
		}
		trim := !l.peek2(terminator) && l.match("-")
		tok = l.makeToken(end, terminator)
		if !l.match(terminator) {
			return nil, l.error(fmt.Sprintf("expected '%s'", terminator))
		}
		tokens = append(tokens, tok)
		if trim {
			l.skipWhitespace()
		}
	}
	return append(tokens, l.makeToken(TokenEOF, "")), nil
}

//nolint:gocyclo // each token kind has a distinct lexical rule
func (l *Lexer) scanExpression(terminator string, tokens []Token) ([]Token, error) {
	var closers []byte
	for {
		l.skipWhitespace()
		if l.pos == len(l.input) {
			break
		}
		nestedClose := len(closers) > 0 && l.peek() == closers[len(closers)-1]
		if !nestedClose && (l.peek2(terminator) || l.peek() == '-' && strings.HasPrefix(l.input[l.pos+1:], terminator)) {
			break
		}
		if nestedClose {
			closers = closers[:len(closers)-1]
		}
		r, _ := utf8.DecodeRuneInString(l.input[l.pos:])
		ch := l.peek()
		switch {
		case ch == '"' || ch == '\'':
			tok, err := l.scanString()
			if err != nil {
				return nil, err
			}
			tokens = append(tokens, tok)
		case ch >= '0' && ch <= '9':
			tokens = append(tokens, l.scanNumber())
		case unicode.IsLetter(r) || ch == '_':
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
			closers = append(closers, ')')
			tokens = append(tokens, l.makeToken(TokenLParen, "("))
			l.advance(1)
		case ch == ')':
			tokens = append(tokens, l.makeToken(TokenRParen, ")"))
			l.advance(1)
		case ch == '[':
			closers = append(closers, ']')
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
		case ch == '=' && l.peek2("=="):
			tokens = append(tokens, l.makeToken(TokenEq, "=="))
			l.advance(2)
		case l.peek2("!="):
			tokens = append(tokens, l.makeToken(TokenNe, "!="))
			l.advance(2)
		case ch == '<' && l.peek2("<="):
			tokens = append(tokens, l.makeToken(TokenLe, "<="))
			l.advance(2)
		case ch == '<':
			tokens = append(tokens, l.makeToken(TokenLt, "<"))
			l.advance(1)
		case ch == '>' && l.peek2(">="):
			tokens = append(tokens, l.makeToken(TokenGe, ">="))
			l.advance(2)
		case ch == '>':
			tokens = append(tokens, l.makeToken(TokenGt, ">"))
			l.advance(1)
		case ch == '=':
			tokens = append(tokens, l.makeToken(TokenAssign, "="))
			l.advance(1)
		default:
			return nil, l.error(fmt.Sprintf("unexpected character %q", r))
		}
	}
	return tokens, nil
}

func (l *Lexer) scanString() (Token, error) {
	tok := l.makeToken(TokenString, "")
	quote := l.peek()
	l.advance(1)
	var value strings.Builder
	for l.pos < len(l.input) {
		ch := l.peek()
		l.advance(1)
		if ch == quote {
			tok.Value = value.String()
			return tok, nil
		}
		if ch == '\\' {
			if l.pos == len(l.input) {
				break
			}
			ch = l.peek()
			l.advance(1)
			switch ch {
			case 'n':
				ch = '\n'
			case 't':
				ch = '\t'
			case 'r':
				ch = '\r'
			case '\\', '"', '\'':
			default:
				value.WriteByte('\\')
			}
		}
		value.WriteByte(ch)
	}
	return Token{}, l.error("unterminated string")
}

func (l *Lexer) scanNumber() Token {
	tok := l.makeToken(TokenNumber, "")
	start := l.pos
	for l.pos < len(l.input) && (l.peek() >= '0' && l.peek() <= '9' || l.peek() == '.') {
		l.advance(1)
	}
	if l.peek() == 'e' || l.peek() == 'E' {
		l.advance(1)
		if l.peek() == '+' || l.peek() == '-' {
			l.advance(1)
		}
		for l.peek() >= '0' && l.peek() <= '9' {
			l.advance(1)
		}
	}
	tok.Value = l.input[start:l.pos]
	return tok
}

func (l *Lexer) scanIdentifierOrKeyword() Token {
	tok := l.makeToken(TokenIdentifier, "")
	start := l.pos
	for l.pos < len(l.input) {
		r, n := utf8.DecodeRuneInString(l.input[l.pos:])
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			break
		}
		l.advance(n)
	}
	value := l.input[start:l.pos]

	tok.Value = value
	tok.Type = l.keywordType(value)
	return tok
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
	for l.pos < len(l.input) {
		r, n := utf8.DecodeRuneInString(l.input[l.pos:])
		if !unicode.IsSpace(r) {
			break
		}
		l.advance(n)
	}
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
		} else if utf8.RuneStart(l.input[l.pos]) {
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
