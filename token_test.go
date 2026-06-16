package gojinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTokenString(t *testing.T) {
	cases := map[TokenType]string{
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

	for tok, expected := range cases {
		t.Run(expected, func(t *testing.T) {
			actual := tok.String()
			assert.Equal(t, expected, actual)
			assert.NotEmpty(t, actual)
		})
	}

	t.Run("unknown", func(t *testing.T) {
		assert.Equal(t, "UNKNOWN", TokenType(9999).String())
	})
}
