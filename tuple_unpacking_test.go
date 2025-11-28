package jinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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
