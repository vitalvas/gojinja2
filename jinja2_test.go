package jinja2

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderString(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "simple text",
			template: "Hello World",
			context:  nil,
			expected: "Hello World",
		},
		{
			name:     "variable substitution",
			template: "Hello {{ name }}",
			context:  map[string]interface{}{"name": "Alice"},
			expected: "Hello Alice",
		},
		{
			name:     "multiple variables",
			template: "{{ greeting }} {{ name }}",
			context:  map[string]interface{}{"greeting": "Hello", "name": "Bob"},
			expected: "Hello Bob",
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

func TestFileSystemLoader(t *testing.T) {
	tmpDir := t.TempDir()

	err := os.WriteFile(filepath.Join(tmpDir, "header.html"), []byte("HEADER"), 0644)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "base.html"), []byte("{% include 'header.html' %} BODY"), 0644)
	require.NoError(t, err)

	loader := NewFileSystemLoader(tmpDir)
	env := NewEnvironment(loader)

	tmpl, err := env.GetTemplate("base.html")
	require.NoError(t, err)

	result, err := tmpl.Render(nil)
	require.NoError(t, err)
	assert.Equal(t, "HEADER BODY", result)
}

func TestInclude(t *testing.T) {
	templates := map[string]string{
		"header.html": "Header: {{ title }}",
		"footer.html": "Footer",
		"main.html":   "{% include 'header.html' %} Content {% include 'footer.html' %}",
	}

	loader := NewStringLoader(templates)
	env := NewEnvironment(loader)

	tmpl, err := env.GetTemplate("main.html")
	require.NoError(t, err)

	result, err := tmpl.Render(map[string]interface{}{"title": "Test"})
	require.NoError(t, err)
	assert.Equal(t, "Header: Test Content Footer", result)
}

func TestEnvironment(t *testing.T) {
	t.Run("custom filter", func(t *testing.T) {
		env := NewEnvironment(nil)
		env.AddFilter("double", func(value interface{}, _ []interface{}) (interface{}, error) {
			if num, ok := value.(int64); ok {
				return num * 2, nil
			}
			return value, nil
		})

		tmpl, err := env.FromString("{{ num | double }}")
		require.NoError(t, err)

		result, err := tmpl.Render(map[string]interface{}{"num": int64(5)})
		require.NoError(t, err)
		assert.Equal(t, "10", result)
	})

	t.Run("custom test", func(t *testing.T) {
		env := NewEnvironment(nil)
		env.AddTest("positive", func(value interface{}, _ []interface{}) (bool, error) {
			if num, ok := value.(int64); ok {
				return num > 0, nil
			}
			return false, nil
		})

		tmpl, err := env.FromString("{% if num is positive %}yes{% else %}no{% endif %}")
		require.NoError(t, err)

		result, err := tmpl.Render(map[string]interface{}{"num": int64(5)})
		require.NoError(t, err)
		assert.Equal(t, "yes", result)
	})
}

func TestStringLoader(t *testing.T) {
	loader := NewStringLoader(map[string]string{
		"base.html": "Base: {{ content }}",
	})

	env := NewEnvironment(loader)
	tmpl, err := env.GetTemplate("base.html")
	require.NoError(t, err)

	result, err := tmpl.Render(map[string]interface{}{"content": "Hello"})
	require.NoError(t, err)
	assert.Equal(t, "Base: Hello", result)
}

func TestCustomDelimiters(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		setup    func(*Environment)
		expected string
	}{
		{
			name:     "custom variable delimiters",
			template: "[[ name ]]",
			context:  map[string]interface{}{"name": "World"},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
			},
			expected: "World",
		},
		{
			name:     "custom block delimiters",
			template: "[% if true %]yes[% endif %]",
			context:  map[string]interface{}{},
			setup: func(env *Environment) {
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "yes",
		},
		{
			name:     "custom comment delimiters",
			template: "before[* comment *]after",
			context:  map[string]interface{}{},
			setup: func(env *Environment) {
				env.SetCommentDelimiters("[*", "*]")
			},
			expected: "beforeafter",
		},
		{
			name:     "all custom delimiters",
			template: "[% if true %]Hello [[ name ]][% endif %][* comment *]",
			context:  map[string]interface{}{"name": "World"},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
				env.SetBlockDelimiters("[%", "%]")
				env.SetCommentDelimiters("[*", "*]")
			},
			expected: "Hello World",
		},
		{
			name:     "custom delimiters with for loop",
			template: "[% for item in items %][[ item ]] [% endfor %]",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "a b c ",
		},
		{
			name:     "custom delimiters with filters",
			template: "[[ name | upper ]]",
			context:  map[string]interface{}{"name": "hello"},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
			},
			expected: "HELLO",
		},
		{
			name:     "custom delimiters with whitespace control",
			template: "[%- if true -%]test[%- endif -%]",
			context:  map[string]interface{}{},
			setup: func(env *Environment) {
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "test",
		},
		{
			name:     "custom comment with whitespace control",
			template: "before[*- comment -*]after",
			context:  map[string]interface{}{},
			setup: func(env *Environment) {
				env.SetCommentDelimiters("[*", "*]")
			},
			expected: "beforeafter",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := NewEnvironment(nil)
			if tt.setup != nil {
				tt.setup(env)
			}

			tmpl, err := env.FromString(tt.template)
			require.NoError(t, err)

			result, err := tmpl.Render(tt.context)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}
