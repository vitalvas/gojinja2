package gojinja2

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilters(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]any
		expected string
	}{
		{
			name:     "upper filter",
			template: "{{ name | upper }}",
			context:  map[string]any{"name": "alice"},
			expected: "ALICE",
		},
		{
			name:     "lower filter",
			template: "{{ name | lower }}",
			context:  map[string]any{"name": "ALICE"},
			expected: "alice",
		},
		{
			name:     "capitalize filter",
			template: "{{ name | capitalize }}",
			context:  map[string]any{"name": "alice"},
			expected: "Alice",
		},
		{
			name:     "length filter",
			template: "{{ items | length }}",
			context:  map[string]any{"items": []any{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "default filter with value",
			template: "{{ name | default('guest') }}",
			context:  map[string]any{"name": "alice"},
			expected: "alice",
		},
		{
			name:     "default filter without value",
			template: "{{ name | default('guest') }}",
			context:  map[string]any{},
			expected: "guest",
		},
		{
			name:     "join filter",
			template: "{{ items | join(', ') }}",
			context:  map[string]any{"items": []any{"a", "b", "c"}},
			expected: "a, b, c",
		},
		{
			name:     "first filter",
			template: "{{ items | first }}",
			context:  map[string]any{"items": []any{1, 2, 3}},
			expected: "1",
		},
		{
			name:     "last filter",
			template: "{{ items | last }}",
			context:  map[string]any{"items": []any{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "replace filter",
			template: "{{ text | replace('foo', 'bar') }}",
			context:  map[string]any{"text": "foo is foo"},
			expected: "bar is bar",
		},
		{
			name:     "title filter",
			template: "{{ text | title }}",
			context:  map[string]any{"text": "hello world"},
			expected: "Hello World",
		},
		{
			name:     "trim filter",
			template: "{{ text | trim }}",
			context:  map[string]any{"text": "  hello  "},
			expected: "hello",
		},
		{
			name:     "reverse filter",
			template: "{{ items | reverse | join(',') }}",
			context:  map[string]any{"items": []any{"a", "b", "c"}},
			expected: "c,b,a",
		},
		{
			name:     "abs filter",
			template: "{{ num | abs }}",
			context:  map[string]any{"num": int64(-5)},
			expected: "5",
		},
		{
			name:     "escape filter",
			template: "{{ text | escape }}",
			context:  map[string]any{"text": "<script>alert('xss')</script>"},
			expected: "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;",
		},
		{
			name:     "forceescape filter",
			template: "{{ text | forceescape }}",
			context:  map[string]any{"text": "<div>Test</div>"},
			expected: "&lt;div&gt;Test&lt;/div&gt;",
		},
		{
			name:     "safe filter",
			template: "{{ text | safe }}",
			context:  map[string]any{"text": "<b>bold</b>"},
			expected: "<b>bold</b>",
		},
		{
			name:     "int filter",
			template: "{{ num | int }}",
			context:  map[string]any{"num": "42"},
			expected: "42",
		},
		{
			name:     "float filter",
			template: "{{ num | float }}",
			context:  map[string]any{"num": "3.14"},
			expected: "3.14",
		},
		{
			name:     "string filter",
			template: "{{ num | string }}",
			context:  map[string]any{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "list filter",
			template: "{{ items | list | length }}",
			context:  map[string]any{"items": []any{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "abs with float",
			template: "{{ num | abs }}",
			context:  map[string]any{"num": -3.5},
			expected: "3.5",
		},
		{
			name:     "abs with int",
			template: "{{ num | abs }}",
			context:  map[string]any{"num": -10},
			expected: "10",
		},
		{
			name:     "int filter with int64",
			template: "{{ num | int }}",
			context:  map[string]any{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "int filter with float",
			template: "{{ num | int }}",
			context:  map[string]any{"num": 3.14},
			expected: "3",
		},
		{
			name:     "float filter with int64",
			template: "{{ num | float }}",
			context:  map[string]any{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "float filter with int",
			template: "{{ num | float }}",
			context:  map[string]any{"num": 42},
			expected: "42",
		},
		{
			name:     "list filter with string",
			template: "{{ val | list | length }}",
			context:  map[string]any{"val": "hello"},
			expected: "5",
		},
		{
			name:     "first filter with empty list",
			template: "{{ items | first }}",
			context:  map[string]any{"items": []any{}},
			expected: "",
		},
		{
			name:     "last filter with empty list",
			template: "{{ items | last }}",
			context:  map[string]any{"items": []any{}},
			expected: "",
		},
		{
			name:     "length filter with string",
			template: "{{ text | length }}",
			context:  map[string]any{"text": "hello"},
			expected: "5",
		},
		{
			name:     "length filter with map",
			template: "{{ data | length }}",
			context:  map[string]any{"data": map[string]any{"a": 1, "b": 2}},
			expected: "2",
		},
		{
			name:     "capitalize empty string",
			template: "{{ text | capitalize }}",
			context:  map[string]any{"text": ""},
			expected: "",
		},
		{
			name:     "abs with positive int64",
			template: "{{ num | abs }}",
			context:  map[string]any{"num": int64(5)},
			expected: "5",
		},
		{
			name:     "select filter with odd test",
			template: "{{ numbers | select('odd') | list | length }}",
			context:  map[string]any{"numbers": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "3",
		},
		{
			name:     "select filter with even test",
			template: "{{ numbers | select('even') | join(',') }}",
			context:  map[string]any{"numbers": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "2,4",
		},
		{
			name:     "reject filter with odd test",
			template: "{{ numbers | reject('odd') | join(',') }}",
			context:  map[string]any{"numbers": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "2,4",
		},
		{
			name:     "reject filter with even test",
			template: "{{ numbers | reject('even') | join(',') }}",
			context:  map[string]any{"numbers": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,3,5",
		},
		{
			name:     "select filter with string test",
			template: "{{ items | select('string') | join(',') }}",
			context:  map[string]any{"items": []any{"hello", int64(42), "world", int64(99)}},
			expected: "hello,world",
		},
		{
			name:     "select filter with number test",
			template: "{{ items | select('number') | join(',') }}",
			context:  map[string]any{"items": []any{"hello", int64(42), "world", int64(99)}},
			expected: "42,99",
		},
		{
			name:     "selectattr filter with defined test",
			template: "{{ users | selectattr('age', 'defined') | length }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob"},
					map[string]any{"name": "Charlie", "age": int64(25)},
				},
			},
			expected: "2",
		},
		{
			name:     "selectattr filter with even test",
			template: "{% for user in users | selectattr('age', 'even') %}{{ user.name }} {% endfor %}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "selectattr filter without test",
			template: "{% for user in users | selectattr('active') %}{{ user.name }} {% endfor %}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "active": true},
					map[string]any{"name": "Bob", "active": false},
					map[string]any{"name": "Charlie", "active": true},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "rejectattr filter with undefined test",
			template: "{{ users | rejectattr('age', 'undefined') | length }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob"},
					map[string]any{"name": "Charlie", "age": int64(25)},
				},
			},
			expected: "2",
		},
		{
			name:     "rejectattr filter with odd test",
			template: "{% for user in users | rejectattr('age', 'odd') %}{{ user.name }} {% endfor %}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "rejectattr filter without test",
			template: "{% for user in users | rejectattr('active') %}{{ user.name }} {% endfor %}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "active": true},
					map[string]any{"name": "Bob", "active": false},
					map[string]any{"name": "Charlie"},
				},
			},
			expected: "Bob Charlie ",
		},
		{
			name:     "select filter with divisibleby test",
			template: "{{ numbers | select('divisibleby', 3) | join(',') }}",
			context:  map[string]any{"numbers": []any{int64(1), int64(3), int64(6), int64(9), int64(10)}},
			expected: "3,6,9",
		},
		{
			name:     "map filter with attribute",
			template: "{{ users | map('attribute', 'name') | join(', ') }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice, Bob, Charlie",
		},
		{
			name:     "map filter with attribute and default",
			template: "{{ users | map('attribute', 'email', 'default', 'N/A') | join(', ') }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "email": "alice@example.com"},
					map[string]any{"name": "Bob"},
					map[string]any{"name": "Charlie", "email": "charlie@example.com"},
				},
			},
			expected: "alice@example.com, N/A, charlie@example.com",
		},
		{
			name:     "map filter with filter name",
			template: "{{ names | map('upper') | join(', ') }}",
			context:  map[string]any{"names": []any{"alice", "bob", "charlie"}},
			expected: "ALICE, BOB, CHARLIE",
		},
		{
			name:     "map filter with filter and args",
			template: "{{ numbers | map('abs') | join(',') }}",
			context:  map[string]any{"numbers": []any{int64(-5), int64(3), int64(-2), int64(7)}},
			expected: "5,3,2,7",
		},
		{
			name:     "map filter chained with other filters",
			template: "{{ users | map('attribute', 'age') | select('even') | join(',') }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "30,26",
		},
		{
			name:     "map filter with wordcount",
			template: "{{ phrases | map('wordcount') | join(',') }}",
			context:  map[string]any{"phrases": []any{"hello world", "one two three"}},
			expected: "2,3",
		},
		{
			name:     "map filter with center",
			template: "{{ words | map('center', 5) | join('|') }}",
			context:  map[string]any{"words": []any{"a", "bb"}},
			expected: "  a  | bb  ",
		},
		{
			name:     "format filter",
			template: "{{ '%s, %s!' | format('Hello', 'World') }}",
			context:  map[string]any{},
			expected: "Hello, World!",
		},
		{
			name:     "format filter with numbers",
			template: "{{ 'Number: %d, Float: %.2f' | format(42, 3.14159) }}",
			context:  map[string]any{},
			expected: "Number: 42, Float: 3.14",
		},
		{
			name:     "center filter default width",
			template: "{{ 'test' | center | length }}",
			context:  map[string]any{},
			expected: "80",
		},
		{
			name:     "center filter with width",
			template: "{{ 'hi' | center(10) }}",
			context:  map[string]any{},
			expected: "    hi    ",
		},
		{
			name:     "center filter odd padding",
			template: "{{ 'odd' | center(10) }}",
			context:  map[string]any{},
			expected: "   odd    ",
		},
		{
			name:     "center filter already wide",
			template: "{{ 'verylongtext' | center(5) }}",
			context:  map[string]any{},
			expected: "verylongtext",
		},
		{
			name:     "indent filter default",
			template: "{{ text | indent }}",
			context:  map[string]any{"text": "Line1\nLine2\nLine3"},
			expected: "Line1\n    Line2\n    Line3",
		},
		{
			name:     "indent filter with width",
			template: "{{ text | indent(2) }}",
			context:  map[string]any{"text": "Line1\nLine2"},
			expected: "Line1\n  Line2",
		},
		{
			name:     "indent filter with first",
			template: "{{ text | indent(2, true) }}",
			context:  map[string]any{"text": "Line1\nLine2"},
			expected: "  Line1\n  Line2",
		},
		{
			name:     "indent filter with blank lines",
			template: "{{ text | indent(2, false, true) }}",
			context:  map[string]any{"text": "Line1\n\nLine3"},
			expected: "Line1\n  \n  Line3",
		},
		{
			name:     "wordcount filter",
			template: "{{ text | wordcount }}",
			context:  map[string]any{"text": "This is a test"},
			expected: "4",
		},
		{
			name:     "wordcount filter with multiple spaces",
			template: "{{ text | wordcount }}",
			context:  map[string]any{"text": "Hello    World   Test"},
			expected: "3",
		},
		{
			name:     "wordcount filter empty",
			template: "{{ text | wordcount }}",
			context:  map[string]any{"text": ""},
			expected: "0",
		},
		{
			name:     "striptags filter basic",
			template: "{{ text | striptags }}",
			context:  map[string]any{"text": "Hello <b>world</b>"},
			expected: "Hello world",
		},
		{
			name:     "striptags filter multiple tags",
			template: "{{ text | striptags }}",
			context:  map[string]any{"text": "<p>Hello <strong>bold</strong> and <em>italic</em></p>"},
			expected: "Hello bold and italic",
		},
		{
			name:     "striptags filter with whitespace",
			template: "{{ text | striptags }}",
			context:  map[string]any{"text": "Hello   <br>   world   <hr>   test"},
			expected: "Hello world test",
		},
		{
			name:     "striptags filter no tags",
			template: "{{ text | striptags }}",
			context:  map[string]any{"text": "Just plain text"},
			expected: "Just plain text",
		},
		{
			name:     "truncate filter default",
			template: "{{ text | truncate(9) }}",
			context:  map[string]any{"text": "foo bar baz qux"},
			expected: "foo...",
		},
		{
			name:     "truncate filter killwords",
			template: "{{ text | truncate(9, true) }}",
			context:  map[string]any{"text": "foo bar baz qux quux"},
			expected: "foo ba...",
		},
		{
			name:     "truncate filter custom end",
			template: "{{ text | truncate(10, false, '…') }}",
			context:  map[string]any{"text": "Hello world test"},
			expected: "Hello…",
		},
		{
			name:     "truncate filter within leeway",
			template: "{{ text | truncate(10, false, '...', 5) }}",
			context:  map[string]any{"text": "Hello world"},
			expected: "Hello world",
		},
		{
			name:     "truncate filter no truncation needed",
			template: "{{ text | truncate(20) }}",
			context:  map[string]any{"text": "Short"},
			expected: "Short",
		},
		{
			name:     "wordwrap filter default",
			template: "{{ text | wordwrap(10) }}",
			context:  map[string]any{"text": "Hello world this is a test"},
			expected: "Hello\nworld this\nis a test",
		},
		{
			name:     "wordwrap filter custom width",
			template: "{{ text | wordwrap(15) }}",
			context:  map[string]any{"text": "The quick brown fox jumps"},
			expected: "The quick brown\nfox jumps",
		},
		{
			name:     "wordwrap filter long word break",
			template: "{{ text | wordwrap(5, true) }}",
			context:  map[string]any{"text": "verylongword"},
			expected: "veryl\nongwo\nrd",
		},
		{
			name:     "wordwrap filter long word no break",
			template: "{{ text | wordwrap(5, false) }}",
			context:  map[string]any{"text": "short verylongword end"},
			expected: "short\nverylongword\nend",
		},
		{
			name:     "wordwrap filter custom wrapstring",
			template: "{{ text | wordwrap(10, true, '<br>') }}",
			context:  map[string]any{"text": "Hello world test"},
			expected: "Hello<br>world test",
		},
		{
			name:     "wordwrap filter preserve paragraphs",
			template: "{{ text | wordwrap(10) }}",
			context:  map[string]any{"text": "First para\n\nSecond para here"},
			expected: "First para\n\nSecond\npara here",
		},
		{
			name:     "sort filter basic",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]any{"items": []any{int64(3), int64(1), int64(2)}},
			expected: "1,2,3",
		},
		{
			name:     "sort filter strings",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]any{"items": []any{"banana", "apple", "cherry"}},
			expected: "apple,banana,cherry",
		},
		{
			name:     "sort filter reverse",
			template: "{{ items | sort(true) | join(',') }}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3)}},
			expected: "3,2,1",
		},
		{
			name:     "sort filter case insensitive",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]any{"items": []any{"Banana", "apple", "Cherry"}},
			expected: "apple,Banana,Cherry",
		},
		{
			name:     "sort filter case sensitive",
			template: "{{ items | sort(false, true) | join(',') }}",
			context:  map[string]any{"items": []any{"Banana", "apple", "Cherry"}},
			expected: "Banana,Cherry,apple",
		},
		{
			name:     "sort filter by attribute",
			template: "{% for user in users | sort(false, false, 'age') %}{{ user.name }} {% endfor %}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Bob Alice Charlie ",
		},
		{
			name:     "unique filter basic",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(2), int64(3), int64(1)}},
			expected: "1,2,3",
		},
		{
			name:     "unique filter strings",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]any{"items": []any{"apple", "banana", "apple", "cherry", "banana"}},
			expected: "apple,banana,cherry",
		},
		{
			name:     "unique filter case insensitive",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]any{"items": []any{"Apple", "apple", "APPLE"}},
			expected: "Apple",
		},
		{
			name:     "unique filter case sensitive",
			template: "{{ items | unique(true) | join(',') }}",
			context:  map[string]any{"items": []any{"Apple", "apple", "APPLE"}},
			expected: "Apple,apple,APPLE",
		},
		{
			name:     "slice filter basic",
			template: "{% for group in items | slice(3) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}},
			expected: "1,2 3,4 5,6 ",
		},
		{
			name:     "slice filter uneven",
			template: "{% for group in items | slice(3) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2 3,4 5 ",
		},
		{
			name:     "slice filter with fill",
			template: "{% for group in items | slice(3, 0) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2 3,4 5,0 ",
		},
		{
			name:     "batch filter basic",
			template: "{% for batch in items | batch(3) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}},
			expected: "1,2,3 4,5,6 ",
		},
		{
			name:     "batch filter incomplete",
			template: "{% for batch in items | batch(3) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2,3 4,5 ",
		},
		{
			name:     "batch filter with fill",
			template: "{% for batch in items | batch(3, 0) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2,3 4,5,0 ",
		},
		{
			name:     "sum filter basic",
			template: "{{ items | sum }}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "15",
		},
		{
			name:     "sum filter with start",
			template: "{{ items | sum(10) }}",
			context:  map[string]any{"items": []any{int64(1), int64(2), int64(3)}},
			expected: "16",
		},
		{
			name:     "sum filter with attribute",
			template: "{{ items | sum('price') }}",
			context: map[string]any{
				"items": []any{
					map[string]any{"name": "Apple", "price": int64(10)},
					map[string]any{"name": "Banana", "price": int64(5)},
					map[string]any{"name": "Cherry", "price": int64(15)},
				},
			},
			expected: "30",
		},
		{
			name:     "sum filter empty list",
			template: "{{ items | sum }}",
			context:  map[string]any{"items": []any{}},
			expected: "0",
		},
		{
			name:     "min filter basic",
			template: "{{ items | min }}",
			context:  map[string]any{"items": []any{int64(5), int64(2), int64(8), int64(1), int64(9)}},
			expected: "1",
		},
		{
			name:     "min filter strings",
			template: "{{ items | min }}",
			context:  map[string]any{"items": []any{"banana", "apple", "cherry"}},
			expected: "apple",
		},
		{
			name:     "min filter by attribute",
			template: "{{ (users | min(false, 'age')).name }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Bob",
		},
		{
			name:     "max filter basic",
			template: "{{ items | max }}",
			context:  map[string]any{"items": []any{int64(5), int64(2), int64(8), int64(1), int64(9)}},
			expected: "9",
		},
		{
			name:     "max filter strings",
			template: "{{ items | max }}",
			context:  map[string]any{"items": []any{"banana", "apple", "cherry"}},
			expected: "cherry",
		},
		{
			name:     "max filter by attribute",
			template: "{{ (users | max(false, 'age')).name }}",
			context: map[string]any{
				"users": []any{
					map[string]any{"name": "Alice", "age": int64(30)},
					map[string]any{"name": "Bob", "age": int64(25)},
					map[string]any{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Charlie",
		},
		{
			name:     "groupby filter basic",
			template: "{% for group in items | groupby('category') %}{{ group.grouper }}: {{ group.list | length }} {% endfor %}",
			context: map[string]any{
				"items": []any{
					map[string]any{"name": "Apple", "category": "fruit"},
					map[string]any{"name": "Banana", "category": "fruit"},
					map[string]any{"name": "Carrot", "category": "vegetable"},
					map[string]any{"name": "Cherry", "category": "fruit"},
				},
			},
			expected: "fruit: 3 vegetable: 1 ",
		},
		{
			name:     "groupby filter iteration",
			template: "{% for group in items | groupby('type') %}{{ group.grouper }}: {% for item in group.list %}{{ item.name }} {% endfor %}| {% endfor %}",
			context: map[string]any{
				"items": []any{
					map[string]any{"name": "A", "type": "1"},
					map[string]any{"name": "B", "type": "2"},
					map[string]any{"name": "C", "type": "1"},
				},
			},
			expected: "1: A C | 2: B | ",
		},
		{
			name:     "dictsort filter basic",
			template: "{% for pair in dict | dictsort %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]any{
				"dict": map[string]any{"z": "last", "a": "first", "m": "middle"},
			},
			expected: "a:first m:middle z:last ",
		},
		{
			name:     "dictsort filter reverse",
			template: "{% for pair in dict | dictsort(false, 'key', true) %}{{ pair[0] }} {% endfor %}",
			context: map[string]any{
				"dict": map[string]any{"a": 1, "b": 2, "c": 3},
			},
			expected: "c b a ",
		},
		{
			name:     "dictsort filter by value",
			template: "{% for pair in dict | dictsort(false, 'value') %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]any{
				"dict": map[string]any{"a": int64(3), "b": int64(1), "c": int64(2)},
			},
			expected: "b:1 c:2 a:3 ",
		},
		{
			name:     "dictsort filter case sensitive",
			template: "{% for pair in dict | dictsort(true) %}{{ pair[0] }} {% endfor %}",
			context: map[string]any{
				"dict": map[string]any{"Apple": 1, "banana": 2, "Cherry": 3},
			},
			expected: "Apple Cherry banana ",
		},
		{
			name:     "items filter basic",
			template: "{% for pair in dict | items %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]any{
				"dict": map[string]any{"name": "Alice", "age": int64(30)},
			},
			expected: "", // Map iteration order is not guaranteed
		},
		{
			name:     "items filter with undefined",
			template: "{% for pair in missing | items %}{{ pair[0] }} {% endfor %}",
			context:  map[string]any{},
			expected: "",
		},
		{
			name:     "attr filter basic",
			template: "{{ user | attr('name') }}",
			context: map[string]any{
				"user": map[string]any{"name": "Bob", "age": int64(25)},
			},
			expected: "Bob",
		},
		{
			name:     "attr filter missing attribute",
			template: "{{ user | attr('missing') }}",
			context: map[string]any{
				"user": map[string]any{"name": "Bob"},
			},
			expected: "",
		},
		{
			name:     "attr filter nested",
			template: "{{ data | attr('user') | attr('name') }}",
			context: map[string]any{
				"data": map[string]any{
					"user": map[string]any{"name": "Charlie"},
				},
			},
			expected: "Charlie",
		},
		{
			name:     "tojson filter basic",
			template: "{{ data | tojson }}",
			context: map[string]any{
				"data": map[string]any{"name": "Alice", "age": int64(30)},
			},
			expected: "{\"age\":30,\"name\":\"Alice\"}",
		},
		{
			name:     "tojson filter array",
			template: "{{ items | tojson }}",
			context: map[string]any{
				"items": []any{int64(1), int64(2), int64(3)},
			},
			expected: "[1,2,3]",
		},
		{
			name:     "tojson filter string",
			template: "{{ text | tojson }}",
			context: map[string]any{
				"text": "hello world",
			},
			expected: "\"hello world\"",
		},
		{
			name:     "tojson filter with indent",
			template: "{{ data | tojson(2) }}",
			context: map[string]any{
				"data": map[string]any{"a": int64(1), "b": int64(2)},
			},
			expected: "{\n  \"a\": 1,\n  \"b\": 2\n}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := RenderString(tt.template, tt.context)
			require.NoError(t, err)
			switch tt.name {
			case "items filter basic":
				// Map iteration - just verify it contains both key-value pairs
				assert.Contains(t, result, "name:Alice")
				assert.Contains(t, result, "age:30")
			default:
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

func TestFilterHelpers(t *testing.T) {
	t.Run("toString", func(t *testing.T) {
		cases := []struct {
			name string
			in   any
			want string
		}{
			{"nil", nil, ""},
			{"string", "abc", "abc"},
			{"int64", int64(7), "7"},
			{"float64", 3.5, "3.5"},
			{"bool true", true, "True"},
			{"bool false", false, "False"},
			{"int", 42, "42"},
			{"fallback", []any{int64(1), int64(2)}, "[1 2]"},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, c.want, toString(c.in))
			})
		}
	})

	t.Run("toFloat64", func(t *testing.T) {
		cases := []struct {
			name string
			in   any
			ok   bool
			want float64
		}{
			{"int", 5, true, 5},
			{"int64", int64(6), true, 6},
			{"float64", 7.5, true, 7.5},
			{"float32", float32(8.25), true, 8.25},
			{"string", "x", false, 0},
			{"nil", nil, false, 0},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				got := toFloat64(c.in)
				if !c.ok {
					assert.Nil(t, got)
					return
				}
				require.NotNil(t, got)
				assert.Equal(t, c.want, *got)
			})
		}
	})

	t.Run("isEmpty", func(t *testing.T) {
		cases := []struct {
			name string
			in   any
			want bool
		}{
			{"nil", nil, true},
			{"empty string", "", true},
			{"non-empty string", "x", false},
			{"empty slice", []any{}, true},
			{"non-empty slice", []any{1}, false},
			{"empty map", map[string]any{}, true},
			{"non-empty map", map[string]any{"a": 1}, false},
			{"bool false", false, true},
			{"bool true", true, false},
			{"int zero", 0, true},
			{"int non-zero", 1, false},
			{"uint zero", uint(0), true},
			{"uint non-zero", uint(2), false},
			{"float zero", 0.0, true},
			{"float non-zero", 1.5, false},
			{"struct fallthrough", struct{ X int }{X: 1}, false},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, c.want, isEmpty(c.in))
			})
		}
	})

	t.Run("isNil", func(t *testing.T) {
		var nilMap map[string]any
		var nilSlice []any
		assert.True(t, isNil(nil))
		assert.True(t, isNil(nilMap))
		assert.True(t, isNil(nilSlice))
		assert.False(t, isNil(0))
		assert.False(t, isNil("x"))
	})

	t.Run("getAttr", func(t *testing.T) {
		type sample struct {
			Name string
			Age  int
		}
		cases := []struct {
			name string
			item any
			attr string
			want any
		}{
			{"map present", map[string]any{"k": "v"}, "k", "v"},
			{"map absent", map[string]any{"k": "v"}, "missing", nil},
			{"struct present", sample{Name: "Bob", Age: 5}, "Name", "Bob"},
			{"struct absent", sample{Name: "Bob"}, "Missing", nil},
			{"non-container", 42, "x", nil},
			{"nil item", nil, "x", nil},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, c.want, getAttr(c.item, c.attr))
			})
		}
	})

	t.Run("compareValues", func(t *testing.T) {
		cases := []struct {
			name          string
			a, b          any
			caseSensitive bool
			want          bool
		}{
			{"nil a", nil, 1, false, true},
			{"nil b", 1, nil, false, false},
			{"string lt insensitive", "Apple", "banana", false, true},
			{"string case sensitive", "banana", "Apple", true, false},
			{"int lt", 1, 2, false, true},
			{"float lt", 1.5, 2.5, false, true},
			{"string vs number fallback", "10", int64(2), false, true},
			{"mixed fallback", true, false, false, false},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				assert.Equal(t, c.want, compareValues(c.a, c.b, c.caseSensitive))
			})
		}
	})
}

func TestFilterNumericEdges(t *testing.T) {
	t.Run("abs", func(t *testing.T) {
		cases := []struct {
			name    string
			in      any
			want    any
			wantErr bool
		}{
			{"int64 negative", int64(-5), int64(5), false},
			{"int64 positive", int64(5), int64(5), false},
			{"float negative", -3.5, 3.5, false},
			{"float positive", 3.5, 3.5, false},
			{"int negative", -7, 7, false},
			{"int positive", 7, 7, false},
			{"unsupported", "x", nil, true},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				got, err := filterAbs(c.in, nil)
				if c.wantErr {
					require.Error(t, err)
					return
				}
				require.NoError(t, err)
				assert.Equal(t, c.want, got)
			})
		}
	})

	t.Run("int", func(t *testing.T) {
		got, err := filterInt(int64(3), nil)
		require.NoError(t, err)
		assert.Equal(t, int64(3), got)

		got, err = filterInt(3.9, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(3), got)

		got, err = filterInt(5, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(5), got)

		got, err = filterInt("42", nil)
		require.NoError(t, err)
		assert.Equal(t, int64(42), got)

		_, err = filterInt("not-a-number", nil)
		require.Error(t, err)

		_, err = filterInt(true, nil)
		require.Error(t, err)
	})

	t.Run("float", func(t *testing.T) {
		got, err := filterFloat(3.5, nil)
		require.NoError(t, err)
		assert.Equal(t, 3.5, got)

		got, err = filterFloat(int64(4), nil)
		require.NoError(t, err)
		assert.Equal(t, 4.0, got)

		got, err = filterFloat(5, nil)
		require.NoError(t, err)
		assert.Equal(t, 5.0, got)

		got, err = filterFloat("2.5", nil)
		require.NoError(t, err)
		assert.Equal(t, 2.5, got)

		_, err = filterFloat("nope", nil)
		require.Error(t, err)

		_, err = filterFloat(true, nil)
		require.Error(t, err)
	})

	t.Run("sum", func(t *testing.T) {
		_, err := filterSum("not-slice", nil)
		require.Error(t, err)

		got, err := filterSum([]any{1, int64(2), 3.0, float32(4)}, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(10), got)

		got, err = filterSum([]any{1.5, 2.0}, nil)
		require.NoError(t, err)
		assert.Equal(t, 3.5, got)

		got, err = filterSum([]any{int64(1), "skip", int64(2)}, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(3), got)

		got, err = filterSum([]any{int64(1)}, []any{int64(10)})
		require.NoError(t, err)
		assert.Equal(t, int64(11), got)

		got, err = filterSum([]any{int64(1)}, []any{5})
		require.NoError(t, err)
		assert.Equal(t, int64(6), got)

		got, err = filterSum(
			[]any{
				map[string]any{"p": int64(2)},
				map[string]any{"p": int64(3)},
			},
			[]any{"p"},
		)
		require.NoError(t, err)
		assert.Equal(t, int64(5), got)
	})

	t.Run("min/max errors and empty", func(t *testing.T) {
		_, err := filterMin(42, nil)
		require.Error(t, err)
		_, err = filterMax(42, nil)
		require.Error(t, err)

		got, err := filterMin([]any{}, nil)
		require.NoError(t, err)
		assert.Nil(t, got)

		got, err = filterMax([]any{}, nil)
		require.NoError(t, err)
		assert.Nil(t, got)

		got, err = filterMin([]any{"B", "a", "C"}, []any{true})
		require.NoError(t, err)
		assert.Equal(t, "B", got)

		got, err = filterMax([]any{int64(1), int64(9), int64(3)}, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(9), got)
	})
}

func TestFilterSequenceEdges(t *testing.T) {
	notSlice := 42

	t.Run("non-slice errors", func(t *testing.T) {
		fns := map[string]FilterFunc{
			"join":    filterJoin,
			"reverse": filterReverse,
			"first":   filterFirst,
			"last":    filterLast,
			"sort":    filterSort,
			"unique":  filterUnique,
			"slice":   filterSlice,
			"batch":   filterBatch,
			"groupby": filterGroupby,
			"select":  builtinFilters["select"],
			"reject":  builtinFilters["reject"],
			"map":     builtinFilters["map"],
			"selattr": builtinFilters["selectattr"],
			"rejattr": builtinFilters["rejectattr"],
			"min":     filterMin,
			"max":     filterMax,
			"sum":     filterSum,
		}
		for name, fn := range fns {
			t.Run(name, func(t *testing.T) {
				_, err := fn(notSlice, []any{"x"})
				require.Error(t, err)
			})
		}
	})

	t.Run("join", func(t *testing.T) {
		_, err := filterJoin([]any{"a"}, nil)
		require.Error(t, err)
		got, err := filterJoin([]any{"a", int64(2), true}, []any{"-"})
		require.NoError(t, err)
		assert.Equal(t, "a-2-True", got)
	})

	t.Run("reverse/first/last", func(t *testing.T) {
		got, err := filterReverse([]any{1, 2, 3}, nil)
		require.NoError(t, err)
		assert.Equal(t, []any{3, 2, 1}, got)

		got, err = filterFirst([]any{}, nil)
		require.NoError(t, err)
		assert.Nil(t, got)

		got, err = filterLast([]any{}, nil)
		require.NoError(t, err)
		assert.Nil(t, got)

		got, err = filterFirst([]any{"a", "b"}, nil)
		require.NoError(t, err)
		assert.Equal(t, "a", got)

		got, err = filterLast([]any{"a", "b"}, nil)
		require.NoError(t, err)
		assert.Equal(t, "b", got)
	})

	t.Run("list", func(t *testing.T) {
		got, err := filterList([]any{1, 2}, nil)
		require.NoError(t, err)
		assert.Equal(t, []any{1, 2}, got)

		got, err = filterList("ab", nil)
		require.NoError(t, err)
		assert.Equal(t, []any{"a", "b"}, got)

		got, err = filterList(int64(5), nil)
		require.NoError(t, err)
		assert.Equal(t, []any{int64(5)}, got)
	})

	t.Run("length", func(t *testing.T) {
		got, err := filterLength("hello", nil)
		require.NoError(t, err)
		assert.Equal(t, int64(5), got)

		got, err = filterLength([]any{1, 2}, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(2), got)

		got, err = filterLength(map[string]any{"a": 1}, nil)
		require.NoError(t, err)
		assert.Equal(t, int64(1), got)

		_, err = filterLength(int64(5), nil)
		require.Error(t, err)
	})

	t.Run("slice", func(t *testing.T) {
		_, err := filterSlice([]any{1, 2}, nil)
		require.Error(t, err)
		_, err = filterSlice([]any{1, 2}, []any{"x"})
		require.Error(t, err)
		_, err = filterSlice([]any{1, 2}, []any{0})
		require.Error(t, err)

		got, err := filterSlice([]any{1, 2, 3, 4, 5}, []any{2})
		require.NoError(t, err)
		assert.Len(t, got, 2)

		got, err = filterSlice([]any{1, 2, 3}, []any{int64(2), "fill"})
		require.NoError(t, err)
		groups := got.([]any)
		assert.Len(t, groups, 2)
		assert.Equal(t, []any{1, 2}, groups[0])
		assert.Equal(t, []any{3, "fill"}, groups[1])
	})

	t.Run("batch", func(t *testing.T) {
		_, err := filterBatch([]any{1}, nil)
		require.Error(t, err)
		_, err = filterBatch([]any{1}, []any{"x"})
		require.Error(t, err)
		_, err = filterBatch([]any{1}, []any{0})
		require.Error(t, err)

		got, err := filterBatch([]any{1, 2, 3, 4, 5}, []any{int64(2)})
		require.NoError(t, err)
		assert.Len(t, got, 3)

		got, err = filterBatch([]any{1, 2, 3}, []any{2, "fill"})
		require.NoError(t, err)
		batches := got.([]any)
		assert.Equal(t, []any{3, "fill"}, batches[1])
	})

	t.Run("groupby", func(t *testing.T) {
		_, err := filterGroupby([]any{1}, nil)
		require.Error(t, err)
		_, err = filterGroupby([]any{1}, []any{42})
		require.Error(t, err)

		got, err := filterGroupby(
			[]any{
				map[string]any{"c": "x", "n": "1"},
				map[string]any{"c": "y", "n": "2"},
				map[string]any{"c": "x", "n": "3"},
			},
			[]any{"c"},
		)
		require.NoError(t, err)
		assert.Len(t, got, 2)
	})

	t.Run("dictsort", func(t *testing.T) {
		_, err := filterDictsort("not-map", nil)
		require.Error(t, err)

		got, err := filterDictsort(
			map[string]any{"b": 2, "a": 1},
			[]any{true, "key", false},
		)
		require.NoError(t, err)
		pairs := got.([]any)
		assert.Equal(t, []any{"a", 1}, pairs[0])
	})

	t.Run("items", func(t *testing.T) {
		got, err := filterItems(nil, nil)
		require.NoError(t, err)
		assert.Equal(t, []any{}, got)

		_, err = filterItems("not-map", nil)
		require.Error(t, err)

		got, err = filterItems(map[string]any{"a": 1}, nil)
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})

	t.Run("attr", func(t *testing.T) {
		_, err := filterAttr(map[string]any{"a": 1}, nil)
		require.Error(t, err)
		_, err = filterAttr(map[string]any{"a": 1}, []any{42})
		require.Error(t, err)

		got, err := filterAttr(map[string]any{"a": "v"}, []any{"a"})
		require.NoError(t, err)
		assert.Equal(t, "v", got)
	})

	t.Run("tojson", func(t *testing.T) {
		got, err := filterToJSON(map[string]any{"a": 1}, nil)
		require.NoError(t, err)
		assert.Equal(t, "{\"a\":1}", got)

		got, err = filterToJSON(map[string]any{"a": 1}, []any{2})
		require.NoError(t, err)
		assert.Contains(t, got, "\n")

		got, err = filterToJSON([]any{1, 2}, []any{int64(0)})
		require.NoError(t, err)
		assert.Equal(t, "[1,2]", got)

		_, err = filterToJSON(make(chan int), nil)
		require.Error(t, err)
	})

	t.Run("unique", func(t *testing.T) {
		got, err := filterUnique([]any{int64(1), int64(1), int64(2)}, nil)
		require.NoError(t, err)
		assert.Equal(t, []any{int64(1), int64(2)}, got)

		got, err = filterUnique([]any{"A", "a"}, []any{true})
		require.NoError(t, err)
		assert.Equal(t, []any{"A", "a"}, got)
	})

	t.Run("sort with attribute", func(t *testing.T) {
		got, err := filterSort(
			[]any{
				map[string]any{"n": int64(2)},
				map[string]any{"n": int64(1)},
			},
			[]any{false, false, "n"},
		)
		require.NoError(t, err)
		first := got.([]any)[0].(map[string]any)
		assert.Equal(t, int64(1), first["n"])

		got, err = filterSort([]any{int64(2), int64(1)}, []any{true})
		require.NoError(t, err)
		assert.Equal(t, []any{int64(2), int64(1)}, got)
	})
}

func TestFilterPredicateEdges(t *testing.T) {
	items := []any{int64(1), int64(2), int64(3)}
	users := []any{
		map[string]any{"name": "Alice", "age": int64(30)},
		map[string]any{"name": "Bob"},
	}

	t.Run("select/reject arg validation", func(t *testing.T) {
		_, err := builtinFilters["select"](items, nil)
		require.Error(t, err)
		_, err = builtinFilters["select"](items, []any{42})
		require.Error(t, err)
		_, err = builtinFilters["select"](items, []any{"nope"})
		require.Error(t, err)

		_, err = builtinFilters["reject"](items, nil)
		require.Error(t, err)
		_, err = builtinFilters["reject"](items, []any{42})
		require.Error(t, err)
		_, err = builtinFilters["reject"](items, []any{"nope"})
		require.Error(t, err)
	})

	t.Run("select/reject success", func(t *testing.T) {
		got, err := builtinFilters["select"](items, []any{"odd"})
		require.NoError(t, err)
		assert.Equal(t, []any{int64(1), int64(3)}, got)

		got, err = builtinFilters["reject"](items, []any{"odd"})
		require.NoError(t, err)
		assert.Equal(t, []any{int64(2)}, got)
	})

	t.Run("selectattr/rejectattr arg validation", func(t *testing.T) {
		_, err := builtinFilters["selectattr"](users, nil)
		require.Error(t, err)
		_, err = builtinFilters["selectattr"](users, []any{42})
		require.Error(t, err)
		_, err = builtinFilters["selectattr"](users, []any{"age", 42})
		require.Error(t, err)
		_, err = builtinFilters["selectattr"](users, []any{"age", "nope"})
		require.Error(t, err)

		_, err = builtinFilters["rejectattr"](users, nil)
		require.Error(t, err)
		_, err = builtinFilters["rejectattr"](users, []any{42})
		require.Error(t, err)
		_, err = builtinFilters["rejectattr"](users, []any{"age", 42})
		require.Error(t, err)
		_, err = builtinFilters["rejectattr"](users, []any{"age", "nope"})
		require.Error(t, err)
	})

	t.Run("selectattr/rejectattr success", func(t *testing.T) {
		got, err := builtinFilters["selectattr"](users, []any{"age"})
		require.NoError(t, err)
		assert.Len(t, got, 1)

		got, err = builtinFilters["rejectattr"](users, []any{"age"})
		require.NoError(t, err)
		assert.Len(t, got, 1)

		got, err = builtinFilters["selectattr"](users, []any{"age", "defined"})
		require.NoError(t, err)
		assert.Len(t, got, 1)

		got, err = builtinFilters["rejectattr"](users, []any{"age", "defined"})
		require.NoError(t, err)
		assert.Len(t, got, 1)
	})

	t.Run("map arg validation", func(t *testing.T) {
		_, err := builtinFilters["map"](items, nil)
		require.Error(t, err)
		_, err = builtinFilters["map"](items, []any{42})
		require.Error(t, err)
		_, err = builtinFilters["map"](items, []any{"unknownfilter"})
		require.Error(t, err)
		_, err = builtinFilters["map"](items, []any{"attribute", 42})
		require.Error(t, err)
	})

	t.Run("map success", func(t *testing.T) {
		got, err := builtinFilters["map"]([]any{"a", "b"}, []any{"upper"})
		require.NoError(t, err)
		assert.Equal(t, []any{"A", "B"}, got)

		got, err = builtinFilters["map"](users, []any{"attribute", "name"})
		require.NoError(t, err)
		assert.Equal(t, []any{"Alice", "Bob"}, got)

		got, err = builtinFilters["map"](users, []any{"attribute", "email", "default", "N/A"})
		require.NoError(t, err)
		assert.Equal(t, []any{"N/A", "N/A"}, got)
	})

	t.Run("map filter error propagation", func(t *testing.T) {
		_, err := builtinFilters["map"]([]any{"x"}, []any{"abs"})
		require.Error(t, err)
	})
}

func TestFilterStringEdges(t *testing.T) {
	t.Run("default arg required", func(t *testing.T) {
		_, err := filterDefault("x", nil)
		require.Error(t, err)
		got, err := filterDefault("", []any{"fallback"})
		require.NoError(t, err)
		assert.Equal(t, "fallback", got)
		got, err = filterDefault("value", []any{"fallback"})
		require.NoError(t, err)
		assert.Equal(t, "value", got)
	})

	t.Run("replace requires args", func(t *testing.T) {
		_, err := filterReplace("x", []any{"only-one"})
		require.Error(t, err)
		got, err := filterReplace("a-a", []any{"a", "b"})
		require.NoError(t, err)
		assert.Equal(t, "b-b", got)
	})

	t.Run("string transforms", func(t *testing.T) {
		got, err := filterUpper("abc", nil)
		require.NoError(t, err)
		assert.Equal(t, "ABC", got)

		got, err = filterLower("ABC", nil)
		require.NoError(t, err)
		assert.Equal(t, "abc", got)

		got, err = filterTrim("  x  ", nil)
		require.NoError(t, err)
		assert.Equal(t, "x", got)

		got, err = filterCapitalize("", nil)
		require.NoError(t, err)
		assert.Equal(t, "", got)

		got, err = filterTitle("ab12 cd", nil)
		require.NoError(t, err)
		assert.Equal(t, "Ab12 Cd", got)

		got, err = filterEscape("<a>", nil)
		require.NoError(t, err)
		assert.Equal(t, "&lt;a&gt;", got)

		got, err = filterForceEscape("<a>", nil)
		require.NoError(t, err)
		assert.Equal(t, "&lt;a&gt;", got)

		got, err = filterString(int64(7), nil)
		require.NoError(t, err)
		assert.Equal(t, "7", got)

		got, err = filterSafe("<b>", nil)
		require.NoError(t, err)
		assert.Equal(t, "<b>", got)
	})

	t.Run("format", func(t *testing.T) {
		got, err := filterFormat("%s-%d", []any{"a", 1})
		require.NoError(t, err)
		assert.Equal(t, "a-1", got)
	})

	t.Run("center", func(t *testing.T) {
		got, err := filterCenter("hi", []any{int64(6)})
		require.NoError(t, err)
		assert.Equal(t, "  hi  ", got)

		got, err = filterCenter("hi", []any{6})
		require.NoError(t, err)
		assert.Equal(t, "  hi  ", got)

		got, err = filterCenter("toolong", []any{int64(3)})
		require.NoError(t, err)
		assert.Equal(t, "toolong", got)

		got, err = filterCenter("x", nil)
		require.NoError(t, err)
		assert.Len(t, got, 80)
	})

	t.Run("indent", func(t *testing.T) {
		got, err := filterIndent("a\nb", []any{int64(2)})
		require.NoError(t, err)
		assert.Equal(t, "a\n  b", got)

		got, err = filterIndent("a\nb", []any{2, true})
		require.NoError(t, err)
		assert.Equal(t, "  a\n  b", got)

		got, err = filterIndent("a\n\nb", []any{int64(2), false, true})
		require.NoError(t, err)
		assert.Equal(t, "a\n  \n  b", got)

		got, err = filterIndent("a\n\nb", []any{int64(2), false, false})
		require.NoError(t, err)
		assert.Equal(t, "a\n\n  b", got)
	})

	t.Run("negative width does not panic", func(t *testing.T) {
		// Regression: negative widths previously panicked (strings.Repeat /
		// negative slice). They must clamp and return a valid string instead.
		neg := []any{int64(-5)}

		got, err := filterIndent("a\nb", neg)
		require.NoError(t, err)
		assert.Equal(t, "a\nb", got)

		got, err = filterWordwrap("the quick brown fox", neg)
		require.NoError(t, err)
		assert.NotNil(t, got)

		got, err = filterTruncate("hello world example", []any{int64(1000), false, "...", int64(-2000)})
		require.NoError(t, err)
		assert.NotNil(t, got)

		got, err = filterCenter("hi", neg)
		require.NoError(t, err)
		assert.Equal(t, "hi", got)
	})

	t.Run("wordcount/striptags", func(t *testing.T) {
		got, err := filterWordcount("one two three", nil)
		require.NoError(t, err)
		assert.Equal(t, int64(3), got)

		got, err = filterStriptags("<p>hi <b>there</b></p>", nil)
		require.NoError(t, err)
		assert.Equal(t, "hi there", got)
	})

	t.Run("truncate", func(t *testing.T) {
		got, err := filterTruncate("short", []any{int64(20)})
		require.NoError(t, err)
		assert.Equal(t, "short", got)

		got, err = filterTruncate("foo bar baz qux", []any{9})
		require.NoError(t, err)
		assert.Equal(t, "foo...", got)

		got, err = filterTruncate("foo bar baz qux quux", []any{int64(9), true})
		require.NoError(t, err)
		assert.Equal(t, "foo ba...", got)

		got, err = filterTruncate("abcdefghij", []any{int64(8), true, "..", int64(0)})
		require.NoError(t, err)
		assert.Equal(t, "abcdef..", got)

		got, err = filterTruncate("aaaaaaaaaa", []any{int64(2), true, "...", int64(0)})
		require.NoError(t, err)
		assert.Equal(t, "...", got)

		got, err = filterTruncate("aaaaaaaaaa", []any{int64(2), false, "...", int64(0)})
		require.NoError(t, err)
		assert.Equal(t, "...", got)

		got, err = filterTruncate("xxxxxxxxxx", []any{int64(6), false, "...", int64(0)})
		require.NoError(t, err)
		assert.Equal(t, "xxx...", got)

		// leeway provided as int (not int64) and a space exists before truncateAt
		got, err = filterTruncate("foo bar baz qux", []any{12, false, "...", 0})
		require.NoError(t, err)
		assert.Equal(t, "foo bar...", got)
	})

	t.Run("wordwrap", func(t *testing.T) {
		got, err := filterWordwrap("hello world test", []any{int64(10)})
		require.NoError(t, err)
		assert.Equal(t, "hello\nworld test", got)

		got, err = filterWordwrap("verylongword", []any{int64(5), true})
		require.NoError(t, err)
		assert.Equal(t, "veryl\nongwo\nrd", got)

		got, err = filterWordwrap("short verylongword end", []any{int64(5), false})
		require.NoError(t, err)
		assert.Equal(t, "short\nverylongword\nend", got)

		got, err = filterWordwrap("a b c", []any{10, true, "|"})
		require.NoError(t, err)
		assert.Equal(t, "a b c", got)

		got, err = filterWordwrap("para1\n\npara2 words here", []any{int64(8)})
		require.NoError(t, err)
		assert.Contains(t, got, "\n\n")

		got, err = filterWordwrap("", []any{int64(5)})
		require.NoError(t, err)
		assert.Equal(t, "", got)

		got, err = filterWordwrap("   ", []any{int64(5)})
		require.NoError(t, err)
		assert.Equal(t, "", got)

		got, err = filterWordwrap("aaaaaa", []any{int64(3), true})
		require.NoError(t, err)
		assert.Equal(t, "aaa\naaa", got)

		// normal word then a long word that must be broken (flushes current line)
		got, err = filterWordwrap("hi verylongword", []any{int64(5), true})
		require.NoError(t, err)
		assert.Equal(t, "hi\nveryl\nongwo\nrd", got)
	})
}

func BenchmarkFilterChain(b *testing.B) {
	source := `{{ words | sort | unique | join(', ') | upper }}`
	ctx := map[string]any{
		"words": []any{"banana", "apple", "cherry", "apple", "banana", "date"},
	}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := RenderString(source, ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFilterMap(b *testing.B) {
	value := []any{"alpha", "beta", "gamma", "delta", "epsilon"}
	args := []any{"upper"}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := builtinFilters["map"](value, args); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzFilters(f *testing.F) {
	seeds := []struct {
		s string
		n int
	}{
		{"", 0},
		{"hello world", 5},
		{"a", 1},
		{"the quick brown fox", 10},
		{"multi\nline\ntext", 4},
		{"<b>tag</b> & 'quote'", 8},
		{"word", -1},
		{"verylongsingleword", 3},
	}
	for _, s := range seeds {
		f.Add(s.s, s.n)
	}

	f.Fuzz(func(_ *testing.T, s string, n int) {
		// String filters that perform index/width arithmetic must never panic
		// on arbitrary input or widths (including negative and oversized).
		width := []any{int64(n)}
		_, _ = filterTruncate(s, width)
		_, _ = filterCenter(s, width)
		_, _ = filterIndent(s, width)
		_, _ = filterWordwrap(s, width)
		_, _ = filterUpper(s, nil)
		_, _ = filterLower(s, nil)
		_, _ = filterTitle(s, nil)
		_, _ = filterTrim(s, nil)
		_, _ = filterStriptags(s, nil)
		_, _ = filterWordcount(s, nil)
	})
}

func TestFilterNumericBoundaries(t *testing.T) {
	ctx := map[string]any{
		"n":    float32(-2.5),
		"nan":  math.NaN(),
		"dict": map[string]any{"a": 1, "b": 1},
	}
	for source, want := range map[string]string{
		"{{ n|abs }} {{ (-n)|abs }} {{ n|int }} {{ n|float }}": "2.5 2.5 -2 -2.5",
		"{{ [true, 2, nan, 's']|sort|join(',') }}":             "s,NaN,2,True",
		"{{ [1.0,1,2.5,2.5,[1],[1]]|unique|tojson }}":          "[1,2.5,[1]]",
		"{{ dict|dictsort(false,'value')|tojson }}":            `[["a",1],["b",1]]`,
	} {
		t.Run(source, func(t *testing.T) {
			got, err := RenderString(source, ctx)
			require.NoError(t, err)
			require.Equal(t, want, got)
		})
	}
	_, err := RenderString("{{ nan|int }}", ctx)
	require.ErrorContains(t, err, "outside the integer range")
	_, err = RenderString("{{ dict|dictsort(false,'unknown') }}", ctx)
	require.ErrorContains(t, err, "expected 'key' or 'value'")
}

func TestSelectPropagatesCustomTestFailure(t *testing.T) {
	failure := errors.New("invalid value")
	env := NewEnvironment(nil)
	env.AddTest("check", func(any, []any) (bool, error) { return false, failure })
	tmpl, err := env.FromString("{{ [1]|select('check') }}")
	require.NoError(t, err)
	_, err = tmpl.Render(nil)
	require.ErrorIs(t, err, failure)
}
