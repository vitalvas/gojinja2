package gojinja2

import (
	"fmt"
	"strings"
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
			name: "complex template",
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

func TestTupleUnpacking(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "unpack two values",
			template: "{% for key, value in items %}{{ key }}:{{ value }} {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					[]interface{}{"a", 1},
					[]interface{}{"b", 2},
					[]interface{}{"c", 3},
				},
			},
			expected: "a:1 b:2 c:3 ",
		},
		{
			name:     "unpack three values",
			template: "{% for x, y, z in items %}{{ x }},{{ y }},{{ z }} {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					[]interface{}{1, 2, 3},
					[]interface{}{4, 5, 6},
				},
			},
			expected: "1,2,3 4,5,6 ",
		},
		{
			name:     "dictsort with tuple unpacking",
			template: "{% for key, value in dict | dictsort %}{{ key }}={{ value }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"z": "last", "a": "first", "m": "middle"},
			},
			expected: "a=first m=middle z=last ",
		},
		{
			name:     "items filter with tuple unpacking - order independent",
			template: "{% for key, value in dict | items %}{{ key }}={{ value }}|{% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"a": 1, "b": 2},
			},
			expected: "", // Will check manually due to map ordering
		},
		{
			name:     "groupby without tuple unpacking",
			template: "{% for group in users | groupby('role') %}{{ group.grouper }}: {% for user in group.list %}{{ user.name }} {% endfor %}| {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "role": "admin"},
					map[string]interface{}{"name": "Bob", "role": "user"},
					map[string]interface{}{"name": "Charlie", "role": "admin"},
				},
			},
			expected: "admin: Alice Charlie | user: Bob | ",
		},
		{
			name:     "single variable still works",
			template: "{% for item in items %}{{ item }} {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{1, 2, 3},
			},
			expected: "1 2 3 ",
		},
		{
			name:     "unpack with index access",
			template: "{% for pair in items %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					[]interface{}{"a", 1},
					[]interface{}{"b", 2},
				},
			},
			expected: "a:1 b:2 ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)

			// Skip exact comparison for order-independent tests
			if tt.expected == "" {
				// Just verify no error for items filter test
				assert.Contains(t, result, "a=")
				assert.Contains(t, result, "b=")
			} else {
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestTupleUnpackingErrors(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
	}{
		{
			name:     "too many variables",
			template: "{% for a, b, c in items %}{{ a }}{% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					[]interface{}{1, 2},
				},
			},
		},
		{
			name:     "too few variables",
			template: "{% for a in items %}{{ a }}{% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					[]interface{}{1, 2},
				},
			},
		},
		{
			name:     "unpack non-sequence",
			template: "{% for a, b in items %}{{ a }}{% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					"string",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderString(tt.template, tt.context)
			// For "too few variables" case, it should work (single var gets the tuple)
			if tt.name == "too few variables" {
				require.NoError(t, err)
			} else {
				require.Error(t, err)
			}
		})
	}
}

func TestEvaluatorArithmetic(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{"int64+int64", "{{ a + b }}", map[string]interface{}{"a": int64(2), "b": int64(3)}, "5"},
		{"int64+int", "{{ a + b }}", map[string]interface{}{"a": int64(2), "b": 3}, "5"},
		{"int+int", "{{ a + b }}", map[string]interface{}{"a": 2, "b": 3}, "5"},
		{"int+int64", "{{ a + b }}", map[string]interface{}{"a": 2, "b": int64(3)}, "5"},
		{"float+float", "{{ a + b }}", map[string]interface{}{"a": 1.5, "b": 2.5}, "4"},
		{"string+string", "{{ a + b }}", map[string]interface{}{"a": "foo", "b": "bar"}, "foobar"},
		{"int64-int64", "{{ a - b }}", map[string]interface{}{"a": int64(5), "b": int64(2)}, "3"},
		{"int64-int", "{{ a - b }}", map[string]interface{}{"a": int64(5), "b": 2}, "3"},
		{"int-int", "{{ a - b }}", map[string]interface{}{"a": 5, "b": 2}, "3"},
		{"int-int64", "{{ a - b }}", map[string]interface{}{"a": 5, "b": int64(2)}, "3"},
		{"float-float", "{{ a - b }}", map[string]interface{}{"a": 5.5, "b": 2.5}, "3"},
		{"int64*int64", "{{ a * b }}", map[string]interface{}{"a": int64(2), "b": int64(3)}, "6"},
		{"int64*int", "{{ a * b }}", map[string]interface{}{"a": int64(2), "b": 3}, "6"},
		{"int*int", "{{ a * b }}", map[string]interface{}{"a": 2, "b": 3}, "6"},
		{"int*int64", "{{ a * b }}", map[string]interface{}{"a": 2, "b": int64(3)}, "6"},
		{"float*float", "{{ a * b }}", map[string]interface{}{"a": 2.0, "b": 3.0}, "6"},
		{"int64/int64", "{{ a / b }}", map[string]interface{}{"a": int64(6), "b": int64(3)}, "2"},
		{"int64/int", "{{ a / b }}", map[string]interface{}{"a": int64(6), "b": 3}, "2"},
		{"int/int", "{{ a / b }}", map[string]interface{}{"a": 6, "b": 3}, "2"},
		{"int/int64", "{{ a / b }}", map[string]interface{}{"a": 6, "b": int64(3)}, "2"},
		{"float/float", "{{ a / b }}", map[string]interface{}{"a": 6.0, "b": 3.0}, "2"},
		{"int64%int64", "{{ a % b }}", map[string]interface{}{"a": int64(7), "b": int64(3)}, "1"},
		{"int64%int", "{{ a % b }}", map[string]interface{}{"a": int64(7), "b": 3}, "1"},
		{"int%int", "{{ a % b }}", map[string]interface{}{"a": 7, "b": 3}, "1"},
		{"int%int64", "{{ a % b }}", map[string]interface{}{"a": 7, "b": int64(3)}, "1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvaluatorArithmeticErrors(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
	}{
		{"div by zero int64", "{{ a / b }}", map[string]interface{}{"a": int64(1), "b": int64(0)}},
		{"div by zero int64/int", "{{ a / b }}", map[string]interface{}{"a": int64(1), "b": 0}},
		{"div by zero int", "{{ a / b }}", map[string]interface{}{"a": 1, "b": 0}},
		{"div by zero int/int64", "{{ a / b }}", map[string]interface{}{"a": 1, "b": int64(0)}},
		{"div by zero float", "{{ a / b }}", map[string]interface{}{"a": 1.0, "b": 0.0}},
		{"mod by zero int64", "{{ a % b }}", map[string]interface{}{"a": int64(1), "b": int64(0)}},
		{"mod by zero int64/int", "{{ a % b }}", map[string]interface{}{"a": int64(1), "b": 0}},
		{"mod by zero int", "{{ a % b }}", map[string]interface{}{"a": 1, "b": 0}},
		{"mod by zero int/int64", "{{ a % b }}", map[string]interface{}{"a": 1, "b": int64(0)}},
		{"add incompatible", "{{ a + b }}", map[string]interface{}{"a": int64(1), "b": "x"}},
		{"add float+int", "{{ a + b }}", map[string]interface{}{"a": 1.5, "b": int64(2)}},
		{"subtract incompatible", "{{ a - b }}", map[string]interface{}{"a": "x", "b": int64(1)}},
		{"subtract float+int", "{{ a - b }}", map[string]interface{}{"a": 1.5, "b": int64(2)}},
		{"multiply incompatible", "{{ a * b }}", map[string]interface{}{"a": "x", "b": int64(1)}},
		{"multiply float+int", "{{ a * b }}", map[string]interface{}{"a": 1.5, "b": int64(2)}},
		{"divide incompatible", "{{ a / b }}", map[string]interface{}{"a": "x", "b": int64(1)}},
		{"divide float+int", "{{ a / b }}", map[string]interface{}{"a": 1.5, "b": int64(2)}},
		{"modulo incompatible", "{{ a % b }}", map[string]interface{}{"a": "x", "b": int64(1)}},
		{"modulo float", "{{ a % b }}", map[string]interface{}{"a": 1.5, "b": 2.5}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderString(tt.template, tt.context)
			require.Error(t, err)
		})
	}
}

func TestEvaluatorAttributeIndex(t *testing.T) {
	type sample struct {
		Name string
		Age  int
	}

	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
		wantErr  bool
	}{
		{"map attr", "{{ obj.name }}", map[string]interface{}{"obj": map[string]interface{}{"name": "alice"}}, "alice", false},
		{"map missing key", "{{ obj.missing }}", map[string]interface{}{"obj": map[string]interface{}{"name": "alice"}}, "", false},
		{"struct field", "{{ obj.Name }}", map[string]interface{}{"obj": sample{Name: "bob", Age: 5}}, "bob", false},
		{"struct missing field", "{{ obj.Nope }}", map[string]interface{}{"obj": sample{Name: "bob"}}, "", false},
		{"attr on int", "{{ obj.x }}", map[string]interface{}{"obj": int64(5)}, "", false},
		{"attr on nil obj", "{{ obj.x }}", map[string]interface{}{"obj": nil}, "", false},
		{"index slice", "{{ arr[1] }}", map[string]interface{}{"arr": []interface{}{"a", "b", "c"}}, "b", false},
		{"index slice int idx", "{{ arr[i] }}", map[string]interface{}{"arr": []interface{}{"a", "b"}, "i": 0}, "a", false},
		{"index out of range high", "{{ arr[99] }}", map[string]interface{}{"arr": []interface{}{"a"}}, "", true},
		{"index out of range negative", "{{ arr[n] }}", map[string]interface{}{"arr": []interface{}{"a"}, "n": -1}, "", true},
		{"index non-integer", "{{ arr[k] }}", map[string]interface{}{"arr": []interface{}{"a"}, "k": "x"}, "", true},
		{"index map string key", "{{ m['k'] }}", map[string]interface{}{"m": map[string]interface{}{"k": "v"}}, "v", false},
		{"index map missing key", "{{ m['nope'] }}", map[string]interface{}{"m": map[string]interface{}{"k": "v"}}, "", false},
		{"index on int", "{{ x[0] }}", map[string]interface{}{"x": int64(5)}, "", true},
		{"index on nil", "{{ x[0] }}", map[string]interface{}{"x": nil}, "", false},
		{"index array type", "{{ arr[0] }}", map[string]interface{}{"arr": [2]int{7, 8}}, "7", false},
		{"index strmap non-string key falls to reflect", "{{ m[0] }}", map[string]interface{}{"m": map[string]interface{}{"k": "v"}}, "", false},
		{"index typed slice via reflect", "{{ arr[1] }}", map[string]interface{}{"arr": []string{"a", "b"}}, "b", false},
		{"index typed slice out of range", "{{ arr[9] }}", map[string]interface{}{"arr": []string{"a"}}, "", true},
		{"index typed string map via reflect", "{{ m['k'] }}", map[string]interface{}{"m": map[string]string{"k": "v"}}, "v", false},
		{"index map key type mismatch returns empty", "{{ m[k] }}", map[string]interface{}{"m": map[int]string{1: "one"}, "k": int64(1)}, "", false},
		{"index map with nil key returns empty", "{{ m[missing] }}", map[string]interface{}{"m": map[string]string{"k": "v"}}, "", false},
		{"attr on int-keyed map returns empty", "{{ m.k }}", map[string]interface{}{"m": map[int]string{1: "one"}}, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvaluatorFilterTestErrors(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
	}{
		{"unknown filter", "{{ x | nosuchfilter }}", map[string]interface{}{"x": "a"}},
		{"unknown test", "{% if x is nosuchtest %}y{% endif %}", map[string]interface{}{"x": "a"}},
		{"filter arg error", "{{ x | default(arr[99]) }}", map[string]interface{}{"x": "a", "arr": []interface{}{int64(1)}}},
		{"filter expression error", "{{ arr[99] | upper }}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"test expression error", "{% if arr[99] is defined %}y{% endif %}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"test arg error", "{% if x is divisibleby(arr[99]) %}y{% endif %}", map[string]interface{}{"x": int64(6), "arr": []interface{}{int64(1)}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderString(tt.template, tt.context)
			require.Error(t, err)
		})
	}
}

func TestEvaluatorTestNegated(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{"is defined", "{% if x is defined %}yes{% else %}no{% endif %}", map[string]interface{}{"x": 1}, "yes"},
		{"is not defined", "{% if x is not defined %}yes{% else %}no{% endif %}", map[string]interface{}{}, "yes"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvaluatorContains(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{"string in string", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": "ell", "b": "hello"}, "yes"},
		{"string not in string", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": "zzz", "b": "hello"}, "no"},
		{"int in slice", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": int64(2), "b": []interface{}{int64(1), int64(2)}}, "yes"},
		{"int not in slice", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": int64(9), "b": []interface{}{int64(1), int64(2)}}, "no"},
		{"key in map", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": "k", "b": map[string]interface{}{"k": 1}}, "yes"},
		{"key not in map", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": "z", "b": map[string]interface{}{"k": 1}}, "no"},
		{"non-string in string", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": int64(1), "b": "hello"}, "no"},
		{"in unsupported container", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": int64(1), "b": int64(5)}, "no"},
		{"key type mismatch in map", "{% if a in b %}yes{% else %}no{% endif %}", map[string]interface{}{"a": int64(1), "b": map[string]interface{}{"k": 1}}, "no"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvaluatorUnary(t *testing.T) {
	t.Run("not truthy", func(t *testing.T) {
		result, err := RenderString("{% if not x %}yes{% else %}no{% endif %}", map[string]interface{}{"x": false})
		require.NoError(t, err)
		assert.Equal(t, "yes", result)
	})

	t.Run("unknown unary operator", func(t *testing.T) {
		eval := NewEvaluator(nil)
		_, err := eval.evalUnary(&UnaryExpr{Operator: "~", Operand: &LiteralExpr{Value: int64(1)}})
		require.Error(t, err)
	})

	t.Run("unary operand error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		_, err := eval.evalUnary(&UnaryExpr{
			Operator: "not",
			Operand:  &IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}},
		})
		require.Error(t, err)
	})
}

func TestEvaluatorBinaryUnknownOperator(t *testing.T) {
	eval := NewEvaluator(nil)
	_, err := eval.evalBinary(&BinaryExpr{
		Operator: "??",
		Left:     &LiteralExpr{Value: int64(1)},
		Right:    &LiteralExpr{Value: int64(2)},
	})
	require.Error(t, err)
}

func TestEvaluatorExpressionUnknownType(t *testing.T) {
	eval := NewEvaluator(nil)
	_, err := eval.evalExpression(nil)
	require.Error(t, err)
}

func TestEvaluatorCall(t *testing.T) {
	t.Run("call with return value", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.SetContext(map[string]interface{}{
			"greet": func(name string) string { return fmt.Sprintf("hi %s", name) },
		})
		result, err := eval.evalCall(&CallExpr{
			Callee:    &IdentifierExpr{Name: "greet"},
			Arguments: []Expression{&LiteralExpr{Value: "bob"}},
		})
		require.NoError(t, err)
		assert.Equal(t, "hi bob", result)
	})

	t.Run("call with no return value", func(t *testing.T) {
		eval := NewEvaluator(nil)
		called := false
		eval.SetContext(map[string]interface{}{
			"noop": func() { called = true },
		})
		result, err := eval.evalCall(&CallExpr{Callee: &IdentifierExpr{Name: "noop"}})
		require.NoError(t, err)
		assert.Nil(t, result)
		assert.True(t, called)
	})

	t.Run("call non-function", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.SetContext(map[string]interface{}{"x": int64(5)})
		_, err := eval.evalCall(&CallExpr{Callee: &IdentifierExpr{Name: "x"}})
		require.Error(t, err)
	})

	t.Run("call callee error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		_, err := eval.evalCall(&CallExpr{
			Callee: &IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}},
		})
		require.Error(t, err)
	})

	t.Run("call arg error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.SetContext(map[string]interface{}{
			"fn": func(s string) string { return s },
		})
		_, err := eval.evalCall(&CallExpr{
			Callee:    &IdentifierExpr{Name: "fn"},
			Arguments: []Expression{&IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}}},
		})
		require.Error(t, err)
	})

	t.Run("call through render", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.SetContext(map[string]interface{}{
			"upper": func(s string) string { return fmt.Sprintf("%s!", s) },
		})
		lex := NewLexer("{{ upper('hello') }}")
		tokens, err := lex.Tokenize()
		require.NoError(t, err)
		ast, err := NewParser(tokens).Parse()
		require.NoError(t, err)
		result, err := eval.Eval(ast)
		require.NoError(t, err)
		assert.Equal(t, "hello!", result)
	})
}

func TestEvaluatorAddFilterTest(t *testing.T) {
	t.Run("AddFilter on nil map", func(t *testing.T) {
		eval := &Evaluator{}
		eval.AddFilter("custom", func(_ interface{}, _ []interface{}) (interface{}, error) {
			return "filtered", nil
		})
		require.NotNil(t, eval.filters)
		result, err := eval.evalFilter(&FilterExpr{Expression: &LiteralExpr{Value: "x"}, FilterName: "custom"})
		require.NoError(t, err)
		assert.Equal(t, "filtered", result)
	})

	t.Run("AddFilter on populated map", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.AddFilter("custom2", func(_ interface{}, _ []interface{}) (interface{}, error) {
			return "ok", nil
		})
		result, err := eval.evalFilter(&FilterExpr{Expression: &LiteralExpr{Value: "x"}, FilterName: "custom2"})
		require.NoError(t, err)
		assert.Equal(t, "ok", result)
	})

	t.Run("AddTest on nil map", func(t *testing.T) {
		eval := &Evaluator{}
		eval.AddTest("custom", func(_ interface{}, _ []interface{}) (bool, error) {
			return true, nil
		})
		require.NotNil(t, eval.tests)
		result, err := eval.evalTest(&TestExpr{Expression: &LiteralExpr{Value: "x"}, TestName: "custom"})
		require.NoError(t, err)
		assert.Equal(t, true, result)
	})

	t.Run("AddTest on populated map", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.AddTest("custom2", func(_ interface{}, _ []interface{}) (bool, error) {
			return false, nil
		})
		result, err := eval.evalTest(&TestExpr{Expression: &LiteralExpr{Value: "x"}, TestName: "custom2"})
		require.NoError(t, err)
		assert.Equal(t, false, result)
	})

	t.Run("copy-on-write does not mutate global defaults", func(t *testing.T) {
		globalFilters := len(builtinFilters)
		globalTests := len(builtinTests)

		eval := NewEvaluator(nil)
		// Two writes each: the first clones the shared map, the second reuses
		// the now-owned copy without cloning again.
		eval.AddFilter("c1", func(_ interface{}, _ []interface{}) (interface{}, error) { return "1", nil })
		eval.AddFilter("c2", func(_ interface{}, _ []interface{}) (interface{}, error) { return "2", nil })
		eval.AddTest("t1", func(_ interface{}, _ []interface{}) (bool, error) { return true, nil })
		eval.AddTest("t2", func(_ interface{}, _ []interface{}) (bool, error) { return true, nil })

		// The shared global registries must be untouched.
		assert.Equal(t, globalFilters, len(builtinFilters))
		assert.Equal(t, globalTests, len(builtinTests))

		// A second evaluator still sees only the defaults.
		other := NewEvaluator(nil)
		_, ok := other.filters["c1"]
		assert.False(t, ok)
	})

	t.Run("test func error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.AddTest("boom", func(_ interface{}, _ []interface{}) (bool, error) {
			return false, fmt.Errorf("boom")
		})
		_, err := eval.evalTest(&TestExpr{Expression: &LiteralExpr{Value: "x"}, TestName: "boom"})
		require.Error(t, err)
	})
}

func TestEvaluatorInclude(t *testing.T) {
	t.Run("no loader configured", func(t *testing.T) {
		_, err := RenderString("{% include 'partial' %}", nil)
		require.Error(t, err)
	})

	t.Run("include existing template", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"partial": "Hello {{ name }}"})
		eval := NewEvaluator(loader)
		eval.SetContext(map[string]interface{}{"name": "world"})
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: "partial"}})
		require.NoError(t, err)
		assert.Equal(t, "Hello world", buf.String())
	})

	t.Run("include missing template", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: "missing"}})
		require.Error(t, err)
	})

	t.Run("include non-string name", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: int64(5)}})
		require.Error(t, err)
	})

	t.Run("include name expression error", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{
			Template: &IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}},
		})
		require.Error(t, err)
	})

	t.Run("include lexer error", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"bad": "{{ 'unterminated }}"})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: "bad"}})
		require.Error(t, err)
	})

	t.Run("include parser error", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"bad": "{% if %}"})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: "bad"}})
		require.Error(t, err)
	})

	t.Run("include eval error", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"bad": "{{ 1 / 0 }}"})
		eval := NewEvaluator(loader)
		var buf strings.Builder
		err := eval.evalInclude(&buf, &IncludeNode{Template: &LiteralExpr{Value: "bad"}})
		require.Error(t, err)
	})
}

func TestEvaluatorStatementErrors(t *testing.T) {
	t.Run("unknown statement type", func(t *testing.T) {
		eval := NewEvaluator(nil)
		var buf strings.Builder
		err := eval.writeStatement(&buf, nil)
		require.Error(t, err)
	})

	t.Run("variable node error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		var buf strings.Builder
		err := eval.writeStatement(&buf, &VariableNode{
			Expression: &IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}},
		})
		require.Error(t, err)
	})

	t.Run("for non-iterable", func(t *testing.T) {
		_, err := RenderString("{% for x in v %}{{ x }}{% endfor %}", map[string]interface{}{"v": int64(5)})
		require.Error(t, err)
	})

	t.Run("for iterable expression error", func(t *testing.T) {
		eval := NewEvaluator(nil)
		var buf strings.Builder
		err := eval.evalFor(&buf, &ForNode{
			Variables: []string{"x"},
			Iterable:  &IndexExpr{Object: &LiteralExpr{Value: int64(5)}, Index: &LiteralExpr{Value: int64(0)}},
		})
		require.Error(t, err)
	})

	t.Run("for body error", func(t *testing.T) {
		_, err := RenderString("{% for x in v %}{{ 1 / 0 }}{% endfor %}", map[string]interface{}{"v": []interface{}{1}})
		require.Error(t, err)
	})

	t.Run("for map body error", func(t *testing.T) {
		_, err := RenderString("{% for k in v %}{{ 1 / 0 }}{% endfor %}", map[string]interface{}{"v": map[string]interface{}{"a": 1}})
		require.Error(t, err)
	})

	t.Run("if condition error", func(t *testing.T) {
		_, err := RenderString("{% if 1 / 0 %}y{% endif %}", nil)
		require.Error(t, err)
	})

	t.Run("if body error", func(t *testing.T) {
		_, err := RenderString("{% if true %}{{ 1 / 0 }}{% endif %}", nil)
		require.Error(t, err)
	})

	t.Run("elif condition error", func(t *testing.T) {
		_, err := RenderString("{% if false %}a{% elif 1 / 0 %}b{% endif %}", nil)
		require.Error(t, err)
	})

	t.Run("elif body error", func(t *testing.T) {
		_, err := RenderString("{% if false %}a{% elif true %}{{ 1 / 0 }}{% endif %}", nil)
		require.Error(t, err)
	})

	t.Run("else body error", func(t *testing.T) {
		_, err := RenderString("{% if false %}a{% else %}{{ 1 / 0 }}{% endif %}", nil)
		require.Error(t, err)
	})

	t.Run("set value error", func(t *testing.T) {
		_, err := RenderString("{% set x = 1 / 0 %}{{ x }}", nil)
		require.Error(t, err)
	})

	t.Run("set on nil context", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.context = nil
		err := eval.evalSet(&SetNode{Variable: "x", Value: &LiteralExpr{Value: int64(5)}})
		require.NoError(t, err)
		assert.Equal(t, int64(5), eval.context["x"])
	})

	t.Run("for on nil context", func(t *testing.T) {
		eval := NewEvaluator(nil)
		eval.context = nil
		var buf strings.Builder
		err := eval.evalFor(&buf, &ForNode{
			Variables: []string{"x"},
			Iterable:  &LiteralExpr{Value: []interface{}{int64(1)}},
			Body:      []Statement{&VariableNode{Expression: &IdentifierExpr{Name: "x"}}},
		})
		require.NoError(t, err)
	})
}

func TestEvaluatorIsTruthy(t *testing.T) {
	eval := NewEvaluator(nil)
	tests := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"nil", nil, false},
		{"true bool", true, true},
		{"false bool", false, false},
		{"zero int64", int64(0), false},
		{"nonzero int64", int64(3), true},
		{"zero float", 0.0, false},
		{"nonzero float", 1.5, true},
		{"empty string", "", false},
		{"non-empty string", "x", true},
		{"zero int", 0, false},
		{"nonzero int", 7, true},
		{"empty slice", []interface{}{}, false},
		{"non-empty slice", []interface{}{1}, true},
		{"empty map", map[string]interface{}{}, false},
		{"non-empty map", map[string]interface{}{"k": 1}, true},
		{"struct default true", struct{ X int }{}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, eval.isTruthy(tt.value))
		})
	}
}

func TestEvaluatorForShadowAndErrors(t *testing.T) {
	t.Run("loop var shadows existing context var", func(t *testing.T) {
		result, err := RenderString(
			"{% for x in items %}{{ x }}{% endfor %}-{{ x }}",
			map[string]interface{}{"x": "original", "items": []interface{}{"a", "b"}},
		)
		require.NoError(t, err)
		assert.Equal(t, "ab-original", result)
	})

	t.Run("map iteration unpack error", func(t *testing.T) {
		_, err := RenderString(
			"{% for k, v in items %}{{ k }}{% endfor %}",
			map[string]interface{}{"items": map[string]interface{}{"a": 1}},
		)
		require.Error(t, err)
	})
}

func TestEvaluatorSubExpressionErrors(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
	}{
		{"binary left error", "{{ arr[99] + 1 }}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"binary right error", "{{ 1 + arr[99] }}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"attribute object error", "{{ arr[99].name }}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"index object error", "{{ arr[99][0] }}", map[string]interface{}{"arr": []interface{}{int64(1)}}},
		{"index index error", "{{ m[arr[99]] }}", map[string]interface{}{"m": map[string]interface{}{"k": 1}, "arr": []interface{}{int64(1)}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := RenderString(tt.template, tt.context)
			require.Error(t, err)
		})
	}
}

func TestEvaluatorTestWithArgs(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{"divisibleby true", "{% if n is divisibleby(3) %}yes{% else %}no{% endif %}", map[string]interface{}{"n": int64(6)}, "yes"},
		{"divisibleby false", "{% if n is divisibleby(4) %}yes{% else %}no{% endif %}", map[string]interface{}{"n": int64(6)}, "no"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestEvaluatorLess(t *testing.T) {
	eval := NewEvaluator(nil)
	tests := []struct {
		name     string
		left     interface{}
		right    interface{}
		expected bool
	}{
		{"int64<int64", int64(1), int64(2), true},
		{"int64<int", int64(1), 2, true},
		{"int<int", 1, 2, true},
		{"int<int64", 1, int64(2), true},
		{"float<float", 1.0, 2.0, true},
		{"string<string", "a", "b", true},
		{"incompatible", int64(1), "x", false},
		{"float<int incompatible", 1.0, int64(2), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, eval.less(tt.left, tt.right))
		})
	}
}

func BenchmarkEval(b *testing.B) {
	source := `{% for item in items %}{{ item.name }}={{ item.value }}{% if item.active %}*{% endif %} {% endfor %}`
	tokens, err := NewLexer(source).Tokenize()
	if err != nil {
		b.Fatal(err)
	}
	ast, err := NewParser(tokens).Parse()
	if err != nil {
		b.Fatal(err)
	}

	items := make([]interface{}, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, map[string]interface{}{
			"name":   "item",
			"value":  int64(i),
			"active": i%2 == 0,
		})
	}
	ctx := map[string]interface{}{"items": items}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		eval := NewEvaluator(nil)
		eval.SetContext(ctx)
		if _, err := eval.Eval(ast); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderConditional(b *testing.B) {
	source := `{% for n in nums %}{% if n >= 90 %}A{% elif n >= 80 %}B{% elif n >= 70 %}C{% else %}F{% endif %}{% endfor %}`
	tmpl, err := NewEnvironment(nil).FromString(source)
	if err != nil {
		b.Fatal(err)
	}
	nums := make([]interface{}, 0, 30)
	for i := 0; i < 30; i++ {
		nums = append(nums, int64(60+i))
	}
	ctx := map[string]interface{}{"nums": nums}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := tmpl.Render(ctx); err != nil {
			b.Fatal(err)
		}
	}
}
