package gojinja2

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderString(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]any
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
			context:  map[string]any{"name": "Alice"},
			expected: "Hello Alice",
		},
		{
			name:     "multiple variables",
			template: "{{ greeting }} {{ name }}",
			context:  map[string]any{"greeting": "Hello", "name": "Bob"},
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

	result, err := tmpl.Render(map[string]any{"title": "Test"})
	require.NoError(t, err)
	assert.Equal(t, "Header: Test Content Footer", result)
}

func TestEnvironment(t *testing.T) {
	t.Run("custom filter", func(t *testing.T) {
		env := NewEnvironment(nil)
		env.AddFilter("double", func(value any, _ []any) (any, error) {
			if num, ok := value.(int64); ok {
				return num * 2, nil
			}
			return value, nil
		})

		tmpl, err := env.FromString("{{ num | double }}")
		require.NoError(t, err)

		result, err := tmpl.Render(map[string]any{"num": int64(5)})
		require.NoError(t, err)
		assert.Equal(t, "10", result)
	})

	t.Run("custom test", func(t *testing.T) {
		env := NewEnvironment(nil)
		env.AddTest("positive", func(value any, _ []any) (bool, error) {
			if num, ok := value.(int64); ok {
				return num > 0, nil
			}
			return false, nil
		})

		tmpl, err := env.FromString("{% if num is positive %}yes{% else %}no{% endif %}")
		require.NoError(t, err)

		result, err := tmpl.Render(map[string]any{"num": int64(5)})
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

	result, err := tmpl.Render(map[string]any{"content": "Hello"})
	require.NoError(t, err)
	assert.Equal(t, "Base: Hello", result)
}

func TestCustomDelimiters(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]any
		setup    func(*Environment)
		expected string
	}{
		{
			name:     "custom variable delimiters",
			template: "[[ name ]]",
			context:  map[string]any{"name": "World"},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
			},
			expected: "World",
		},
		{
			name:     "custom block delimiters",
			template: "[% if true %]yes[% endif %]",
			context:  map[string]any{},
			setup: func(env *Environment) {
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "yes",
		},
		{
			name:     "custom comment delimiters",
			template: "before[* comment *]after",
			context:  map[string]any{},
			setup: func(env *Environment) {
				env.SetCommentDelimiters("[*", "*]")
			},
			expected: "beforeafter",
		},
		{
			name:     "all custom delimiters",
			template: "[% if true %]Hello [[ name ]][% endif %][* comment *]",
			context:  map[string]any{"name": "World"},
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
			context:  map[string]any{"items": []any{"a", "b", "c"}},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "a b c ",
		},
		{
			name:     "custom delimiters with filters",
			template: "[[ name | upper ]]",
			context:  map[string]any{"name": "hello"},
			setup: func(env *Environment) {
				env.SetVariableDelimiters("[[", "]]")
			},
			expected: "HELLO",
		},
		{
			name:     "custom delimiters with whitespace control",
			template: "[%- if true -%]test[%- endif -%]",
			context:  map[string]any{},
			setup: func(env *Environment) {
				env.SetBlockDelimiters("[%", "%]")
			},
			expected: "test",
		},
		{
			name:     "custom comment with whitespace control",
			template: "before[*- comment -*]after",
			context:  map[string]any{},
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
		result, err := tmpl.Render(map[string]any{"name": "World"})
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
		result, err := RenderString("Hi {{ name }}", map[string]any{"name": "Bob"})
		require.NoError(t, err)
		assert.Equal(t, "Hi Bob", result)
	})

	t.Run("error", func(t *testing.T) {
		_, err := RenderString("{% if %}x{% endif %}", nil)
		require.Error(t, err)
	})
}

func benchContext() map[string]any {
	items := make([]any, 0, 20)
	for i := range 20 {
		items = append(items, map[string]any{
			"name":   "item",
			"value":  int64(i),
			"active": i%2 == 0,
		})
	}
	return map[string]any{"items": items}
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

	ctx := map[string]any{
		"name":  "world",
		"cond":  true,
		"items": []any{"a", "b", "c"},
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
	r1, err := tmpl.Render(map[string]any{"name": "a"})
	require.NoError(t, err)
	assert.Equal(t, "Hello a", r1)
	require.NotNil(t, tmpl.ast)
	cached := tmpl.ast

	// Second render reuses the cached AST (no recompile) and reflects new context.
	r2, err := tmpl.Render(map[string]any{"name": "b"})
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

	ctx := map[string]any{
		"name":  "world",
		"cond":  true,
		"items": []any{"a", "b"},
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

func TestRenderExpressionRegressions(t *testing.T) {
	type nested struct{ Label string }
	type record struct {
		*nested
		Name, private string
	}
	ctx := map[string]any{
		"absentKey": 2,
		"x":         3,
		"café":      "é猫🐈",
		"fraction":  float32(1.5),
		"empty":     float32(0),
		"record":    &record{Name: "name", private: "hidden"},
		"ints":      map[int]string{1: "one"},
		"anymap":    map[any]int{"k": 42},
		"rows":      []map[string]any{{"id": "a", "rank": 1}, {"id": "b", "rank": 1}, {"id": "c", "rank": 2}},
	}
	for source, want := range map[string]string{
		"{{ -x }} {{ +x }} {{ -fraction }}":                                 "-3 3 -1.5",
		"{{ -9223372036854775808 }}":                                        "-9223372036854775808",
		"{{ -5.5 % 2 }} {{ 5.5 % -2 }}":                                     "0.5 -0.5",
		"{{ 9223372036854775807 < 9223372036854775808.0 }}":                 "True",
		"{{ -9223372036854775808 > -1e20 }}":                                "True",
		"{{ 3 < 3.5 and 3 == 3.0 }}":                                        "True",
		"{{ ints[absentKey] is undefined }}":                                "True",
		`{{ 'a\rb\q' }}`:                                                    "a\rb\\q",
		"{{ 'x'|count }}{{ '<'|e }}{{ 0|d('fallback',false) }}":             "1&lt;0",
		"{{ 1 not in [2] and 3 >= 2 > 1 }}":                                 "True",
		"{{ 3 < 2 < (1/0) }}":                                               "False",
		"{{ -2e-1 * 10 }}|{{ '4.9'|int }}":                                  "-2|4",
		"{{ True and None is none }}":                                       "True",
		"{{ [x, 2*x, [x+1]][2][0] }}":                                       "4",
		"{{ [x, 2*x]|join(',') }}":                                          "3,6",
		"{{ [1,2] | length is even }}":                                      "True",
		"{{ [2,1] | sort[0] }}":                                             "1",
		"{{ x == 3 and x in [3] }}":                                         "True",
		"{{ 'yes' or (1/0) }}|{{ '' and (1/0) }}":                           "yes|",
		"{{ false or x }}":                                                  "3",
		"{{ 7/2 }}|{{ fraction*x }}|{{ -5%3 }}":                             "3.5|4.5|1",
		"{{ empty or 'zero' }}":                                             "zero",
		"{{ 9007199254740993 > 9007199254740992.0 }}":                       "True",
		"{{ [9007199254740993, 0]|sum }}":                                   "9007199254740993",
		"{{ [9007199254740993,9007199254740992]|min }}":                     "9007199254740992",
		"{{ café[1] }}|{{ café[-1] }}|{{ [1,2][-2] }}":                      "猫|🐈|1",
		"{{ café|length }} {{ café|list|join('.') }} {{ café|capitalize }}": "3 é.猫.🐈 É猫🐈",
		"{{ café|first }} {{ café|last }} {{ café|reverse }}":               "é 🐈 🐈猫é",
		"{% for c in café %}{{ c }}.{% endfor %}":                           "é.猫.🐈.",
		"{{ café|center(5) }}":                                              " é猫🐈 ",
		"{{ 'é猫🐈🐈'|truncate(3,true,'.',0) }}":                               "é猫.",
		"{{ café|wordwrap(2,true,'/') }}":                                   "é猫/🐈",
		"{{ 'É' is upper }}|{{ 'é' is lower }}":                             "True|True",
		"{{ record.Name }}|{{ record.private }}|{{ record.Label }}|{{ record|attr('private') }}": "name|||",
		"{{ ints|attr('missing') }}|{{ anymap[[1]] }}|{{ [1] in anymap }}":                       "||False",
		"{{ rows|sort(true,false,'rank')|map('attribute','id')|join('') }}":                      "cab",
		"{{ [1,'1',1,[1],['1']]|unique|length }}":                                                "4",
		"{{ [1]|batch(9223372036854775807)|first|first }}":                                       "1",
		"{{ 'a' -}}{{ 'b' }} c":  "ab c",
		"a {# one #}{#- two #}b": "a b",
		`{{ '\\n' }}`:            `\n`,
	} {
		t.Run(source, func(t *testing.T) {
			got, err := RenderString(source, ctx)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
}

func TestRenderRejectsMalformedSyntax(t *testing.T) {
	for _, source := range []string{
		"{{ 1 not 2 }}", "{{ name|upper. }}", "{% if true stray %}{% endif %}",
		"{# unterminated", "{{ 9223372036854775808 }}", "{{ 1 ! 2 }}", "{{ 1 @ }}", "{{ (1 }}", "{{ items[0 }}",
		"{{ [1 2] }}", "{{ f(1 2) }}", "{{ 1 is even(1 2) }}", "{{ 1|default(1 2) }}",
		"{% if true %}{% endfor %}{% endif %}", "{% if true %}{% else %}{% else %}{% endif %}",
	} {
		t.Run(source, func(t *testing.T) {
			_, err := RenderString(source, nil)
			require.Error(t, err)
		})
	}
}

func TestRenderCalls(t *testing.T) {
	failure := errors.New("lookup failed")
	ctx := map[string]any{
		"join":      func(sep string, values ...string) string { return strings.Join(values, sep) },
		"nilarg":    func(value *string) bool { return value == nil },
		"lookup":    func() (string, error) { return "", failure },
		"nilfn":     (func())(nil),
		"bytevalue": func(v uint8) int { return int(v) },
		"signed":    func(v int8) (int8, error) { return v, nil },
		"check":     func() error { return nil },
	}
	calls := 0
	ctx["middle"] = func() int { calls++; return 2 }
	result, err := RenderString("{{ 1 < middle() < 3 }}", ctx)
	require.NoError(t, err)
	require.Equal(t, "True", result)
	require.Equal(t, 1, calls)
	got, err := RenderString("{{ join('-', 'a', 'b') }}:{{ nilarg(missing) }}:{{ bytevalue(255) }}", ctx)
	require.NoError(t, err)
	require.Equal(t, "a-b:True:255", got)
	got, err = RenderString("{{ signed(-128) }}{{ check() }}", ctx)
	require.NoError(t, err)
	require.Equal(t, "-128", got)
	for _, source := range []string{"{{ join() }}", "{{ join(1) }}", "{{ join('-',1) }}", "{{ nilarg(1,2) }}", "{{ nilfn() }}", "{{ bytevalue(256) }}", "{{ bytevalue(-1) }}", "{{ signed(-129) }}", "{{ signed(128) }}"} {
		_, err = RenderString(source, ctx)
		require.Error(t, err)
	}
	_, err = RenderString("{{ lookup() }}", ctx)
	require.ErrorIs(t, err, failure)
}

func TestIncludeUsesRenderEnvironment(t *testing.T) {
	env := NewEnvironment(NewStringLoader(map[string]string{
		"child": "[[ values|select('large')|map('double')|join(',') ]][% set x = 9 %]",
	}))
	env.SetVariableDelimiters("[[", "]]")
	env.SetBlockDelimiters("[%", "%]")
	env.AddFilter("double", func(v any, _ []any) (any, error) { return 2 * v.(int), nil })
	env.AddTest("large", func(v any, _ []any) (bool, error) { return v.(int) > 1, nil })
	tmpl, err := env.FromString("[% include 'child' %]/[[ x ]]/[[ values[0]]]")
	require.NoError(t, err)
	ctx := map[string]any{"values": []int{1, 2, 3}, "x": 4}
	got, err := tmpl.Render(ctx)
	require.NoError(t, err)
	require.Equal(t, "4,6/4/1", got)
	env.SetVariableDelimiters("{{", "}}")
	got, err = tmpl.Render(ctx)
	require.NoError(t, err)
	require.Contains(t, got, "/[[ x ]]/[[ values[0]]]")
}

func TestIncludeDepth(t *testing.T) {
	env := NewEnvironment(NewStringLoader(map[string]string{
		"recursive": "{% if n %}{{ n }}{% set n = n-1 %}{% include 'recursive' %}{% endif %}",
		"cycle":     "{% include 'cycle' %}",
	}))
	tmpl, err := env.GetTemplate("recursive")
	require.NoError(t, err)
	got, err := tmpl.Render(map[string]any{"n": 3})
	require.NoError(t, err)
	require.Equal(t, "321", got)
	tmpl, err = env.GetTemplate("cycle")
	require.NoError(t, err)
	_, err = tmpl.Render(nil)
	require.ErrorContains(t, err, "maximum include depth")
}

func TestInvalidDelimiters(t *testing.T) {
	for _, d := range []Delimiters{
		{},
		{
			BlockStart:    "[[",
			BlockEnd:      "]]",
			VariableStart: "[[",
			VariableEnd:   "]]",
			CommentStart:  "[*",
			CommentEnd:    "*]",
		},
	} {
		l := NewLexer("ordinary text")
		l.SetDelimiters(d)
		_, err := l.Tokenize()
		require.Error(t, err)
	}
}

func TestConcurrentRender(t *testing.T) {
	env := NewEnvironment(nil)
	tmpl, err := env.FromString("{% set total = 0 %}{% for n in numbers %}{% set total = total+n %}{% endfor %}{{ total }}")
	require.NoError(t, err)
	ctx := map[string]any{"numbers": []int{1, 2, 3}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			<-start
			got, err := tmpl.Render(ctx)
			if err != nil || got != "6" {
				t.Errorf("Render() = %q, %v", got, err)
			}
		})
	}
	close(start)
	wg.Wait()
	require.Len(t, ctx, 1)
}

func TestFileSystemLoaderRoot(t *testing.T) {
	parent := t.TempDir()
	_, err := NewFileSystemLoader(filepath.Join(parent, "missing")).Load("file")
	require.ErrorIs(t, err, os.ErrNotExist)
	root := filepath.Join(parent, "templates")
	require.NoError(t, os.Mkdir(root, 0700))
	require.NoError(t, os.WriteFile(filepath.Join(parent, "outside"), []byte("external"), 0600))
	loader := NewFileSystemLoader(root)
	_, err = loader.Load("../outside")
	require.Error(t, err)
	if err := os.Symlink(parent, filepath.Join(root, "link")); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	_, err = loader.Load(filepath.Join("link", "outside"))
	require.Error(t, err)
}
