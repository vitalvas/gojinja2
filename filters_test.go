package jinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFilters(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "upper filter",
			template: "{{ name | upper }}",
			context:  map[string]interface{}{"name": "alice"},
			expected: "ALICE",
		},
		{
			name:     "lower filter",
			template: "{{ name | lower }}",
			context:  map[string]interface{}{"name": "ALICE"},
			expected: "alice",
		},
		{
			name:     "capitalize filter",
			template: "{{ name | capitalize }}",
			context:  map[string]interface{}{"name": "alice"},
			expected: "Alice",
		},
		{
			name:     "length filter",
			template: "{{ items | length }}",
			context:  map[string]interface{}{"items": []interface{}{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "default filter with value",
			template: "{{ name | default('guest') }}",
			context:  map[string]interface{}{"name": "alice"},
			expected: "alice",
		},
		{
			name:     "default filter without value",
			template: "{{ name | default('guest') }}",
			context:  map[string]interface{}{},
			expected: "guest",
		},
		{
			name:     "join filter",
			template: "{{ items | join(', ') }}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			expected: "a, b, c",
		},
		{
			name:     "first filter",
			template: "{{ items | first }}",
			context:  map[string]interface{}{"items": []interface{}{1, 2, 3}},
			expected: "1",
		},
		{
			name:     "last filter",
			template: "{{ items | last }}",
			context:  map[string]interface{}{"items": []interface{}{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "replace filter",
			template: "{{ text | replace('foo', 'bar') }}",
			context:  map[string]interface{}{"text": "foo is foo"},
			expected: "bar is bar",
		},
		{
			name:     "title filter",
			template: "{{ text | title }}",
			context:  map[string]interface{}{"text": "hello world"},
			expected: "Hello World",
		},
		{
			name:     "trim filter",
			template: "{{ text | trim }}",
			context:  map[string]interface{}{"text": "  hello  "},
			expected: "hello",
		},
		{
			name:     "reverse filter",
			template: "{{ items | reverse | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"a", "b", "c"}},
			expected: "c,b,a",
		},
		{
			name:     "abs filter",
			template: "{{ num | abs }}",
			context:  map[string]interface{}{"num": int64(-5)},
			expected: "5",
		},
		{
			name:     "escape filter",
			template: "{{ text | escape }}",
			context:  map[string]interface{}{"text": "<script>alert('xss')</script>"},
			expected: "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;",
		},
		{
			name:     "forceescape filter",
			template: "{{ text | forceescape }}",
			context:  map[string]interface{}{"text": "<div>Test</div>"},
			expected: "&lt;div&gt;Test&lt;/div&gt;",
		},
		{
			name:     "safe filter",
			template: "{{ text | safe }}",
			context:  map[string]interface{}{"text": "<b>bold</b>"},
			expected: "<b>bold</b>",
		},
		{
			name:     "int filter",
			template: "{{ num | int }}",
			context:  map[string]interface{}{"num": "42"},
			expected: "42",
		},
		{
			name:     "float filter",
			template: "{{ num | float }}",
			context:  map[string]interface{}{"num": "3.14"},
			expected: "3.14",
		},
		{
			name:     "string filter",
			template: "{{ num | string }}",
			context:  map[string]interface{}{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "list filter",
			template: "{{ items | list | length }}",
			context:  map[string]interface{}{"items": []interface{}{1, 2, 3}},
			expected: "3",
		},
		{
			name:     "abs with float",
			template: "{{ num | abs }}",
			context:  map[string]interface{}{"num": -3.5},
			expected: "3.5",
		},
		{
			name:     "abs with int",
			template: "{{ num | abs }}",
			context:  map[string]interface{}{"num": -10},
			expected: "10",
		},
		{
			name:     "int filter with int64",
			template: "{{ num | int }}",
			context:  map[string]interface{}{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "int filter with float",
			template: "{{ num | int }}",
			context:  map[string]interface{}{"num": 3.14},
			expected: "3",
		},
		{
			name:     "float filter with int64",
			template: "{{ num | float }}",
			context:  map[string]interface{}{"num": int64(42)},
			expected: "42",
		},
		{
			name:     "float filter with int",
			template: "{{ num | float }}",
			context:  map[string]interface{}{"num": 42},
			expected: "42",
		},
		{
			name:     "list filter with string",
			template: "{{ val | list | length }}",
			context:  map[string]interface{}{"val": "hello"},
			expected: "5",
		},
		{
			name:     "first filter with empty list",
			template: "{{ items | first }}",
			context:  map[string]interface{}{"items": []interface{}{}},
			expected: "",
		},
		{
			name:     "last filter with empty list",
			template: "{{ items | last }}",
			context:  map[string]interface{}{"items": []interface{}{}},
			expected: "",
		},
		{
			name:     "length filter with string",
			template: "{{ text | length }}",
			context:  map[string]interface{}{"text": "hello"},
			expected: "5",
		},
		{
			name:     "length filter with map",
			template: "{{ data | length }}",
			context:  map[string]interface{}{"data": map[string]interface{}{"a": 1, "b": 2}},
			expected: "2",
		},
		{
			name:     "capitalize empty string",
			template: "{{ text | capitalize }}",
			context:  map[string]interface{}{"text": ""},
			expected: "",
		},
		{
			name:     "abs with positive int64",
			template: "{{ num | abs }}",
			context:  map[string]interface{}{"num": int64(5)},
			expected: "5",
		},
		{
			name:     "select filter with odd test",
			template: "{{ numbers | select('odd') | list | length }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "3",
		},
		{
			name:     "select filter with even test",
			template: "{{ numbers | select('even') | join(',') }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "2,4",
		},
		{
			name:     "reject filter with odd test",
			template: "{{ numbers | reject('odd') | join(',') }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "2,4",
		},
		{
			name:     "reject filter with even test",
			template: "{{ numbers | reject('even') | join(',') }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,3,5",
		},
		{
			name:     "select filter with string test",
			template: "{{ items | select('string') | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"hello", int64(42), "world", int64(99)}},
			expected: "hello,world",
		},
		{
			name:     "select filter with number test",
			template: "{{ items | select('number') | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"hello", int64(42), "world", int64(99)}},
			expected: "42,99",
		},
		{
			name:     "selectattr filter with defined test",
			template: "{{ users | selectattr('age', 'defined') | length }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob"},
					map[string]interface{}{"name": "Charlie", "age": int64(25)},
				},
			},
			expected: "2",
		},
		{
			name:     "selectattr filter with even test",
			template: "{% for user in users | selectattr('age', 'even') %}{{ user.name }} {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "selectattr filter without test",
			template: "{% for user in users | selectattr('active') %}{{ user.name }} {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "active": true},
					map[string]interface{}{"name": "Bob", "active": false},
					map[string]interface{}{"name": "Charlie", "active": true},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "rejectattr filter with undefined test",
			template: "{{ users | rejectattr('age', 'undefined') | length }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob"},
					map[string]interface{}{"name": "Charlie", "age": int64(25)},
				},
			},
			expected: "2",
		},
		{
			name:     "rejectattr filter with odd test",
			template: "{% for user in users | rejectattr('age', 'odd') %}{{ user.name }} {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice Charlie ",
		},
		{
			name:     "rejectattr filter without test",
			template: "{% for user in users | rejectattr('active') %}{{ user.name }} {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "active": true},
					map[string]interface{}{"name": "Bob", "active": false},
					map[string]interface{}{"name": "Charlie"},
				},
			},
			expected: "Bob Charlie ",
		},
		{
			name:     "select filter with divisibleby test",
			template: "{{ numbers | select('divisibleby', 3) | join(',') }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(1), int64(3), int64(6), int64(9), int64(10)}},
			expected: "3,6,9",
		},
		{
			name:     "map filter with attribute",
			template: "{{ users | map('attribute', 'name') | join(', ') }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "Alice, Bob, Charlie",
		},
		{
			name:     "map filter with attribute and default",
			template: "{{ users | map('attribute', 'email', 'default', 'N/A') | join(', ') }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "email": "alice@example.com"},
					map[string]interface{}{"name": "Bob"},
					map[string]interface{}{"name": "Charlie", "email": "charlie@example.com"},
				},
			},
			expected: "alice@example.com, N/A, charlie@example.com",
		},
		{
			name:     "map filter with filter name",
			template: "{{ names | map('upper') | join(', ') }}",
			context:  map[string]interface{}{"names": []interface{}{"alice", "bob", "charlie"}},
			expected: "ALICE, BOB, CHARLIE",
		},
		{
			name:     "map filter with filter and args",
			template: "{{ numbers | map('abs') | join(',') }}",
			context:  map[string]interface{}{"numbers": []interface{}{int64(-5), int64(3), int64(-2), int64(7)}},
			expected: "5,3,2,7",
		},
		{
			name:     "map filter chained with other filters",
			template: "{{ users | map('attribute', 'age') | select('even') | join(',') }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(26)},
				},
			},
			expected: "30,26",
		},
		{
			name:     "format filter",
			template: "{{ '%s, %s!' | format('Hello', 'World') }}",
			context:  map[string]interface{}{},
			expected: "Hello, World!",
		},
		{
			name:     "format filter with numbers",
			template: "{{ 'Number: %d, Float: %.2f' | format(42, 3.14159) }}",
			context:  map[string]interface{}{},
			expected: "Number: 42, Float: 3.14",
		},
		{
			name:     "center filter default width",
			template: "{{ 'test' | center | length }}",
			context:  map[string]interface{}{},
			expected: "80",
		},
		{
			name:     "center filter with width",
			template: "{{ 'hi' | center(10) }}",
			context:  map[string]interface{}{},
			expected: "    hi    ",
		},
		{
			name:     "center filter odd padding",
			template: "{{ 'odd' | center(10) }}",
			context:  map[string]interface{}{},
			expected: "   odd    ",
		},
		{
			name:     "center filter already wide",
			template: "{{ 'verylongtext' | center(5) }}",
			context:  map[string]interface{}{},
			expected: "verylongtext",
		},
		{
			name:     "indent filter default",
			template: "{{ text | indent }}",
			context:  map[string]interface{}{"text": "Line1\nLine2\nLine3"},
			expected: "Line1\n    Line2\n    Line3",
		},
		{
			name:     "indent filter with width",
			template: "{{ text | indent(2) }}",
			context:  map[string]interface{}{"text": "Line1\nLine2"},
			expected: "Line1\n  Line2",
		},
		{
			name:     "indent filter with first",
			template: "{{ text | indent(2, true) }}",
			context:  map[string]interface{}{"text": "Line1\nLine2"},
			expected: "  Line1\n  Line2",
		},
		{
			name:     "indent filter with blank lines",
			template: "{{ text | indent(2, false, true) }}",
			context:  map[string]interface{}{"text": "Line1\n\nLine3"},
			expected: "Line1\n  \n  Line3",
		},
		{
			name:     "wordcount filter",
			template: "{{ text | wordcount }}",
			context:  map[string]interface{}{"text": "This is a test"},
			expected: "4",
		},
		{
			name:     "wordcount filter with multiple spaces",
			template: "{{ text | wordcount }}",
			context:  map[string]interface{}{"text": "Hello    World   Test"},
			expected: "3",
		},
		{
			name:     "wordcount filter empty",
			template: "{{ text | wordcount }}",
			context:  map[string]interface{}{"text": ""},
			expected: "0",
		},
		{
			name:     "striptags filter basic",
			template: "{{ text | striptags }}",
			context:  map[string]interface{}{"text": "Hello <b>world</b>"},
			expected: "Hello world",
		},
		{
			name:     "striptags filter multiple tags",
			template: "{{ text | striptags }}",
			context:  map[string]interface{}{"text": "<p>Hello <strong>bold</strong> and <em>italic</em></p>"},
			expected: "Hello bold and italic",
		},
		{
			name:     "striptags filter with whitespace",
			template: "{{ text | striptags }}",
			context:  map[string]interface{}{"text": "Hello   <br>   world   <hr>   test"},
			expected: "Hello world test",
		},
		{
			name:     "striptags filter no tags",
			template: "{{ text | striptags }}",
			context:  map[string]interface{}{"text": "Just plain text"},
			expected: "Just plain text",
		},
		{
			name:     "truncate filter default",
			template: "{{ text | truncate(9) }}",
			context:  map[string]interface{}{"text": "foo bar baz qux"},
			expected: "foo...",
		},
		{
			name:     "truncate filter killwords",
			template: "{{ text | truncate(9, true) }}",
			context:  map[string]interface{}{"text": "foo bar baz qux quux"},
			expected: "foo ba...",
		},
		{
			name:     "truncate filter custom end",
			template: "{{ text | truncate(10, false, '…') }}",
			context:  map[string]interface{}{"text": "Hello world test"},
			expected: "Hello…",
		},
		{
			name:     "truncate filter within leeway",
			template: "{{ text | truncate(10, false, '...', 5) }}",
			context:  map[string]interface{}{"text": "Hello world"},
			expected: "Hello world",
		},
		{
			name:     "truncate filter no truncation needed",
			template: "{{ text | truncate(20) }}",
			context:  map[string]interface{}{"text": "Short"},
			expected: "Short",
		},
		{
			name:     "wordwrap filter default",
			template: "{{ text | wordwrap(10) }}",
			context:  map[string]interface{}{"text": "Hello world this is a test"},
			expected: "Hello\nworld this\nis a test",
		},
		{
			name:     "wordwrap filter custom width",
			template: "{{ text | wordwrap(15) }}",
			context:  map[string]interface{}{"text": "The quick brown fox jumps"},
			expected: "The quick brown\nfox jumps",
		},
		{
			name:     "wordwrap filter long word break",
			template: "{{ text | wordwrap(5, true) }}",
			context:  map[string]interface{}{"text": "verylongword"},
			expected: "veryl\nongwo\nrd",
		},
		{
			name:     "wordwrap filter long word no break",
			template: "{{ text | wordwrap(5, false) }}",
			context:  map[string]interface{}{"text": "short verylongword end"},
			expected: "short\nverylongword\nend",
		},
		{
			name:     "wordwrap filter custom wrapstring",
			template: "{{ text | wordwrap(10, true, '<br>') }}",
			context:  map[string]interface{}{"text": "Hello world test"},
			expected: "Hello<br>world test",
		},
		{
			name:     "wordwrap filter preserve paragraphs",
			template: "{{ text | wordwrap(10) }}",
			context:  map[string]interface{}{"text": "First para\n\nSecond para here"},
			expected: "First para\n\nSecond\npara here",
		},
		{
			name:     "sort filter basic",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{int64(3), int64(1), int64(2)}},
			expected: "1,2,3",
		},
		{
			name:     "sort filter strings",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"banana", "apple", "cherry"}},
			expected: "apple,banana,cherry",
		},
		{
			name:     "sort filter reverse",
			template: "{{ items | sort(true) | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3)}},
			expected: "3,2,1",
		},
		{
			name:     "sort filter case insensitive",
			template: "{{ items | sort | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"Banana", "apple", "Cherry"}},
			expected: "apple,Banana,Cherry",
		},
		{
			name:     "sort filter case sensitive",
			template: "{{ items | sort(false, true) | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"Banana", "apple", "Cherry"}},
			expected: "Banana,Cherry,apple",
		},
		{
			name:     "sort filter by attribute",
			template: "{% for user in users | sort(false, false, 'age') %}{{ user.name }} {% endfor %}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Bob Alice Charlie ",
		},
		{
			name:     "unique filter basic",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(2), int64(3), int64(1)}},
			expected: "1,2,3",
		},
		{
			name:     "unique filter strings",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"apple", "banana", "apple", "cherry", "banana"}},
			expected: "apple,banana,cherry",
		},
		{
			name:     "unique filter case insensitive",
			template: "{{ items | unique | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"Apple", "apple", "APPLE"}},
			expected: "Apple",
		},
		{
			name:     "unique filter case sensitive",
			template: "{{ items | unique(true) | join(',') }}",
			context:  map[string]interface{}{"items": []interface{}{"Apple", "apple", "APPLE"}},
			expected: "Apple,apple,APPLE",
		},
		{
			name:     "slice filter basic",
			template: "{% for group in items | slice(3) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}},
			expected: "1,2 3,4 5,6 ",
		},
		{
			name:     "slice filter uneven",
			template: "{% for group in items | slice(3) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2 3,4 5 ",
		},
		{
			name:     "slice filter with fill",
			template: "{% for group in items | slice(3, 0) %}{{ group | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2 3,4 5 ",
		},
		{
			name:     "batch filter basic",
			template: "{% for batch in items | batch(3) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5), int64(6)}},
			expected: "1,2,3 4,5,6 ",
		},
		{
			name:     "batch filter incomplete",
			template: "{% for batch in items | batch(3) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2,3 4,5 ",
		},
		{
			name:     "batch filter with fill",
			template: "{% for batch in items | batch(3, 0) %}{{ batch | join(',') }} {% endfor %}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "1,2,3 4,5,0 ",
		},
		{
			name:     "sum filter basic",
			template: "{{ items | sum }}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3), int64(4), int64(5)}},
			expected: "15",
		},
		{
			name:     "sum filter with start",
			template: "{{ items | sum(10) }}",
			context:  map[string]interface{}{"items": []interface{}{int64(1), int64(2), int64(3)}},
			expected: "16",
		},
		{
			name:     "sum filter with attribute",
			template: "{{ items | sum('price') }}",
			context: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"name": "Apple", "price": int64(10)},
					map[string]interface{}{"name": "Banana", "price": int64(5)},
					map[string]interface{}{"name": "Cherry", "price": int64(15)},
				},
			},
			expected: "30",
		},
		{
			name:     "sum filter empty list",
			template: "{{ items | sum }}",
			context:  map[string]interface{}{"items": []interface{}{}},
			expected: "0",
		},
		{
			name:     "min filter basic",
			template: "{{ items | min }}",
			context:  map[string]interface{}{"items": []interface{}{int64(5), int64(2), int64(8), int64(1), int64(9)}},
			expected: "1",
		},
		{
			name:     "min filter strings",
			template: "{{ items | min }}",
			context:  map[string]interface{}{"items": []interface{}{"banana", "apple", "cherry"}},
			expected: "apple",
		},
		{
			name:     "min filter by attribute",
			template: "{{ (users | min(false, 'age')).name }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Bob",
		},
		{
			name:     "max filter basic",
			template: "{{ items | max }}",
			context:  map[string]interface{}{"items": []interface{}{int64(5), int64(2), int64(8), int64(1), int64(9)}},
			expected: "9",
		},
		{
			name:     "max filter strings",
			template: "{{ items | max }}",
			context:  map[string]interface{}{"items": []interface{}{"banana", "apple", "cherry"}},
			expected: "cherry",
		},
		{
			name:     "max filter by attribute",
			template: "{{ (users | max(false, 'age')).name }}",
			context: map[string]interface{}{
				"users": []interface{}{
					map[string]interface{}{"name": "Alice", "age": int64(30)},
					map[string]interface{}{"name": "Bob", "age": int64(25)},
					map[string]interface{}{"name": "Charlie", "age": int64(35)},
				},
			},
			expected: "Charlie",
		},
		{
			name:     "groupby filter basic",
			template: "{% for group in items | groupby('category') %}{{ group.grouper }}: {{ group.list | length }} {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"name": "Apple", "category": "fruit"},
					map[string]interface{}{"name": "Banana", "category": "fruit"},
					map[string]interface{}{"name": "Carrot", "category": "vegetable"},
					map[string]interface{}{"name": "Cherry", "category": "fruit"},
				},
			},
			expected: "fruit: 3 vegetable: 1 ",
		},
		{
			name:     "groupby filter iteration",
			template: "{% for group in items | groupby('type') %}{{ group.grouper }}: {% for item in group.list %}{{ item.name }} {% endfor %}| {% endfor %}",
			context: map[string]interface{}{
				"items": []interface{}{
					map[string]interface{}{"name": "A", "type": "1"},
					map[string]interface{}{"name": "B", "type": "2"},
					map[string]interface{}{"name": "C", "type": "1"},
				},
			},
			expected: "1: A C | 2: B | ",
		},
		{
			name:     "dictsort filter basic",
			template: "{% for pair in dict | dictsort %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"z": "last", "a": "first", "m": "middle"},
			},
			expected: "a:first m:middle z:last ",
		},
		{
			name:     "dictsort filter reverse",
			template: "{% for pair in dict | dictsort(false, 'key', true) %}{{ pair[0] }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"a": 1, "b": 2, "c": 3},
			},
			expected: "c b a ",
		},
		{
			name:     "dictsort filter by value",
			template: "{% for pair in dict | dictsort(false, 'value') %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"a": int64(3), "b": int64(1), "c": int64(2)},
			},
			expected: "b:1 c:2 a:3 ",
		},
		{
			name:     "dictsort filter case sensitive",
			template: "{% for pair in dict | dictsort(true) %}{{ pair[0] }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"Apple": 1, "banana": 2, "Cherry": 3},
			},
			expected: "Apple Cherry banana ",
		},
		{
			name:     "items filter basic",
			template: "{% for pair in dict | items %}{{ pair[0] }}:{{ pair[1] }} {% endfor %}",
			context: map[string]interface{}{
				"dict": map[string]interface{}{"name": "Alice", "age": int64(30)},
			},
			expected: "", // Map iteration order is not guaranteed
		},
		{
			name:     "items filter with undefined",
			template: "{% for pair in missing | items %}{{ pair[0] }} {% endfor %}",
			context:  map[string]interface{}{},
			expected: "",
		},
		{
			name:     "attr filter basic",
			template: "{{ user | attr('name') }}",
			context: map[string]interface{}{
				"user": map[string]interface{}{"name": "Bob", "age": int64(25)},
			},
			expected: "Bob",
		},
		{
			name:     "attr filter missing attribute",
			template: "{{ user | attr('missing') }}",
			context: map[string]interface{}{
				"user": map[string]interface{}{"name": "Bob"},
			},
			expected: "",
		},
		{
			name:     "attr filter nested",
			template: "{{ data | attr('user') | attr('name') }}",
			context: map[string]interface{}{
				"data": map[string]interface{}{
					"user": map[string]interface{}{"name": "Charlie"},
				},
			},
			expected: "Charlie",
		},
		{
			name:     "tojson filter basic",
			template: "{{ data | tojson }}",
			context: map[string]interface{}{
				"data": map[string]interface{}{"name": "Alice", "age": int64(30)},
			},
			expected: "{\"age\":30,\"name\":\"Alice\"}",
		},
		{
			name:     "tojson filter array",
			template: "{{ items | tojson }}",
			context: map[string]interface{}{
				"items": []interface{}{int64(1), int64(2), int64(3)},
			},
			expected: "[1,2,3]",
		},
		{
			name:     "tojson filter string",
			template: "{{ text | tojson }}",
			context: map[string]interface{}{
				"text": "hello world",
			},
			expected: "\"hello world\"",
		},
		{
			name:     "tojson filter with indent",
			template: "{{ data | tojson(2) }}",
			context: map[string]interface{}{
				"data": map[string]interface{}{"a": int64(1), "b": int64(2)},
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
