package gojinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "array literal",
			template: "{{ [1, 2, 3] | length }}",
			context:  nil,
			expected: "3",
		},
		{
			name:     "parenthesized expression",
			template: "{{ (2 + 3) * 4 }}",
			context:  nil,
			expected: "20",
		},
		{
			name:     "function call with multiple args",
			template: "{{ text | replace('a', 'b') }}",
			context:  map[string]interface{}{"text": "banana"},
			expected: "bbnbnb",
		},
		{
			name:     "chained filters",
			template: "{{ items | reverse | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			expected: "c,b,a",
		},
		{
			name:     "filter with parentheses",
			template: "{{ items | join(', ') }}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b"}},
			expected: "a, b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParserErrorPaths(t *testing.T) {
	tests := []struct {
		name     string
		template string
		errMsg   string
	}{
		{"for missing variable", "{% for %}{% endfor %}", "expected variable name"},
		{"for missing in", "{% for x %}{% endfor %}", "expected 'in'"},
		{"for unterminated", "{% for x in items %}{{ x }}", "unexpected EOF in for loop"},
		{"for body stmt error", "{% for x in i %}{{ 1 2 }}{% endfor %}", "expected }}"},
		{"for iterable expr error", "{% for x in + %}{% endfor %}", "unexpected token in expression"},
		{"set missing variable", "{% set %}", "expected variable name"},
		{"set missing assign", "{% set x %}", "expected '='"},
		{"set missing value", "{% set x = %}", "unexpected token in expression"},
		{"unknown block type", "{% foo %}", "unknown block type: foo"},
		{"block type not identifier", "{% 1 %}", "expected block type identifier"},
		{"include missing argument", "{% include %}", "unexpected token in expression"},
		{"include expr error", "{% include + %}", "unexpected token in expression"},
		{"if missing condition", "{% if %}{% endif %}", "unexpected token in expression"},
		{"if condition expr error", "{% if 1 + %}{% endif %}", "unexpected token in expression"},
		{"if unterminated", "{% if true %}x", "unexpected EOF in if statement"},
		{"if body stmt error", "{% if a %}{{ 1 2 }}{% endif %}", "expected }}"},
		{"elif missing condition", "{% if true %}x{% elif %}{% endif %}", "unexpected token in expression"},
		{"elif condition expr error", "{% if a %}x{% elif 1 + %}y{% endif %}", "unexpected token in expression"},
		{"elif body stmt error", "{% if a %}x{% elif b %}{{ 1 2 }}{% endif %}", "expected }}"},
		{"else unterminated", "{% if a %}a{% else %}b", "unexpected EOF in if statement"},
		{"else body stmt error", "{% if a %}x{% else %}{{ 1 2 }}{% endif %}", "expected }}"},
		{"elif unterminated", "{% if a %}x{% elif b %}y", "unexpected EOF in elif statement"},
		{"stray endfor", "{% endfor %}", "unexpected token: %}"},
		{"stray endif", "{% endif %}", "unexpected token: %}"},
		{"variable trailing token", "{{ 1 2 }}", "expected }}"},
		{"empty variable", "{{ }}", "unexpected token in expression"},
		{"unary plus invalid", "{{ + }}", "unexpected token in expression"},
		{"paren empty", "{{ ( }}", "unexpected token in expression"},
		{"index empty", "{{ a[ }}", "unexpected token in expression"},
		{"index expr error", "{{ a[1 + ] }}", "unexpected token in expression"},
		{"attribute missing name", "{{ a. }}", "expected attribute name"},
		{"filter missing name", "{{ a | }}", "expected filter name"},
		{"filter arg expr error", "{{ a | f(1 + ) }}", "unexpected token in expression"},
		{"call arg expr error", "{{ a(b + ) }}", "unexpected token in expression"},
		{"test missing name", "{{ a is }}", "expected test name"},
		{"test arg expr error", "{{ a is f(1 + ) }}", "unexpected token in expression"},
		{"array unterminated", "{{ [1, }}", "unexpected token in expression"},
		{"and missing operand", "{{ 1 and }}", "unexpected token in expression"},
		{"or missing operand", "{{ 1 or }}", "unexpected token in expression"},
		{"not missing operand", "{{ not }}", "unexpected token in expression"},
		{"comparison missing operand", "{{ 1 == }}", "unexpected token in expression"},
		{"additive missing operand", "{{ 1 + }}", "unexpected token in expression"},
		{"multiplicative missing operand", "{{ 1 * }}", "unexpected token in expression"},
		{"invalid number", "{{ 1.2.3 }}", "invalid number"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderString(tt.template, nil)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.errMsg)
		})
	}
}

func TestParserDirectErrors(t *testing.T) {
	t.Run("statement unexpected token", func(t *testing.T) {
		// A bare variable-end token cannot be produced by the lexer at the top
		// level, so drive the parser directly to hit parseStatement's default.
		toks := []Token{
			{Type: TokenVariableEnd, Value: "}}", Line: 3, Col: 7},
			{Type: TokenEOF},
		}
		_, err := NewParser(toks).Parse()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "unexpected token: }}")
		assert.Contains(t, err.Error(), "line 3, col 7")
	})

	t.Run("parse propagates statement error", func(t *testing.T) {
		toks := []Token{
			{Type: TokenVariableBegin, Value: "{{"},
			{Type: TokenPlus, Value: "+"},
			{Type: TokenVariableEnd, Value: "}}"},
			{Type: TokenEOF},
		}
		_, err := NewParser(toks).Parse()
		require.Error(t, err)
	})

	t.Run("variable missing end token", func(t *testing.T) {
		toks := []Token{
			{Type: TokenVariableBegin, Value: "{{"},
			{Type: TokenNumber, Value: "1"},
			{Type: TokenEOF},
		}
		_, err := NewParser(toks).Parse()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected }}")
	})

	t.Run("error reports line and col from current token", func(t *testing.T) {
		p := NewParser([]Token{{Type: TokenEOF, Line: 42, Col: 9}})
		err := p.error("boom")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "line 42, col 9: boom")
	})

	t.Run("statement at EOF returns nil node", func(t *testing.T) {
		// parseStatement is normally not invoked at EOF by Parse; call it
		// directly to exercise the TokenEOF case.
		p := NewParser([]Token{{Type: TokenEOF}})
		stmt, err := p.parseStatement()
		require.NoError(t, err)
		assert.Nil(t, stmt)
	})

	t.Run("parseVariable wrong opening token", func(t *testing.T) {
		// parseVariable's opening expect cannot fail through Parse since it is
		// only dispatched on TokenVariableBegin; call it directly.
		p := NewParser([]Token{{Type: TokenNumber, Value: "1"}})
		_, err := p.parseVariable()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected {{")
	})

	t.Run("parseBlock wrong opening token", func(t *testing.T) {
		p := NewParser([]Token{{Type: TokenNumber, Value: "1"}})
		_, err := p.parseBlock()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected {%")
	})
}

func TestParserMultiArgs(t *testing.T) {
	// Parse-only checks for the comma-handling branches inside call and test
	// argument lists, independent of evaluation support.
	t.Run("call with multiple arguments", func(t *testing.T) {
		toks := []Token{
			{Type: TokenVariableBegin, Value: "{{"},
			{Type: TokenIdentifier, Value: "f"},
			{Type: TokenLParen, Value: "("},
			{Type: TokenNumber, Value: "1"},
			{Type: TokenComma, Value: ","},
			{Type: TokenNumber, Value: "2"},
			{Type: TokenRParen, Value: ")"},
			{Type: TokenVariableEnd, Value: "}}"},
			{Type: TokenEOF},
		}
		ast, err := NewParser(toks).Parse()
		require.NoError(t, err)
		require.Len(t, ast.Nodes, 1)
	})

	t.Run("test with multiple arguments", func(t *testing.T) {
		toks := []Token{
			{Type: TokenVariableBegin, Value: "{{"},
			{Type: TokenIdentifier, Value: "x"},
			{Type: TokenIs, Value: "is"},
			{Type: TokenIdentifier, Value: "between"},
			{Type: TokenLParen, Value: "("},
			{Type: TokenNumber, Value: "1"},
			{Type: TokenComma, Value: ","},
			{Type: TokenNumber, Value: "2"},
			{Type: TokenRParen, Value: ")"},
			{Type: TokenVariableEnd, Value: "}}"},
			{Type: TokenEOF},
		}
		ast, err := NewParser(toks).Parse()
		require.NoError(t, err)
		require.Len(t, ast.Nodes, 1)
	})
}

func TestParserNavigation(t *testing.T) {
	t.Run("current past end returns EOF", func(t *testing.T) {
		p := NewParser([]Token{{Type: TokenText, Value: "x"}})
		p.advance() // pos == len(tokens)
		assert.Equal(t, TokenEOF, p.current().Type)
		assert.True(t, p.isAtEnd())
	})

	t.Run("peek within and past end", func(t *testing.T) {
		p := NewParser([]Token{
			{Type: TokenText, Value: "a"},
			{Type: TokenText, Value: "b"},
		})
		assert.Equal(t, "b", p.peek(1).Value)
		assert.Equal(t, TokenEOF, p.peek(5).Type)
	})

	t.Run("advance stops at end", func(t *testing.T) {
		p := NewParser([]Token{{Type: TokenText, Value: "a"}})
		p.advance()
		p.advance() // no-op, pos already at len
		assert.Equal(t, TokenEOF, p.current().Type)
	})

	t.Run("expect success and failure", func(t *testing.T) {
		p := NewParser([]Token{
			{Type: TokenVariableBegin},
			{Type: TokenVariableEnd},
		})
		require.NoError(t, p.expect(TokenVariableBegin))
		err := p.expect(TokenBlockEnd)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "expected %}, got }}")
	})
}

func TestParserSuccessPaths(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "full if elif elif else chain",
			template: "{% if a %}A{% elif b %}B{% elif c %}C{% else %}D{% endif %}",
			context:  map[string]interface{}{"a": false, "b": false, "c": true},
			expected: "C",
		},
		{
			name:     "if else taken",
			template: "{% if a %}A{% else %}D{% endif %}",
			context:  map[string]interface{}{"a": false},
			expected: "D",
		},
		{
			name:     "for tuple unpacking",
			template: "{% for k, v in pairs %}{{ k }}={{ v }};{% endfor %}",
			context: map[string]interface{}{
				"pairs": []interface{}{
					[]interface{}{"x", 1},
				},
			},
			expected: "x=1;",
		},
		{
			name:     "nested attribute access",
			template: "{{ a.b.c }}",
			context: map[string]interface{}{
				"a": map[string]interface{}{
					"b": map[string]interface{}{"c": 7},
				},
			},
			expected: "7",
		},
		{
			name:     "nested index access",
			template: "{{ a[0][1] }}",
			context: map[string]interface{}{
				"a": []interface{}{[]interface{}{"x", "y"}},
			},
			expected: "y",
		},
		{
			name:     "boolean literals",
			template: "{{ true }}{{ false }}",
			context:  nil,
			expected: "TrueFalse",
		},
		{
			name:     "float literal",
			template: "{{ 1.5 }}",
			context:  nil,
			expected: "1.5",
		},
		{
			name:     "test with multiple arguments",
			template: "{% if n is divisibleby(2) %}even{% endif %}",
			context:  map[string]interface{}{"n": 4},
			expected: "even",
		},
		{
			name:     "filter with multiple arguments",
			template: "{{ text | replace('a', 'b') }}",
			context:  map[string]interface{}{"text": "banana"},
			expected: "bbnbnb",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func BenchmarkParse(b *testing.B) {
	source := `{% for item in items %}
  {{ item.name | upper }}: {{ item.value }}
{% if item.active %}(active){% endif %}
{% endfor %}`

	tokens, err := NewLexer(source).Tokenize()
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := NewParser(tokens).Parse(); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzParse(f *testing.F) {
	seeds := []string{
		"",
		"text",
		"{{ name }}",
		"{% for x in items %}{{ x }}{% endfor %}",
		"{% if a %}b{% elif c %}d{% else %}e{% endif %}",
		"{% set x = 1 + 2 %}{{ x }}",
		"{{ a | filter('arg') }}",
		"{{ a is test }}",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, input string) {
		// Tokenize errors are fine; if tokenization succeeds, Parse must not panic.
		tokens, err := NewLexer(input).Tokenize()
		if err != nil {
			return
		}
		_, _ = NewParser(tokens).Parse()
	})
}
