package main

import (
	"fmt"

	"github.com/vitalvas/gojinja2"
)

func main() {
	simpleExample()
	filterExample()
	loopExample()
	conditionalExample()
	elifExample()
	whitespaceControlExample()
	customDelimitersExample()
}

func simpleExample() {
	fmt.Println("=== Simple Example ===")
	template := "Hello {{ name }}!"
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"name": "World",
	})
	fmt.Println(result)
	fmt.Println()
}

func filterExample() {
	fmt.Println("=== Filter Example ===")
	template := "{{ message | upper }}"
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"message": "hello world",
	})
	fmt.Println(result)
	fmt.Println()
}

func loopExample() {
	fmt.Println("=== Loop Example ===")
	template := `{% for item in items %}
- {{ item }}
{% endfor %}`
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"items": []interface{}{"apple", "banana", "orange"},
	})
	fmt.Println(result)
}

func conditionalExample() {
	fmt.Println("=== Conditional Example ===")
	template := `{% if score >= 90 %}
Grade: A
{% else %}
Grade: B or lower
{% endif %}`
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"score": int64(95),
	})
	fmt.Println(result)
}

func elifExample() {
	fmt.Println("=== Elif Example ===")
	template := `{% if score >= 90 %}
Grade: A
{% elif score >= 80 %}
Grade: B
{% elif score >= 70 %}
Grade: C
{% elif score >= 60 %}
Grade: D
{% else %}
Grade: F
{% endif %}`
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"score": int64(85),
	})
	fmt.Println(result)
}

func whitespaceControlExample() {
	fmt.Println("=== Whitespace Control Example ===")
	template := `<ul>
{%- for item in items %}
  <li>{{ item }}</li>
{%- endfor %}
</ul>`
	result, _ := gojinja2.RenderString(template, map[string]interface{}{
		"items": []interface{}{"apple", "banana", "orange"},
	})
	fmt.Println(result)
}

func customDelimitersExample() {
	fmt.Println("=== Custom Delimiters Example ===")
	env := gojinja2.NewEnvironment(nil)
	env.SetVariableDelimiters("[[", "]]")
	env.SetBlockDelimiters("[%", "%]")
	env.SetCommentDelimiters("[*", "*]")

	template := `[% for item in items %]
- [[ item ]]
[% endfor %]
[* This is a comment *]
Total: [[ items | length ]]`

	tmpl, _ := env.FromString(template)
	result, _ := tmpl.Render(map[string]interface{}{
		"items": []interface{}{"apple", "banana", "orange"},
	})
	fmt.Println(result)
}
