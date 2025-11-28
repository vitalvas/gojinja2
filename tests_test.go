package jinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTests(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "defined test",
			template: "{% if name is defined %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"name": "alice"},
			expected: "yes",
		},
		{
			name:     "undefined test",
			template: "{% if name is undefined %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{},
			expected: "yes",
		},
		{
			name:     "odd test",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(3)},
			expected: "yes",
		},
		{
			name:     "even test",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(4)},
			expected: "yes",
		},
		{
			name:     "divisibleby test",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(9)},
			expected: "yes",
		},
		{
			name:     "string test",
			template: "{% if value is string %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "number test",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": int64(42)},
			expected: "yes",
		},
		{
			name:     "none test",
			template: "{% if value is none %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "yes",
		},
		{
			name:     "boolean test with true",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "yes",
		},
		{
			name:     "boolean test with false",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "yes",
		},
		{
			name:     "boolean test with non-boolean",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "true"},
			expected: "no",
		},
		{
			name:     "boolean test with int",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 1},
			expected: "no",
		},
		{
			name:     "true test with true",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "yes",
		},
		{
			name:     "true test with false",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "no",
		},
		{
			name:     "true test with truthy value",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 1},
			expected: "no",
		},
		{
			name:     "false test with false",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "yes",
		},
		{
			name:     "false test with true",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "no",
		},
		{
			name:     "false test with falsy value",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 0},
			expected: "no",
		},
		{
			name:     "false test with nil",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "no",
		},
		{
			name:     "iterable test",
			template: "{% if value is iterable %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "mapping test",
			template: "{% if value is mapping %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": map[string]interface{}{"key": "value"}},
			expected: "yes",
		},
		{
			name:     "sequence test",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "upper test",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HELLO"},
			expected: "yes",
		},
		{
			name:     "lower test",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "negated test",
			template: "{% if num is not odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(4)},
			expected: "yes",
		},
		{
			name:     "odd test with int",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3},
			expected: "yes",
		},
		{
			name:     "even test with int",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4},
			expected: "yes",
		},
		{
			name:     "divisibleby with int",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 9},
			expected: "yes",
		},
		{
			name:     "divisibleby with int64",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(12)},
			expected: "yes",
		},
		{
			name:     "number test with int",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 42},
			expected: "yes",
		},
		{
			name:     "number test with float",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 3.14},
			expected: "yes",
		},
		{
			name:     "iterable test with string",
			template: "{% if value is iterable %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "sequence test with array",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "upper test with mixed case",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HeLLO"},
			expected: "no",
		},
		{
			name:     "lower test with mixed case",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HeLLo"},
			expected: "no",
		},
		{
			name:     "string is sequence",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "odd test with float64",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3.0},
			expected: "yes",
		},
		{
			name:     "even test with float64",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4.0},
			expected: "yes",
		},
		{
			name:     "divisibleby with float64 value",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 9.0},
			expected: "yes",
		},
		{
			name:     "divisibleby with float64 divisor",
			template: "{% if num is divisibleby(divisor) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(9), "divisor": 3.0},
			expected: "yes",
		},
		{
			name:     "odd test with non-whole float",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3.5},
			expected: "no",
		},
		{
			name:     "even test with non-whole float",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4.5},
			expected: "no",
		},
		{
			name:     "upper test with empty string",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": ""},
			expected: "no",
		},
		{
			name:     "lower test with empty string",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": ""},
			expected: "no",
		},
		{
			name:     "upper test with numbers",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "123"},
			expected: "no",
		},
		{
			name:     "lower test with special chars",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "!!!"},
			expected: "no",
		},
		{
			name:     "mapping test with nil",
			template: "{% if value is mapping %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "no",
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
