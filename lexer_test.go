package jinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWhitespaceControl(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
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
			context:  map[string]interface{}{"items": []interface{}{"a", "b"}},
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
