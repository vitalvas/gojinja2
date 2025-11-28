package jinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpressions(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "attribute access",
			template: "{{ user.name }}",
			context:  map[string]interface{}{"user": map[string]interface{}{"name": "alice"}},
			expected: "alice",
		},
		{
			name:     "index access",
			template: "{{ items[0] }}",
			context:  map[string]interface{}{"items": []interface{}{"first", "second"}},
			expected: "first",
		},
		{
			name:     "comparison",
			template: "{% if 5 > 3 %}yes{% endif %}",
			context:  nil,
			expected: "yes",
		},
		{
			name:     "and operator",
			template: "{% if true and true %}yes{% endif %}",
			context:  nil,
			expected: "yes",
		},
		{
			name:     "or operator",
			template: "{% if false or true %}yes{% endif %}",
			context:  nil,
			expected: "yes",
		},
		{
			name:     "not operator",
			template: "{% if not false %}yes{% endif %}",
			context:  nil,
			expected: "yes",
		},
		{
			name:     "in operator",
			template: "{% if 'a' in items %}yes{% endif %}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			expected: "yes",
		},
		{
			name:     "arithmetic addition",
			template: "{{ 2 + 3 }}",
			context:  nil,
			expected: "5",
		},
		{
			name:     "subtraction",
			template: "{{ a - b }}",
			context:  map[string]interface{}{"a": int64(10), "b": int64(3)},
			expected: "7",
		},
		{
			name:     "multiplication",
			template: "{{ a * b }}",
			context:  map[string]interface{}{"a": int64(5), "b": int64(3)},
			expected: "15",
		},
		{
			name:     "division",
			template: "{{ a / b }}",
			context:  map[string]interface{}{"a": int64(10), "b": int64(2)},
			expected: "5",
		},
		{
			name:     "modulo",
			template: "{{ a % b }}",
			context:  map[string]interface{}{"a": int64(10), "b": int64(3)},
			expected: "1",
		},
		{
			name:     "string concatenation",
			template: "{{ 'hello' + ' ' + 'world' }}",
			context:  nil,
			expected: "hello world",
		},
		{
			name:     "less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(3), "b": int64(5)},
			expected: "yes",
		},
		{
			name:     "greater than comparison",
			template: "{% if a > b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(5), "b": int64(3)},
			expected: "yes",
		},
		{
			name:     "less than or equal comparison",
			template: "{% if a <= b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(3), "b": int64(3)},
			expected: "yes",
		},
		{
			name:     "greater than or equal comparison",
			template: "{% if a >= b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(5), "b": int64(5)},
			expected: "yes",
		},
		{
			name:     "not equal comparison",
			template: "{% if a != b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(3), "b": int64(5)},
			expected: "yes",
		},
		{
			name:     "for loop",
			template: "{% for item in items %}{{ item }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			expected: "a b c ",
		},
		{
			name:     "if statement",
			template: "{% if show %}visible{% endif %}",
			context:  map[string]interface{}{"show": true},
			expected: "visible",
		},
		{
			name:     "if-else statement",
			template: "{% if show %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"show": false},
			expected: "no",
		},
		{
			name:     "if-elif statement",
			template: "{% if score >= 90 %}A{% elif score >= 80 %}B{% elif score >= 70 %}C{% else %}F{% endif %}",
			context:  map[string]interface{}{"score": int64(85)},
			expected: "B",
		},
		{
			name:     "if-elif-else first condition",
			template: "{% if x == 1 %}one{% elif x == 2 %}two{% else %}other{% endif %}",
			context:  map[string]interface{}{"x": int64(1)},
			expected: "one",
		},
		{
			name:     "if-elif-else second condition",
			template: "{% if x == 1 %}one{% elif x == 2 %}two{% else %}other{% endif %}",
			context:  map[string]interface{}{"x": int64(2)},
			expected: "two",
		},
		{
			name:     "if-elif-else else condition",
			template: "{% if x == 1 %}one{% elif x == 2 %}two{% else %}other{% endif %}",
			context:  map[string]interface{}{"x": int64(3)},
			expected: "other",
		},
		{
			name:     "set variable",
			template: "{% set x = 5 %}{{ x }}",
			context:  nil,
			expected: "5",
		},
		{
			name:     "complex template",
			template: `
{% set total = 0 %}
{% for item in items %}
  {% if item.price is defined %}
    {% set total = total + item.price %}
  {% endif %}
{% endfor %}
Total: {{ total }}
`,
			context: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"name": "item1", "price": int64(10)},
					map[string]interface{}{"name": "item2", "price": int64(20)},
					map[string]interface{}{"name": "item3"},
				},
			},
			expected: "Total: 30",
		},
		{
			name:     "float addition",
			template: "{{ a + b }}",
			context:  map[string]interface{}{"a": 1.5, "b": 2.5},
			expected: "4",
		},
		{
			name:     "float subtraction",
			template: "{{ a - b }}",
			context:  map[string]interface{}{"a": 5.5, "b": 2.5},
			expected: "3",
		},
		{
			name:     "float multiplication",
			template: "{{ a * b }}",
			context:  map[string]interface{}{"a": 2.5, "b": 2.0},
			expected: "5",
		},
		{
			name:     "float division",
			template: "{{ a / b }}",
			context:  map[string]interface{}{"a": 10.0, "b": 2.0},
			expected: "5",
		},
		{
			name:     "int addition",
			template: "{{ a + b }}",
			context:  map[string]interface{}{"a": 5, "b": 3},
			expected: "8",
		},
		{
			name:     "int subtraction",
			template: "{{ a - b }}",
			context:  map[string]interface{}{"a": 10, "b": 3},
			expected: "7",
		},
		{
			name:     "int multiplication",
			template: "{{ a * b }}",
			context:  map[string]interface{}{"a": 5, "b": 3},
			expected: "15",
		},
		{
			name:     "int division",
			template: "{{ a / b }}",
			context:  map[string]interface{}{"a": 10, "b": 2},
			expected: "5",
		},
		{
			name:     "int modulo",
			template: "{{ a % b }}",
			context:  map[string]interface{}{"a": 10, "b": 3},
			expected: "1",
		},
		{
			name:     "mixed int64 and int addition",
			template: "{{ a + b }}",
			context:  map[string]interface{}{"a": int64(5), "b": 3},
			expected: "8",
		},
		{
			name:     "mixed int and int64 addition",
			template: "{{ a + b }}",
			context:  map[string]interface{}{"a": 5, "b": int64(3)},
			expected: "8",
		},
		{
			name:     "mixed int64 and int subtraction",
			template: "{{ a - b }}",
			context:  map[string]interface{}{"a": int64(10), "b": 3},
			expected: "7",
		},
		{
			name:     "mixed int and int64 subtraction",
			template: "{{ a - b }}",
			context:  map[string]interface{}{"a": 10, "b": int64(3)},
			expected: "7",
		},
		{
			name:     "mixed int64 and int multiplication",
			template: "{{ a * b }}",
			context:  map[string]interface{}{"a": int64(5), "b": 3},
			expected: "15",
		},
		{
			name:     "mixed int and int64 multiplication",
			template: "{{ a * b }}",
			context:  map[string]interface{}{"a": 5, "b": int64(3)},
			expected: "15",
		},
		{
			name:     "mixed int64 and int division",
			template: "{{ a / b }}",
			context:  map[string]interface{}{"a": int64(10), "b": 2},
			expected: "5",
		},
		{
			name:     "mixed int and int64 division",
			template: "{{ a / b }}",
			context:  map[string]interface{}{"a": 10, "b": int64(2)},
			expected: "5",
		},
		{
			name:     "mixed int64 and int modulo",
			template: "{{ a % b }}",
			context:  map[string]interface{}{"a": int64(10), "b": 3},
			expected: "1",
		},
		{
			name:     "mixed int and int64 modulo",
			template: "{{ a % b }}",
			context:  map[string]interface{}{"a": 10, "b": int64(3)},
			expected: "1",
		},
		{
			name:     "string less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": "apple", "b": "banana"},
			expected: "yes",
		},
		{
			name:     "float less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": 1.5, "b": 2.5},
			expected: "yes",
		},
		{
			name:     "mixed int less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": 3, "b": 5},
			expected: "yes",
		},
		{
			name:     "mixed int64 and int less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": int64(3), "b": 5},
			expected: "yes",
		},
		{
			name:     "mixed int and int64 less than comparison",
			template: "{% if a < b %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"a": 3, "b": int64(5)},
			expected: "yes",
		},
		{
			name:     "isTruthy with int",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": 5},
			expected: "yes",
		},
		{
			name:     "isTruthy with zero int",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": 0},
			expected: "no",
		},
		{
			name:     "isTruthy with float",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": 1.5},
			expected: "yes",
		},
		{
			name:     "isTruthy with zero float",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": 0.0},
			expected: "no",
		},
		{
			name:     "isTruthy with empty slice",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": []interface{}{}},
			expected: "no",
		},
		{
			name:     "isTruthy with non-empty slice",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": []interface{}{1}},
			expected: "yes",
		},
		{
			name:     "isTruthy with empty map",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": map[string]interface{}{}},
			expected: "no",
		},
		{
			name:     "isTruthy with non-empty map",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": map[string]interface{}{"key": "value"}},
			expected: "yes",
		},
		{
			name:     "for loop with map",
			template: "{% for key in items %}{{ key }} {% endfor %}",
			context:  map[string]interface{}{"items": map[string]interface{}{"a": 1, "b": 2}},
			expected: "", // Map iteration order is not guaranteed, just check it doesn't error
		},
		{
			name:     "attribute access on nil",
			template: "{{ user.name }}",
			context:  map[string]interface{}{"user": nil},
			expected: "",
		},
		{
			name:     "undefined variable",
			template: "{{ undefined }}",
			context:  map[string]interface{}{},
			expected: "",
		},
		{
			name:     "isTruthy with empty array",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": []string{}},
			expected: "no",
		},
		{
			name:     "isTruthy with struct",
			template: "{% if val %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"val": struct{}{}},
			expected: "yes",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			switch tt.name {
			case "complex template":
				assert.Contains(t, result, tt.expected)
			case "for loop with map":
				// Map iteration - just verify no error
				assert.NotEmpty(t, result)
			default:
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}
