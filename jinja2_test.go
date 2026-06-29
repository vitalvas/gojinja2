package gojinja2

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

func TestLoadersCoverage(t *testing.T) {
	t.Run("filesystem load success", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "tpl.txt")
		require.NoError(t, os.WriteFile(path, []byte("file content"), 0644))

		loader := NewFileSystemLoader(dir)
		content, err := loader.Load("tpl.txt")
		require.NoError(t, err)
		assert.Equal(t, "file content", content)
	})

	t.Run("filesystem load missing file", func(t *testing.T) {
		loader := NewFileSystemLoader(t.TempDir())
		_, err := loader.Load("missing.txt")
		require.Error(t, err)
	})

	t.Run("string load present", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"a": "value-a"})
		content, err := loader.Load("a")
		require.NoError(t, err)
		assert.Equal(t, "value-a", content)
	})

	t.Run("string load missing", func(t *testing.T) {
		loader := NewStringLoader(map[string]string{"a": "value-a"})
		_, err := loader.Load("b")
		require.Error(t, err)
	})
}

func TestGetTemplateCoverage(t *testing.T) {
	t.Run("no loader configured", func(t *testing.T) {
		env := NewEnvironment(nil)
		_, err := env.GetTemplate("any")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no loader configured")
	})

	t.Run("loader with present template", func(t *testing.T) {
		env := NewEnvironment(NewStringLoader(map[string]string{"a": "hello"}))
		tmpl, err := env.GetTemplate("a")
		require.NoError(t, err)
		assert.Equal(t, "hello", tmpl.source)
	})

	t.Run("loader with missing template", func(t *testing.T) {
		env := NewEnvironment(NewStringLoader(map[string]string{"a": "hello"}))
		_, err := env.GetTemplate("missing")
		require.Error(t, err)
	})
}

func TestRenderErrorPaths(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		env := NewEnvironment(nil)
		tmpl, err := env.FromString("Hello {{ name }}")
		require.NoError(t, err)
		result, err := tmpl.Render(map[string]interface{}{"name": "World"})
		require.NoError(t, err)
		assert.Equal(t, "Hello World", result)
	})

	t.Run("lexer error", func(t *testing.T) {
		env := NewEnvironment(nil)
		tmpl, err := env.FromString("{{ 'unterminated }}")
		require.NoError(t, err)
		_, err = tmpl.Render(nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "lexer error")
	})

	t.Run("parser error", func(t *testing.T) {
		env := NewEnvironment(nil)
		tmpl, err := env.FromString("{% if %}body{% endif %}")
		require.NoError(t, err)
		_, err = tmpl.Render(nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "parser error")
	})

	t.Run("evaluation error", func(t *testing.T) {
		env := NewEnvironment(nil)
		tmpl, err := env.FromString("{% include 'missing.html' %}")
		require.NoError(t, err)
		_, err = tmpl.Render(nil)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "evaluation error")
	})
}

func TestRenderStringCoverage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		result, err := RenderString("Hi {{ name }}", map[string]interface{}{"name": "Bob"})
		require.NoError(t, err)
		assert.Equal(t, "Hi Bob", result)
	})

	t.Run("error", func(t *testing.T) {
		_, err := RenderString("{% if %}x{% endif %}", nil)
		require.Error(t, err)
	})
}

func benchContext() map[string]interface{} {
	items := make([]interface{}, 0, 20)
	for i := 0; i < 20; i++ {
		items = append(items, map[string]interface{}{
			"name":   "item",
			"value":  int64(i),
			"active": i%2 == 0,
		})
	}
	return map[string]interface{}{"items": items}
}

func BenchmarkRenderString(b *testing.B) {
	source := `{% for item in items %}{{ item.name | upper }}={{ item.value }}{% if item.active %}*{% endif %} {% endfor %}`
	ctx := benchContext()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := RenderString(source, ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRenderTemplate(b *testing.B) {
	source := `{% for item in items %}{{ item.name | upper }}={{ item.value }}{% if item.active %}*{% endif %} {% endfor %}`
	tmpl, err := NewEnvironment(nil).FromString(source)
	if err != nil {
		b.Fatal(err)
	}
	ctx := benchContext()

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := tmpl.Render(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzRenderString(f *testing.F) {
	seeds := []string{
		"",
		"hello {{ name }}",
		"{% for x in items %}{{ x }}{% endfor %}",
		"{% if cond %}yes{% else %}no{% endif %}",
		"{{ 'a' + 'b' | upper }}",
		"{{ items | join(', ') }}",
		"{{",
		"{% endfor %}",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	ctx := map[string]interface{}{
		"name":  "world",
		"cond":  true,
		"items": []interface{}{"a", "b", "c"},
		"x":     int64(1),
	}

	f.Fuzz(func(_ *testing.T, input string) {
		// RenderString must never panic on arbitrary input; an error is acceptable.
		_, _ = RenderString(input, ctx)
	})
}

func TestTemplateASTCache(t *testing.T) {
	tmpl, err := NewEnvironment(nil).FromString("Hello {{ name }}")
	require.NoError(t, err)

	// First render compiles and caches the AST.
	r1, err := tmpl.Render(map[string]interface{}{"name": "a"})
	require.NoError(t, err)
	assert.Equal(t, "Hello a", r1)
	require.NotNil(t, tmpl.ast)
	cached := tmpl.ast

	// Second render reuses the cached AST (no recompile) and reflects new context.
	r2, err := tmpl.Render(map[string]interface{}{"name": "b"})
	require.NoError(t, err)
	assert.Equal(t, "Hello b", r2)
	assert.Same(t, cached, tmpl.ast)
}

func FuzzRenderCustomDelimiters(f *testing.F) {
	seeds := []string{
		"",
		"[[ name ]]",
		"[% for x in items %][[ x ]][% endfor %]",
		"[* comment *]",
		"[% if cond %]y[% else %]n[% endif %]",
		"[[",
		"[% endfor %]",
		"mixed {{ ignored }} [[ name ]]",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	ctx := map[string]interface{}{
		"name":  "world",
		"cond":  true,
		"items": []interface{}{"a", "b"},
		"x":     int64(1),
	}

	f.Fuzz(func(_ *testing.T, input string) {
		// Rendering with non-default delimiters must never panic; an error is
		// acceptable. This exercises a distinct lexer configuration path.
		env := NewEnvironment(nil)
		env.SetVariableDelimiters("[[", "]]")
		env.SetBlockDelimiters("[%", "%]")
		env.SetCommentDelimiters("[*", "*]")
		tmpl, err := env.FromString(input)
		if err != nil {
			return
		}
		_, _ = tmpl.Render(ctx)
	})
}
