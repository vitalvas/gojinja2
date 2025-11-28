package jinja2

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
