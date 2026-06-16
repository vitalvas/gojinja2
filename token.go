package gojinja2

type TokenType int

const (
	TokenEOF TokenType = iota
	TokenText
	TokenVariableBegin
	TokenVariableEnd
	TokenBlockBegin
	TokenBlockEnd
	TokenCommentBegin
	TokenCommentEnd
	TokenIdentifier
	TokenString
	TokenNumber
	TokenDot
	TokenComma
	TokenPipe
	TokenColon
	TokenLParen
	TokenRParen
	TokenLBracket
	TokenRBracket
	TokenPlus
	TokenMinus
	TokenMul
	TokenDiv
	TokenMod
	TokenEq
	TokenNe
	TokenLt
	TokenLe
	TokenGt
	TokenGe
	TokenAnd
	TokenOr
	TokenNot
	TokenIn
	TokenIs
	TokenAssign
)

var tokenNames = map[TokenType]string{
	TokenEOF:           "EOF",
	TokenText:          "TEXT",
	TokenVariableBegin: "{{",
	TokenVariableEnd:   "}}",
	TokenBlockBegin:    "{%",
	TokenBlockEnd:      "%}",
	TokenCommentBegin:  "{#",
	TokenCommentEnd:    "#}",
	TokenIdentifier:    "IDENTIFIER",
	TokenString:        "STRING",
	TokenNumber:        "NUMBER",
	TokenDot:           ".",
	TokenComma:         ",",
	TokenPipe:          "|",
	TokenColon:         ":",
	TokenLParen:        "(",
	TokenRParen:        ")",
	TokenLBracket:      "[",
	TokenRBracket:      "]",
	TokenPlus:          "+",
	TokenMinus:         "-",
	TokenMul:           "*",
	TokenDiv:           "/",
	TokenMod:           "%",
	TokenEq:            "==",
	TokenNe:            "!=",
	TokenLt:            "<",
	TokenLe:            "<=",
	TokenGt:            ">",
	TokenGe:            ">=",
	TokenAnd:           "and",
	TokenOr:            "or",
	TokenNot:           "not",
	TokenIn:            "in",
	TokenIs:            "is",
	TokenAssign:        "=",
}

func (t TokenType) String() string {
	if name, ok := tokenNames[t]; ok {
		return name
	}
	return "UNKNOWN"
}

type Token struct {
	Type  TokenType
	Value string
	Line  int
	Col   int
}
