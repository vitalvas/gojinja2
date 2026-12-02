package gojinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhitespaceControl(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]any
		expected string
	}{
		{
			name:     "whitespace control left",
			template: "  \n  {{- 'test' }}",
			context:  nil,
			expected: "test",
		},
		{
			name:     "whitespace control right",
			template: "{{ 'test' -}}  \n  ",
			context:  nil,
			expected: "test",
		},
		{
			name:     "whitespace control both",
			template: "  \n  {{- 'test' -}}  \n  ",
			context:  nil,
			expected: "test",
		},
		{
			name:     "whitespace control in block",
			template: "  \n  {%- if true -%}  \n  yes  \n  {%- endif -%}  \n  ",
			context:  nil,
			expected: "yes",
		},
		{
			name:     "whitespace control in for loop",
			template: "{%- for i in items -%}\n{{ i }}\n{%- endfor -%}",
			context:  map[string]any{"items": []any{"a", "b"}},
			expected: "ab",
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

func TestLexerErrorPaths(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "unknown operator", input: "{{ x ? y }}"},
		{name: "unterminated variable at eof", input: "{{"},
		{name: "unterminated variable with expr", input: "{{ name "},
		{name: "unterminated block at eof", input: "{%"},
		{name: "unterminated block with expr", input: "{% if cond "},
		{name: "variable missing end delimiter", input: "{{ x %}"},
		{name: "block missing end delimiter", input: "{% set x = 1 }}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewLexer(tt.input).Tokenize()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "lexer error")
		})
	}
}

func TestLexerScanEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "comment with right strip", input: "{# note -#}\n  text"},
		{name: "comment left and right strip", input: "before  {#- note -#}  after"},
		{name: "unterminated comment", input: "{# never closed"},
		{name: "string escape newline", input: `{{ "a\nb" }}`},
		{name: "string escape tab", input: `{{ "a\tb" }}`},
		{name: "string escape quote", input: `{{ "a\"b" }}`},
		{name: "string escape single quote", input: `{{ 'a\'b' }}`},
		{name: "string backslash at end", input: `{{ "abc\`},
		{name: "unterminated string", input: `{{ "abc`},
		{name: "variable with minus terminator", input: "{{ 1 -}}"},
		{name: "block with minus terminator", input: "{% set x = 1 -%}"},
		{name: "minus before terminator no space", input: "{{ value-}}"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := NewLexer(tt.input).Tokenize()
			if err == nil {
				require.NotEmpty(t, tokens)
				assert.Equal(t, TokenEOF, tokens[len(tokens)-1].Type)
			}
		})
	}
}

func TestLexerExpressionOperators(t *testing.T) {
	inputs := []string{
		"{{ a == b }}",
		"{{ a != b }}",
		"{{ a < b }}",
		"{{ a <= b }}",
		"{{ a > b }}",
		"{{ a >= b }}",
		"{{ a + b - c * d / e % f }}",
		"{{ a.b[c](d, e) }}",
		"{{ a | upper : 1 }}",
		"{% set x = 1 %}",
	}

	for _, in := range inputs {
		t.Run(in, func(t *testing.T) {
			tokens, err := NewLexer(in).Tokenize()
			require.NoError(t, err)
			assert.Equal(t, TokenEOF, tokens[len(tokens)-1].Type)
		})
	}
}

func TestLexerPeekAtEOF(t *testing.T) {
	l := NewLexer("ab")
	l.advance(2)
	assert.Equal(t, byte(0), l.peek())
}

func TestLexerStringEscapeValues(t *testing.T) {
	tokens, err := NewLexer(`{{ "x\ny\tz" }}`).Tokenize()
	require.NoError(t, err)

	var found bool
	for _, tok := range tokens {
		if tok.Type == TokenString {
			assert.Equal(t, "x\ny\tz", tok.Value)
			found = true
		}
	}
	assert.True(t, found)
}

func BenchmarkTokenize(b *testing.B) {
	source := `{% for item in items %}
  {{ item.name | upper }}: {{ item.value }}
{% if item.active %}(active){% endif %}
{% endfor %}{# trailing comment #}`

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := NewLexer(source).Tokenize(); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzTokenize(f *testing.F) {
	seeds := []string{
		"",
		"plain text",
		"{{ name }}",
		"{% for x in items %}{{ x }}{% endfor %}",
		"{# comment #}",
		"{{ 'string' + 1.5 }}",
		"{{",
		"{% if %}",
		"{{ a[0].b }}",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(_ *testing.T, input string) {
		// Tokenize must never panic on arbitrary input; it may return an error.
		_, _ = NewLexer(input).Tokenize()
	})
}
