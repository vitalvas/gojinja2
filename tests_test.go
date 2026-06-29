package gojinja2

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTests(t *testing.T) {
	tests := []struct {
		name     string
		template string
		context  map[string]interface{}
		expected string
	}{
		{
			name:     "defined test",
			template: "{% if name is defined %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"name": "alice"},
			expected: "yes",
		},
		{
			name:     "undefined test",
			template: "{% if name is undefined %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{},
			expected: "yes",
		},
		{
			name:     "odd test",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(3)},
			expected: "yes",
		},
		{
			name:     "even test",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(4)},
			expected: "yes",
		},
		{
			name:     "divisibleby test",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(9)},
			expected: "yes",
		},
		{
			name:     "string test",
			template: "{% if value is string %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "number test",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": int64(42)},
			expected: "yes",
		},
		{
			name:     "none test",
			template: "{% if value is none %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "yes",
		},
		{
			name:     "boolean test with true",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "yes",
		},
		{
			name:     "boolean test with false",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "yes",
		},
		{
			name:     "boolean test with non-boolean",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "true"},
			expected: "no",
		},
		{
			name:     "boolean test with int",
			template: "{% if value is boolean %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 1},
			expected: "no",
		},
		{
			name:     "true test with true",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "yes",
		},
		{
			name:     "true test with false",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "no",
		},
		{
			name:     "true test with truthy value",
			template: "{% if value is true %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 1},
			expected: "no",
		},
		{
			name:     "false test with false",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": false},
			expected: "yes",
		},
		{
			name:     "false test with true",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": true},
			expected: "no",
		},
		{
			name:     "false test with falsy value",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 0},
			expected: "no",
		},
		{
			name:     "false test with nil",
			template: "{% if value is false %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "no",
		},
		{
			name:     "iterable test",
			template: "{% if value is iterable %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "mapping test",
			template: "{% if value is mapping %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": map[string]interface{}{"key": "value"}},
			expected: "yes",
		},
		{
			name:     "sequence test",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "upper test",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HELLO"},
			expected: "yes",
		},
		{
			name:     "lower test",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "negated test",
			template: "{% if num is not odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(4)},
			expected: "yes",
		},
		{
			name:     "odd test with int",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3},
			expected: "yes",
		},
		{
			name:     "even test with int",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4},
			expected: "yes",
		},
		{
			name:     "divisibleby with int",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 9},
			expected: "yes",
		},
		{
			name:     "divisibleby with int64",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(12)},
			expected: "yes",
		},
		{
			name:     "number test with int",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 42},
			expected: "yes",
		},
		{
			name:     "number test with float",
			template: "{% if value is number %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": 3.14},
			expected: "yes",
		},
		{
			name:     "iterable test with string",
			template: "{% if value is iterable %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "sequence test with array",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": []interface{}{1, 2, 3}},
			expected: "yes",
		},
		{
			name:     "upper test with mixed case",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HeLLO"},
			expected: "no",
		},
		{
			name:     "lower test with mixed case",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "HeLLo"},
			expected: "no",
		},
		{
			name:     "string is sequence",
			template: "{% if value is sequence %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "hello"},
			expected: "yes",
		},
		{
			name:     "odd test with float64",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3.0},
			expected: "yes",
		},
		{
			name:     "even test with float64",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4.0},
			expected: "yes",
		},
		{
			name:     "divisibleby with float64 value",
			template: "{% if num is divisibleby(3) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 9.0},
			expected: "yes",
		},
		{
			name:     "divisibleby with float64 divisor",
			template: "{% if num is divisibleby(divisor) %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": int64(9), "divisor": 3.0},
			expected: "yes",
		},
		{
			name:     "odd test with non-whole float",
			template: "{% if num is odd %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 3.5},
			expected: "no",
		},
		{
			name:     "even test with non-whole float",
			template: "{% if num is even %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"num": 4.5},
			expected: "no",
		},
		{
			name:     "upper test with empty string",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": ""},
			expected: "no",
		},
		{
			name:     "lower test with empty string",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": ""},
			expected: "no",
		},
		{
			name:     "upper test with numbers",
			template: "{% if value is upper %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "123"},
			expected: "no",
		},
		{
			name:     "lower test with special chars",
			template: "{% if value is lower %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": "!!!"},
			expected: "no",
		},
		{
			name:     "mapping test with nil",
			template: "{% if value is mapping %}yes{% else %}no{% endif %}",
			context:  map[string]interface{}{"value": nil},
			expected: "no",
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

func TestTestsOddEvenCoverage(t *testing.T) {
	oddCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"int64 odd", int64(3), true},
		{"int64 even", int64(4), false},
		{"int odd", 5, true},
		{"int even", 6, false},
		{"float64 whole odd", float64(7), true},
		{"float64 whole even", float64(8), false},
		{"float64 non-whole", float64(3.5), false},
		{"float32 whole odd", float32(9), true},
		{"float32 whole even", float32(10), false},
		{"float32 non-whole", float32(4.5), false},
		{"string default", "x", false},
	}

	for _, tc := range oddCases {
		t.Run(fmt.Sprintf("odd/%s", tc.name), func(t *testing.T) {
			got, err := testOdd(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}

	evenCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"int64 even", int64(4), true},
		{"int64 odd", int64(3), false},
		{"int even", 6, true},
		{"int odd", 5, false},
		{"float64 whole even", float64(8), true},
		{"float64 whole odd", float64(7), false},
		{"float64 non-whole", float64(4.5), false},
		{"float32 whole even", float32(10), true},
		{"float32 whole odd", float32(9), false},
		{"float32 non-whole", float32(3.5), false},
		{"string default", "x", false},
	}

	for _, tc := range evenCases {
		t.Run(fmt.Sprintf("even/%s", tc.name), func(t *testing.T) {
			got, err := testEven(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestTestsDivisibleBy(t *testing.T) {
	cases := []struct {
		name     string
		value    interface{}
		args     []interface{}
		expected bool
	}{
		{"no args", int64(9), nil, false},
		{"int64 divisible", int64(9), []interface{}{int64(3)}, true},
		{"int64 not divisible", int64(10), []interface{}{int64(3)}, false},
		{"int value", 9, []interface{}{3}, true},
		{"float64 whole value", float64(9), []interface{}{int64(3)}, true},
		{"float64 non-whole value", float64(9.5), []interface{}{int64(3)}, false},
		{"float32 whole value", float32(9), []interface{}{int64(3)}, true},
		{"float32 non-whole value", float32(9.5), []interface{}{int64(3)}, false},
		{"non-numeric value", "x", []interface{}{int64(3)}, false},
		{"int divisor", int64(9), []interface{}{3}, true},
		{"float64 whole divisor", int64(9), []interface{}{float64(3)}, true},
		{"float64 non-whole divisor", int64(9), []interface{}{float64(3.5)}, false},
		{"float32 whole divisor", int64(9), []interface{}{float32(3)}, true},
		{"float32 non-whole divisor", int64(9), []interface{}{float32(3.5)}, false},
		{"non-numeric divisor", int64(9), []interface{}{"x"}, false},
		{"zero divisor", int64(9), []interface{}{int64(0)}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := testDivisibleBy(tc.value, tc.args)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestTestsIterableSequence(t *testing.T) {
	iterableCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"slice", []int{1, 2}, true},
		{"array", [2]int{1, 2}, true},
		{"map", map[string]int{"a": 1}, true},
		{"string", "hello", true},
		{"int default", 42, false},
	}

	for _, tc := range iterableCases {
		t.Run(fmt.Sprintf("iterable/%s", tc.name), func(t *testing.T) {
			got, err := testIterable(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}

	sequenceCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"slice", []int{1, 2}, true},
		{"array", [2]int{1, 2}, true},
		{"string", "hello", true},
		{"map default", map[string]int{"a": 1}, false},
		{"int default", 42, false},
	}

	for _, tc := range sequenceCases {
		t.Run(fmt.Sprintf("sequence/%s", tc.name), func(t *testing.T) {
			got, err := testSequence(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func TestTestsUpperLower(t *testing.T) {
	upperCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"all upper", "HELLO", true},
		{"mixed", "Hello", false},
		{"empty", "", false},
		{"no letters", "123", false},
		{"non-string", 42, false},
	}

	for _, tc := range upperCases {
		t.Run(fmt.Sprintf("upper/%s", tc.name), func(t *testing.T) {
			got, err := testUpper(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}

	lowerCases := []struct {
		name     string
		value    interface{}
		expected bool
	}{
		{"all lower", "hello", true},
		{"mixed", "Hello", false},
		{"empty", "", false},
		{"no letters", "123", false},
		{"non-string", 42, false},
	}

	for _, tc := range lowerCases {
		t.Run(fmt.Sprintf("lower/%s", tc.name), func(t *testing.T) {
			got, err := testLower(tc.value, nil)
			require.NoError(t, err)
			assert.Equal(t, tc.expected, got)
		})
	}
}

func BenchmarkTests(b *testing.B) {
	source := `{% for n in nums %}{% if n is odd %}o{% elif n is divisibleby(4) %}q{% else %}e{% endif %}{% endfor %}`
	tmpl, err := NewEnvironment(nil).FromString(source)
	if err != nil {
		b.Fatal(err)
	}
	nums := make([]interface{}, 0, 30)
	for i := 0; i < 30; i++ {
		nums = append(nums, int64(i))
	}
	ctx := map[string]interface{}{"nums": nums}

	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, err := tmpl.Render(ctx); err != nil {
			b.Fatal(err)
		}
	}
}

func FuzzTests(f *testing.F) {
	seeds := []string{
		"{% if x is defined %}y{% endif %}",
		"{% if x is odd %}y{% endif %}",
		"{% if x is even %}y{% endif %}",
		"{% if x is divisibleby(3) %}y{% endif %}",
		"{% if x is iterable %}y{% endif %}",
		"{% if x is string %}y{% endif %}",
		"{% if x is upper %}y{% endif %}",
		"{% if x is none %}y{% endif %}",
	}
	for _, s := range seeds {
		f.Add(s)
	}

	ctx := map[string]interface{}{"x": int64(6)}

	f.Fuzz(func(_ *testing.T, input string) {
		// Rendering an arbitrary "is test" template must never panic.
		_, _ = RenderString(input, ctx)
	})
}
