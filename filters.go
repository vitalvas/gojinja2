package gojinja2

import (
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

type FilterFunc func(value any, args []any) (any, error)

// mappableFilters holds every built-in filter that the "map" filter can apply to
// individual elements. It deliberately excludes "map" itself: filterMap looks
// filters up here, so including filterMap would create a static initialization
// cycle (builtinFilters -> filterMap -> builtinFilters).
var mappableFilters = map[string]FilterFunc{
	"upper":       filterUpper,
	"lower":       filterLower,
	"capitalize":  filterCapitalize,
	"title":       filterTitle,
	"trim":        filterTrim,
	"length":      filterLength,
	"default":     filterDefault,
	"join":        filterJoin,
	"reverse":     filterReverse,
	"first":       filterFirst,
	"last":        filterLast,
	"abs":         filterAbs,
	"replace":     filterReplace,
	"escape":      filterEscape,
	"forceescape": filterForceEscape,
	"safe":        filterSafe,
	"int":         filterInt,
	"float":       filterFloat,
	"string":      filterString,
	"list":        filterList,
	"select":      filterSelect,
	"reject":      filterReject,
	"selectattr":  filterSelectAttr,
	"rejectattr":  filterRejectAttr,
	"format":      filterFormat,
	"center":      filterCenter,
	"indent":      filterIndent,
	"wordcount":   filterWordcount,
	"striptags":   filterStriptags,
	"truncate":    filterTruncate,
	"wordwrap":    filterWordwrap,
	"sort":        filterSort,
	"unique":      filterUnique,
	"slice":       filterSlice,
	"batch":       filterBatch,
	"sum":         filterSum,
	"min":         filterMin,
	"max":         filterMax,
	"groupby":     filterGroupby,
	"dictsort":    filterDictsort,
	"items":       filterItems,
	"attr":        filterAttr,
	"tojson":      filterToJSON,
}

// builtinFilters is the full registry exposed to templates: every mappable
// filter plus "map" itself. It is assembled by allBuiltinFilters so the package
// can avoid a static initialization cycle (filterMap reads mappableFilters).
var builtinFilters = allBuiltinFilters()

func allBuiltinFilters() map[string]FilterFunc {
	filters := maps.Clone(mappableFilters)
	filters["map"] = filterMap
	return filters
}

func filterUpper(value any, _ []any) (any, error) {
	s := toString(value)
	return strings.ToUpper(s), nil
}

func filterLower(value any, _ []any) (any, error) {
	s := toString(value)
	return strings.ToLower(s), nil
}

func filterCapitalize(value any, _ []any) (any, error) {
	s := toString(value)
	if len(s) == 0 {
		return s, nil
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:]), nil
}

func filterTitle(value any, _ []any) (any, error) {
	s := toString(value)

	// Custom title case implementation to replace deprecated strings.Title
	var result strings.Builder
	result.Grow(len(s))

	inWord := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if !inWord {
				result.WriteRune(unicode.ToUpper(r))
				inWord = true
			} else {
				result.WriteRune(unicode.ToLower(r))
			}
		} else {
			result.WriteRune(r)
			inWord = false
		}
	}

	return result.String(), nil
}

func filterTrim(value any, _ []any) (any, error) {
	s := toString(value)
	return strings.TrimSpace(s), nil
}

func filterLength(value any, _ []any) (any, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.String:
		return int64(len(v.String())), nil
	case reflect.Array, reflect.Slice, reflect.Map:
		return int64(v.Len()), nil
	default:
		return nil, fmt.Errorf("length filter: unsupported type %T", value)
	}
}

func filterDefault(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("default filter requires an argument")
	}
	if isNil(value) || isEmpty(value) {
		return args[0], nil
	}
	return value, nil
}

func filterJoin(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("join filter requires a separator argument")
	}
	sep := toString(args[0])

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("join filter: expected array or slice, got %T", value)
	}

	var parts []string
	for i := 0; i < v.Len(); i++ {
		parts = append(parts, toString(v.Index(i).Interface()))
	}

	return strings.Join(parts, sep), nil
}

func filterReverse(value any, _ []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("reverse filter: expected array or slice, got %T", value)
	}

	length := v.Len()
	result := make([]any, length)
	for i := range length {
		result[i] = v.Index(length - 1 - i).Interface()
	}

	return result, nil
}

func filterFirst(value any, _ []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("first filter: expected array or slice, got %T", value)
	}
	if v.Len() == 0 {
		return nil, nil
	}
	return v.Index(0).Interface(), nil
}

func filterLast(value any, _ []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("last filter: expected array or slice, got %T", value)
	}
	if v.Len() == 0 {
		return nil, nil
	}
	return v.Index(v.Len() - 1).Interface(), nil
}

func filterAbs(value any, _ []any) (any, error) {
	switch v := value.(type) {
	case int64:
		if v < 0 {
			return -v, nil
		}
		return v, nil
	case float64:
		if v < 0 {
			return -v, nil
		}
		return v, nil
	case int:
		if v < 0 {
			return -v, nil
		}
		return v, nil
	default:
		return nil, fmt.Errorf("abs filter: unsupported type %T", value)
	}
}

func filterReplace(value any, args []any) (any, error) {
	if len(args) < 2 {
		return nil, fmt.Errorf("replace filter requires old and new arguments")
	}
	s := toString(value)
	old := toString(args[0])
	newStr := toString(args[1])
	return strings.ReplaceAll(s, old, newStr), nil
}

func filterEscape(value any, _ []any) (any, error) {
	s := toString(value)
	return html.EscapeString(s), nil
}

func filterForceEscape(value any, _ []any) (any, error) {
	// In Jinja2, forceescape escapes even strings marked as safe
	// Since this implementation doesn't track safe strings, it's equivalent to escape
	s := toString(value)
	return html.EscapeString(s), nil
}

func filterSafe(value any, _ []any) (any, error) {
	return value, nil
}

func filterInt(value any, _ []any) (any, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case float64:
		return int64(v), nil
	case string:
		var i int64
		_, err := fmt.Sscanf(v, "%d", &i)
		return i, err
	case int:
		return int64(v), nil
	default:
		return nil, fmt.Errorf("int filter: cannot convert %T to int", value)
	}
}

func filterFloat(value any, _ []any) (any, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case string:
		var f float64
		_, err := fmt.Sscanf(v, "%f", &f)
		return f, err
	case int:
		return float64(v), nil
	default:
		return nil, fmt.Errorf("float filter: cannot convert %T to float", value)
	}
}

func filterString(value any, _ []any) (any, error) {
	return toString(value), nil
}

func filterList(value any, _ []any) (any, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		return value, nil
	case reflect.String:
		s := v.String()
		result := make([]any, len(s))
		for i, c := range s {
			result[i] = string(c)
		}
		return result, nil
	default:
		return []any{value}, nil
	}
}

func toString(value any) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'g', -1, 64)
	case bool:
		// Jinja2 uses capitalized True/False
		if v {
			return "True"
		}
		return "False"
	case int:
		return strconv.Itoa(v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func isNil(value any) bool {
	if value == nil {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	}
	return false
}

func isEmpty(value any) bool {
	if isNil(value) {
		return true
	}
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.String:
		return v.Len() == 0
	case reflect.Bool:
		return !v.Bool()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int() == 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return v.Uint() == 0
	case reflect.Float32, reflect.Float64:
		return v.Float() == 0
	}
	return false
}

func filterSelect(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("select filter requires a test name argument")
	}

	testName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("select filter: test name must be a string")
	}

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("select filter: expected array or slice, got %T", value)
	}

	testFn, ok := builtinTests[testName]
	if !ok {
		return nil, fmt.Errorf("select filter: unknown test '%s'", testName)
	}

	var result []any
	testArgs := args[1:]

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		passes, err := testFn(item, testArgs)
		if err != nil {
			return nil, fmt.Errorf("select filter: test error: %w", err)
		}
		if passes {
			result = append(result, item)
		}
	}

	return result, nil
}

func filterReject(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("reject filter requires a test name argument")
	}

	testName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("reject filter: test name must be a string")
	}

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("reject filter: expected array or slice, got %T", value)
	}

	testFn, ok := builtinTests[testName]
	if !ok {
		return nil, fmt.Errorf("reject filter: unknown test '%s'", testName)
	}

	var result []any
	testArgs := args[1:]

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		passes, err := testFn(item, testArgs)
		if err != nil {
			return nil, fmt.Errorf("reject filter: test error: %w", err)
		}
		if !passes {
			result = append(result, item)
		}
	}

	return result, nil
}

func filterSelectAttr(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("selectattr filter requires an attribute name argument")
	}

	attrName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("selectattr filter: attribute name must be a string")
	}

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("selectattr filter: expected array or slice, got %T", value)
	}

	var result []any

	if len(args) == 1 {
		// No test specified, select items where attribute is truthy
		for i := 0; i < v.Len(); i++ {
			item := v.Index(i).Interface()
			attrValue := getAttr(item, attrName)
			if !isEmpty(attrValue) && !isNil(attrValue) {
				result = append(result, item)
			}
		}
		return result, nil
	}

	// Test specified
	testName, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("selectattr filter: test name must be a string")
	}

	testFn, ok := builtinTests[testName]
	if !ok {
		return nil, fmt.Errorf("selectattr filter: unknown test '%s'", testName)
	}

	testArgs := args[2:]

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		attrValue := getAttr(item, attrName)

		passes, err := testFn(attrValue, testArgs)
		if err != nil {
			return nil, fmt.Errorf("selectattr filter: test error: %w", err)
		}
		if passes {
			result = append(result, item)
		}
	}

	return result, nil
}

func filterRejectAttr(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("rejectattr filter requires an attribute name argument")
	}

	attrName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("rejectattr filter: attribute name must be a string")
	}

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("rejectattr filter: expected array or slice, got %T", value)
	}

	var result []any

	if len(args) == 1 {
		// No test specified, reject items where attribute is truthy
		for i := 0; i < v.Len(); i++ {
			item := v.Index(i).Interface()
			attrValue := getAttr(item, attrName)
			if isEmpty(attrValue) || isNil(attrValue) {
				result = append(result, item)
			}
		}
		return result, nil
	}

	// Test specified
	testName, ok := args[1].(string)
	if !ok {
		return nil, fmt.Errorf("rejectattr filter: test name must be a string")
	}

	testFn, ok := builtinTests[testName]
	if !ok {
		return nil, fmt.Errorf("rejectattr filter: unknown test '%s'", testName)
	}

	testArgs := args[2:]

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		attrValue := getAttr(item, attrName)

		passes, err := testFn(attrValue, testArgs)
		if err != nil {
			return nil, fmt.Errorf("rejectattr filter: test error: %w", err)
		}
		if !passes {
			result = append(result, item)
		}
	}

	return result, nil
}

func filterMap(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("map filter requires at least one argument")
	}

	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("map filter: expected array or slice, got %T", value)
	}

	var result []any

	// Check if first argument is "attribute" - this means we're extracting an attribute
	// In Jinja2, this would be: {{ users|map(attribute='username') }}
	// But in our implementation, the parser converts this to: {{ users|map('attribute', 'username') }}
	if len(args) >= 2 {
		if attrKeyword, ok := args[0].(string); ok && attrKeyword == "attribute" {
			attrName, ok := args[1].(string)
			if !ok {
				return nil, fmt.Errorf("map filter: attribute name must be a string")
			}

			// Extract default value if provided
			var defaultValue any
			hasDefault := len(args) >= 4 && args[2] == "default"
			if hasDefault {
				defaultValue = args[3]
			}

			for i := 0; i < v.Len(); i++ {
				item := v.Index(i).Interface()
				attrValue := getAttr(item, attrName)
				if attrValue == nil && hasDefault {
					result = append(result, defaultValue)
				} else {
					result = append(result, attrValue)
				}
			}
			return result, nil
		}
	}

	// Otherwise, first argument is a filter name - apply builtin filter
	filterName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("map filter: filter name must be a string")
	}

	filterArgs := args[1:]

	filter, ok := mappableFilters[filterName]
	if !ok {
		return nil, fmt.Errorf("map filter: unknown filter: %s", filterName)
	}

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		transformed, err := filter(item, filterArgs)
		if err != nil {
			return nil, fmt.Errorf("map filter: %w", err)
		}
		result = append(result, transformed)
	}

	return result, nil
}

func getAttr(item any, attrName string) any {
	if item == nil {
		return nil
	}

	v := reflect.ValueOf(item)

	// Handle maps
	if v.Kind() == reflect.Map {
		key := reflect.ValueOf(attrName)
		value := v.MapIndex(key)
		if value.IsValid() {
			return value.Interface()
		}
		return nil
	}

	// Handle structs
	if v.Kind() == reflect.Struct {
		field := v.FieldByName(attrName)
		if field.IsValid() {
			return field.Interface()
		}
		return nil
	}

	return nil
}

func filterFormat(value any, args []any) (any, error) {
	format := toString(value)

	// Simple printf-style formatting
	// Convert args to interface slice for fmt.Sprintf
	return fmt.Sprintf(format, args...), nil
}

func filterCenter(value any, args []any) (any, error) {
	s := toString(value)

	width := 80
	if len(args) > 0 {
		if w, ok := args[0].(int64); ok {
			width = int(w)
		} else if w, ok := args[0].(int); ok {
			width = w
		}
	}

	length := len(s)
	if length >= width {
		return s, nil
	}

	padding := width - length
	leftPad := padding / 2
	rightPad := padding - leftPad

	var result strings.Builder
	result.Grow(width)
	for range leftPad {
		result.WriteByte(' ')
	}
	result.WriteString(s)
	for range rightPad {
		result.WriteByte(' ')
	}

	return result.String(), nil
}

func filterIndent(value any, args []any) (any, error) {
	s := toString(value)

	width := 4
	first := false
	blank := false

	// Parse arguments
	if len(args) > 0 {
		if w, ok := args[0].(int64); ok {
			width = int(w)
		} else if w, ok := args[0].(int); ok {
			width = w
		}
	}
	if len(args) > 1 {
		if f, ok := args[1].(bool); ok {
			first = f
		}
	}
	if len(args) > 2 {
		if b, ok := args[2].(bool); ok {
			blank = b
		}
	}

	if width < 0 {
		width = 0
	}
	indentation := strings.Repeat(" ", width)
	lines := strings.Split(s, "\n")
	var result strings.Builder

	for i, line := range lines {
		if i > 0 {
			result.WriteByte('\n')
		}

		// Skip indentation for first line unless 'first' is true
		if i == 0 && !first {
			result.WriteString(line)
			continue
		}

		// Skip indentation for blank lines unless 'blank' is true
		if len(strings.TrimSpace(line)) == 0 && !blank {
			result.WriteString(line)
			continue
		}

		result.WriteString(indentation)
		result.WriteString(line)
	}

	return result.String(), nil
}

func filterWordcount(value any, _ []any) (any, error) {
	s := toString(value)

	// Count words by splitting on whitespace
	words := strings.Fields(s)
	return int64(len(words)), nil
}

func filterStriptags(value any, _ []any) (any, error) {
	s := toString(value)

	// Simple tag removal - removes content between < and >
	var result strings.Builder
	inTag := false

	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}

	// Collapse adjacent whitespace
	text := result.String()
	words := strings.Fields(text)
	return strings.Join(words, " "), nil
}

func filterTruncate(value any, args []any) (any, error) {
	s := toString(value)

	length := 255
	killwords := false
	end := "..."
	leeway := 5

	// Parse arguments
	if len(args) > 0 {
		if l, ok := args[0].(int64); ok {
			length = int(l)
		} else if l, ok := args[0].(int); ok {
			length = l
		}
	}
	if len(args) > 1 {
		if kw, ok := args[1].(bool); ok {
			killwords = kw
		}
	}
	if len(args) > 2 {
		if e, ok := args[2].(string); ok {
			end = e
		}
	}
	if len(args) > 3 {
		if lw, ok := args[3].(int64); ok {
			leeway = int(lw)
		} else if lw, ok := args[3].(int); ok {
			leeway = lw
		}
	}

	// Check if truncation is needed
	if len(s) <= length+leeway {
		return s, nil
	}

	// Truncate
	if killwords {
		// Cut at exact length
		if length <= len(end) {
			return end, nil
		}
		cut := min(length-len(end), len(s))
		return s[:cut] + end, nil
	}

	// Find last space before length
	truncateAt := length - len(end)
	if truncateAt <= 0 {
		return end, nil
	}
	if truncateAt > len(s) {
		truncateAt = len(s)
	}

	// Find the last space before truncateAt
	lastSpace := strings.LastIndex(s[:truncateAt], " ")
	if lastSpace > 0 {
		return s[:lastSpace] + end, nil
	}

	// No space found, just cut
	return s[:truncateAt] + end, nil
}

func filterWordwrap(value any, args []any) (any, error) {
	s := toString(value)

	width := 79
	breakLongWords := true
	wrapstring := "\n"

	// Parse arguments
	if len(args) > 0 {
		if w, ok := args[0].(int64); ok {
			width = int(w)
		} else if w, ok := args[0].(int); ok {
			width = w
		}
	}
	if len(args) > 1 {
		if blw, ok := args[1].(bool); ok {
			breakLongWords = blw
		}
	}
	if len(args) > 2 {
		if ws, ok := args[2].(string); ok {
			wrapstring = ws
		}
	}

	// A width below 1 would make the long-word break loop slice negatively or
	// never advance; clamp to a minimum of 1.
	if width < 1 {
		width = 1
	}

	// Split into paragraphs (preserve existing newlines)
	paragraphs := strings.Split(s, "\n")
	wrappedParagraphs := make([]string, 0, len(paragraphs))

	for _, paragraph := range paragraphs {
		if len(paragraph) == 0 {
			wrappedParagraphs = append(wrappedParagraphs, "")
			continue
		}

		words := strings.Fields(paragraph)
		if len(words) == 0 {
			wrappedParagraphs = append(wrappedParagraphs, "")
			continue
		}

		var lines []string
		var currentLine strings.Builder
		currentLength := 0

		for _, word := range words {
			wordLen := len(word)

			// Handle long words
			if wordLen > width && breakLongWords {
				// Flush current line if not empty
				if currentLength > 0 {
					lines = append(lines, currentLine.String())
					currentLine.Reset()
					currentLength = 0
				}

				// Break the long word
				for len(word) > width {
					lines = append(lines, word[:width])
					word = word[width:]
				}
				if len(word) > 0 {
					currentLine.WriteString(word)
					currentLength = len(word)
				}
				continue
			}

			// Add word to current line or start new line
			switch {
			case currentLength == 0:
				currentLine.WriteString(word)
				currentLength = wordLen
			case currentLength+1+wordLen <= width:
				currentLine.WriteByte(' ')
				currentLine.WriteString(word)
				currentLength += 1 + wordLen
			default:
				lines = append(lines, currentLine.String())
				currentLine.Reset()
				currentLine.WriteString(word)
				currentLength = wordLen
			}
		}

		// Add remaining line
		if currentLength > 0 {
			lines = append(lines, currentLine.String())
		}

		wrappedParagraphs = append(wrappedParagraphs, strings.Join(lines, wrapstring))
	}

	return strings.Join(wrappedParagraphs, "\n"), nil
}

func filterSort(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("sort filter: expected array or slice, got %T", value)
	}

	// Convert to slice
	length := v.Len()
	result := make([]any, length)
	for i := range length {
		result[i] = v.Index(i).Interface()
	}

	// Parse arguments
	reverse := false
	caseSensitive := false
	var attribute string

	if len(args) > 0 {
		if r, ok := args[0].(bool); ok {
			reverse = r
		}
	}
	if len(args) > 1 {
		if cs, ok := args[1].(bool); ok {
			caseSensitive = cs
		}
	}
	if len(args) > 2 {
		if attr, ok := args[2].(string); ok {
			attribute = attr
		}
	}

	// Sort
	sort.SliceStable(result, func(i, j int) bool {
		var a, b any

		if attribute != "" {
			a = getAttr(result[i], attribute)
			b = getAttr(result[j], attribute)
		} else {
			a = result[i]
			b = result[j]
		}

		less := compareValues(a, b, caseSensitive)
		if reverse {
			return !less
		}
		return less
	})

	return result, nil
}

func compareValues(a, b any, caseSensitive bool) bool {
	// Handle nil values
	if a == nil {
		return true
	}
	if b == nil {
		return false
	}

	// String comparison
	if sa, ok := a.(string); ok {
		if sb, ok := b.(string); ok {
			if !caseSensitive {
				sa = strings.ToLower(sa)
				sb = strings.ToLower(sb)
			}
			return sa < sb
		}
	}

	// Numeric comparison
	na := toFloat64(a)
	nb := toFloat64(b)
	if na != nil && nb != nil {
		return *na < *nb
	}

	// Default: try string comparison
	return fmt.Sprint(a) < fmt.Sprint(b)
}

func toFloat64(v any) *float64 {
	switch val := v.(type) {
	case int:
		f := float64(val)
		return &f
	case int64:
		f := float64(val)
		return &f
	case float64:
		return &val
	case float32:
		f := float64(val)
		return &f
	}
	return nil
}

func filterUnique(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("unique filter: expected array or slice, got %T", value)
	}

	caseSensitive := false
	if len(args) > 0 {
		if cs, ok := args[0].(bool); ok {
			caseSensitive = cs
		}
	}

	seen := make(map[string]bool)
	var result []any

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()

		// Create key for uniqueness check
		var key string
		if s, ok := item.(string); ok && !caseSensitive {
			key = strings.ToLower(s)
		} else {
			key = fmt.Sprint(item)
		}

		if !seen[key] {
			seen[key] = true
			result = append(result, item)
		}
	}

	return result, nil
}

func filterSlice(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("slice filter: expected array or slice, got %T", value)
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("slice filter: requires number of slices argument")
	}

	var slices int
	switch s := args[0].(type) {
	case int64:
		slices = int(s)
	case int:
		slices = s
	default:
		return nil, fmt.Errorf("slice filter: slices argument must be an integer")
	}

	if slices <= 0 {
		return nil, fmt.Errorf("slice filter: slices must be positive")
	}

	var fillWith any
	if len(args) > 1 {
		fillWith = args[1]
	}

	// Convert to slice
	length := v.Len()
	items := make([]any, length)
	for i := range length {
		items[i] = v.Index(i).Interface()
	}

	// Calculate items per slice
	itemsPerSlice := length / slices
	extraItems := length % slices

	result := make([]any, 0, slices)
	start := 0

	for i := 0; i < slices; i++ {
		// Add extra item to first few slices
		sliceSize := itemsPerSlice
		if i < extraItems {
			sliceSize++
		}

		end := min(start+sliceSize, length)

		slice := make([]any, sliceSize)
		copy(slice, items[start:end])

		// Fill if needed
		if fillWith != nil {
			for j := end - start; j < sliceSize; j++ {
				slice[j] = fillWith
			}
		}

		result = append(result, slice)
		start = end
	}

	return result, nil
}

func filterBatch(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("batch filter: expected array or slice, got %T", value)
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("batch filter: requires linecount argument")
	}

	var linecount int
	switch lc := args[0].(type) {
	case int64:
		linecount = int(lc)
	case int:
		linecount = lc
	default:
		return nil, fmt.Errorf("batch filter: linecount argument must be an integer")
	}

	if linecount <= 0 {
		return nil, fmt.Errorf("batch filter: linecount must be positive")
	}

	var fillWith any
	if len(args) > 1 {
		fillWith = args[1]
	}

	length := v.Len()
	result := make([]any, 0)

	for i := 0; i < length; i += linecount {
		end := i + linecount
		needsFilling := false

		if end > length {
			needsFilling = fillWith != nil
			end = length
		}

		batch := make([]any, 0, linecount)
		for j := i; j < end; j++ {
			batch = append(batch, v.Index(j).Interface())
		}

		// Fill the last batch if needed
		if needsFilling {
			for len(batch) < linecount {
				batch = append(batch, fillWith)
			}
		}

		result = append(result, batch)
	}

	return result, nil
}

func filterSum(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("sum filter: expected array or slice, got %T", value)
	}

	var attribute string
	start := int64(0)

	// Parse arguments: attribute and start can be in any order
	for _, arg := range args {
		if s, ok := arg.(string); ok {
			attribute = s
		} else if i, ok := arg.(int64); ok {
			start = i
		} else if i, ok := arg.(int); ok {
			start = int64(i)
		}
	}

	sum := float64(start)

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()

		var val any
		if attribute != "" {
			val = getAttr(item, attribute)
		} else {
			val = item
		}

		// Convert to number
		switch n := val.(type) {
		case int:
			sum += float64(n)
		case int64:
			sum += float64(n)
		case float64:
			sum += n
		case float32:
			sum += float64(n)
		default:
			// Skip non-numeric values
		}
	}

	// Return int64 if it's a whole number, otherwise float64
	if sum == float64(int64(sum)) {
		return int64(sum), nil
	}
	return sum, nil
}

func filterMin(value any, args []any) (any, error) {
	return filterMinMax(value, args, false)
}

func filterMax(value any, args []any) (any, error) {
	return filterMinMax(value, args, true)
}

func filterMinMax(value any, args []any, findMax bool) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		name := "min"
		if findMax {
			name = "max"
		}
		return nil, fmt.Errorf("%s filter: expected array or slice, got %T", name, value)
	}

	if v.Len() == 0 {
		return nil, nil
	}

	caseSensitive := false
	var attribute string

	// Parse arguments
	for _, arg := range args {
		if b, ok := arg.(bool); ok {
			caseSensitive = b
		} else if s, ok := arg.(string); ok {
			attribute = s
		}
	}

	var bestVal any
	bestIdx := -1

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()

		var val any
		if attribute != "" {
			val = getAttr(item, attribute)
		} else {
			val = item
		}

		if bestIdx == -1 {
			bestVal = val
			bestIdx = i
			continue
		}

		// For min, replace when val < bestVal; for max, replace when bestVal < val.
		better := compareValues(val, bestVal, caseSensitive)
		if findMax {
			better = compareValues(bestVal, val, caseSensitive)
		}
		if better {
			bestVal = val
			bestIdx = i
		}
	}

	// Return the original item, not just the attribute value
	if attribute != "" {
		return v.Index(bestIdx).Interface(), nil
	}
	return bestVal, nil
}

func filterGroupby(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("groupby filter: expected array or slice, got %T", value)
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("groupby filter: requires attribute argument")
	}

	attribute, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("groupby filter: attribute must be a string")
	}

	// Group items by attribute value
	groups := make(map[string][]any)
	var keys []string // Preserve order

	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		attrVal := getAttr(item, attribute)

		// Convert attribute value to string for grouping
		key := fmt.Sprint(attrVal)

		if _, exists := groups[key]; !exists {
			keys = append(keys, key)
			groups[key] = make([]any, 0)
		}
		groups[key] = append(groups[key], item)
	}

	// Create result as list of maps with grouper and list
	result := make([]any, 0, len(keys))
	for _, key := range keys {
		result = append(result, map[string]any{
			"grouper": key,
			"list":    groups[key],
		})
	}

	return result, nil
}

func filterDictsort(value any, args []any) (any, error) {
	m, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("dictsort filter: expected map, got %T", value)
	}

	caseSensitive := false
	by := "key"
	reverse := false

	// Parse arguments
	for i, arg := range args {
		switch i {
		case 0:
			if b, ok := arg.(bool); ok {
				caseSensitive = b
			}
		case 1:
			if s, ok := arg.(string); ok {
				by = s
			}
		case 2:
			if b, ok := arg.(bool); ok {
				reverse = b
			}
		}
	}

	// Convert map to slice of key-value pairs
	type pair struct {
		key   string
		value any
	}
	pairs := make([]pair, 0, len(m))
	for k, v := range m {
		pairs = append(pairs, pair{key: k, value: v})
	}

	// Sort the pairs
	sort.Slice(pairs, func(i, j int) bool {
		var less bool
		if by == "value" {
			less = compareValues(pairs[i].value, pairs[j].value, caseSensitive)
		} else {
			// Sort by key
			key1, key2 := pairs[i].key, pairs[j].key
			if !caseSensitive {
				key1 = strings.ToLower(key1)
				key2 = strings.ToLower(key2)
			}
			less = key1 < key2
		}
		if reverse {
			return !less
		}
		return less
	})

	// Convert back to list of [key, value] pairs
	result := make([]any, len(pairs))
	for i, p := range pairs {
		result[i] = []any{p.key, p.value}
	}

	return result, nil
}

func filterItems(value any, _ []any) (any, error) {
	if isNil(value) {
		return []any{}, nil
	}

	m, ok := value.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("items filter: expected map, got %T", value)
	}

	// Convert map to list of [key, value] pairs
	result := make([]any, 0, len(m))
	for k, v := range m {
		result = append(result, []any{k, v})
	}

	return result, nil
}

func filterAttr(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("attr filter: requires attribute name argument")
	}

	attrName, ok := args[0].(string)
	if !ok {
		return nil, fmt.Errorf("attr filter: attribute name must be a string")
	}

	// Use getAttr which returns nil if not found (undefined behavior)
	return getAttr(value, attrName), nil
}

func filterToJSON(value any, args []any) (any, error) {
	var indent *int
	if len(args) > 0 {
		if i, ok := args[0].(int64); ok {
			intVal := int(i)
			indent = &intVal
		} else if i, ok := args[0].(int); ok {
			indent = &i
		}
	}

	var jsonBytes []byte
	var err error

	if indent != nil && *indent > 0 {
		jsonBytes, err = json.MarshalIndent(value, "", strings.Repeat(" ", *indent))
	} else {
		jsonBytes, err = json.Marshal(value)
	}

	if err != nil {
		return nil, fmt.Errorf("tojson filter: %w", err)
	}

	return string(jsonBytes), nil
}
