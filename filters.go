package gojinja2

import (
	"cmp"
	"encoding/json"
	"fmt"
	"html"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type FilterFunc func(value any, args []any) (any, error)

var builtinFilters = newFilterRegistry(builtinTests)

func newFilterRegistry(tests map[string]TestFunc) map[string]FilterFunc {
	filters := map[string]FilterFunc{
		"d":           filterDefault,
		"count":       filterLength,
		"e":           filterEscape,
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
		"select":      selectionFilter("select", tests),
		"reject":      selectionFilter("reject", tests),
		"selectattr":  selectionFilter("selectattr", tests),
		"rejectattr":  selectionFilter("rejectattr", tests),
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
	filters["map"] = func(value any, args []any) (any, error) {
		return mapSequence(value, args, filters)
	}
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
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToTitle(r)) + strings.ToLower(s[n:]), nil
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
		return int64(utf8.RuneCountInString(v.String())), nil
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
	useEmpty := true
	if len(args) > 1 {
		useEmpty, _ = args[1].(bool)
	}
	if isNil(value) || useEmpty && isEmpty(value) {
		return args[0], nil
	}
	return value, nil
}

func sequenceValue(value any) reflect.Value {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
		return reflect.ValueOf(strings.Split(v.String(), ""))
	}
	return v
}

func filterJoin(value any, args []any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("join filter requires a separator argument")
	}
	sep := toString(args[0])

	v := sequenceValue(value)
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
	if v.Kind() == reflect.String {
		chars := []rune(v.String())
		slices.Reverse(chars)
		return string(chars), nil
	}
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
	v := sequenceValue(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("first filter: expected array or slice, got %T", value)
	}
	if v.Len() == 0 {
		return nil, nil
	}
	return v.Index(0).Interface(), nil
}

func filterLast(value any, _ []any) (any, error) {
	v := sequenceValue(value)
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
	case float32:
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
	case float32:
		return filterInt(float64(v), nil)
	case float64:
		if !(v >= -1<<63 && v < 1<<63) {
			return nil, fmt.Errorf("int filter: %v is outside the integer range", v)
		}
		return int64(v), nil
	case string:
		text := strings.TrimSpace(v)
		n, err := strconv.ParseInt(text, 10, 64)
		if err == nil || !strings.ContainsAny(text, ".eE") {
			return n, err
		}
		f, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, err
		}
		return filterInt(f, nil)
	case int:
		return int64(v), nil
	default:
		return nil, fmt.Errorf("int filter: cannot convert %T to int", value)
	}
}

func filterFloat(value any, _ []any) (any, error) {
	switch v := value.(type) {
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case string:
		return strconv.ParseFloat(strings.TrimSpace(v), 64)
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
		result := make([]any, 0, utf8.RuneCountInString(s))
		for _, c := range s {
			result = append(result, string(c))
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

func selectionFilter(name string, tests map[string]TestFunc) FilterFunc {
	byAttr := strings.HasSuffix(name, "attr")
	reject := strings.HasPrefix(name, "reject")
	return func(value any, args []any) (any, error) {
		var attr string
		if len(args) == 0 {
			return nil, fmt.Errorf("%s filter requires an argument", name)
		}
		if byAttr {
			var ok bool
			attr, ok = args[0].(string)
			if !ok {
				return nil, fmt.Errorf("%s filter: attribute must be a string", name)
			}
			args = args[1:]
		}
		var test TestFunc
		if len(args) > 0 {
			testName, ok := args[0].(string)
			if !ok || tests[testName] == nil {
				return nil, fmt.Errorf("%s filter: unknown test %v", name, args[0])
			}
			test = tests[testName]
			args = args[1:]
		}
		v := sequenceValue(value)
		if v.Kind() != reflect.Array && v.Kind() != reflect.Slice {
			return nil, fmt.Errorf("%s filter: expected array or slice, got %T", name, value)
		}
		var result []any
		for i := 0; i < v.Len(); i++ {
			item := v.Index(i).Interface()
			subject := item
			if byAttr {
				subject = getAttr(item, attr)
			}
			keep := !isEmpty(subject)
			if test != nil {
				var err error
				keep, err = test(subject, args)
				if err != nil {
					return nil, fmt.Errorf("%s filter: %w", name, err)
				}
			}
			if keep != reject {
				result = append(result, item)
			}
		}
		return result, nil
	}
}

func mapSequence(value any, args []any, filters map[string]FilterFunc) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("map filter requires at least one argument")
	}

	v := sequenceValue(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("map filter: expected array or slice, got %T", value)
	}

	var result []any

	// Attribute extraction uses positional arguments: map('attribute', 'username').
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

	filter := filters[filterName]
	if filter == nil {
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
	if m, ok := item.(map[string]any); ok {
		return m[attrName]
	}
	v := reflect.ValueOf(item)
	for v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.Map:
		return mapIndex(v, attrName)
	case reflect.Struct:
		f, ok := v.Type().FieldByName(attrName)
		if ok && f.IsExported() {
			field, err := v.FieldByIndexErr(f.Index)
			if err == nil && field.CanInterface() {
				return field.Interface()
			}
		}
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

	length := utf8.RuneCountInString(s)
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
		if r == '>' && inTag {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}

	// Collapse adjacent whitespace
	text := html.UnescapeString(result.String())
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

	chars := []rune(s)
	if length >= len(chars) || length >= 0 && leeway >= len(chars)-length {
		return s, nil
	}
	suffixLength := utf8.RuneCountInString(end)
	if length <= suffixLength {
		return end, nil
	}
	prefix := string(chars[:length-suffixLength])
	if !killwords {
		if pos := strings.LastIndexByte(prefix, ' '); pos > 0 {
			prefix = prefix[:pos]
		}
	}
	return prefix + end, nil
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
			wordLen := utf8.RuneCountInString(word)

			// Handle long words
			if wordLen > width && breakLongWords {
				// Flush current line if not empty
				if currentLength > 0 {
					lines = append(lines, currentLine.String())
					currentLine.Reset()
					currentLength = 0
				}

				// Break the long word
				chars := []rune(word)
				for len(chars) > width {
					lines = append(lines, string(chars[:width]))
					chars = chars[width:]
				}
				word = string(chars)
				if len(word) > 0 {
					currentLine.WriteString(word)
					currentLength = len(chars)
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
	v := sequenceValue(value)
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

		if reverse {
			a, b = b, a
		}
		return compareValues(a, b, caseSensitive)
	})

	return result, nil
}

func compareValues(a, b any, caseSensitive bool) bool {
	// Handle nil values
	if a == nil {
		return b != nil
	}
	if b == nil {
		return false
	}

	// Keep categories ordered even when a sequence contains mixed types.
	sa, aString := a.(string)
	sb, bString := b.(string)
	if aString || bString {
		if aString != bString {
			return aString
		}
		if !caseSensitive {
			sa, sb = strings.ToLower(sa), strings.ToLower(sb)
		}
		return sa < sb
	}
	if order, ok := compareNumbers(a, b); ok {
		return order < 0
	}
	x, y := toFloat64(a), toFloat64(b)
	if x != nil || y != nil {
		if x == nil || y == nil {
			return x != nil
		}
		// One operand is NaN. cmp orders it before ordinary numbers.
		return cmp.Less(*x, *y)
	}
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

// valueIndex preserves key types and first-seen order. Composite keys need a
// structural comparison because Go maps cannot use slices or maps as keys.
type valueIndex struct {
	comparable map[any]int
	composite  []indexedKey
}

type indexedKey struct {
	key   any
	index int
}

func (v *valueIndex) intern(key any, next int) int {
	if n, ok := integerValue(key); ok {
		key = n
	} else if f := toFloat64(key); f != nil {
		if *f >= -1<<63 && *f < 1<<63 && *f == float64(int64(*f)) {
			key = int64(*f)
		} else {
			key = *f
		}
	}
	if key == nil || reflect.ValueOf(key).Comparable() {
		if index, ok := v.comparable[key]; ok {
			return index
		}
		if v.comparable == nil {
			v.comparable = make(map[any]int)
		}
		v.comparable[key] = next
	} else {
		for _, entry := range v.composite {
			if reflect.DeepEqual(entry.key, key) {
				return entry.index
			}
		}
		v.composite = append(v.composite, indexedKey{key, next})
	}
	return next
}

func filterUnique(value any, args []any) (any, error) {
	v := sequenceValue(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("unique filter: expected array or slice, got %T", value)
	}

	caseSensitive := false
	if len(args) > 0 {
		if cs, ok := args[0].(bool); ok {
			caseSensitive = cs
		}
	}

	var seen valueIndex
	var result []any
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		key := item
		if text, ok := item.(string); ok && !caseSensitive {
			key = strings.ToLower(text)
		}
		if seen.intern(key, len(result)) == len(result) {
			result = append(result, item)
		}
	}

	return result, nil
}

func filterSlice(value any, args []any) (any, error) {
	v := sequenceValue(value)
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
		if fillWith != nil && i >= extraItems {
			slice = append(slice, fillWith)
		}

		result = append(result, slice)
		start = end
	}

	return result, nil
}

func filterBatch(value any, args []any) (any, error) {
	v := sequenceValue(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("batch filter: expected array or slice, got %T", value)
	}

	if len(args) == 0 {
		return nil, fmt.Errorf("batch filter: requires linecount argument")
	}

	linecount, ok := integerValue(args[0])
	if !ok {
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

	for i := 0; i < length; {
		size := int(min(linecount, int64(length-i)))
		end := i + size
		needsFilling := int64(size) < linecount && fillWith != nil

		batch := make([]any, 0, size)
		for j := i; j < end; j++ {
			batch = append(batch, v.Index(j).Interface())
		}

		// Fill the last batch if needed
		if needsFilling {
			if _, fits := toIndex(linecount); !fits {
				return nil, fmt.Errorf("batch filter: padded batch is too large")
			}
			for int64(len(batch)) < linecount {
				batch = append(batch, fillWith)
			}
		}

		result = append(result, batch)
		i = end
	}

	return result, nil
}

func filterSum(value any, args []any) (any, error) {
	v := reflect.ValueOf(value)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return nil, fmt.Errorf("sum filter: expected array or slice, got %T", value)
	}

	var attribute string
	var sum any = int64(0)
	for _, arg := range args {
		if attr, ok := arg.(string); ok {
			attribute = attr
		} else if toFloat64(arg) != nil {
			sum = arg
		}
	}
	for i := 0; i < v.Len(); i++ {
		val := v.Index(i).Interface()
		if attribute != "" {
			val = getAttr(val, attribute)
		}
		if toFloat64(val) == nil {
			continue
		}
		var err error
		sum, err = arithmetic("+", sum, val)
		if err != nil {
			return nil, err
		}
	}
	if i, ok := integerValue(sum); ok {
		return i, nil
	}
	f := *toFloat64(sum)
	if f >= -1<<63 && f < 1<<63 && f == float64(int64(f)) {
		return int64(f), nil
	}
	return f, nil
}

func filterMin(value any, args []any) (any, error) {
	return filterMinMax(value, args, false)
}

func filterMax(value any, args []any) (any, error) {
	return filterMinMax(value, args, true)
}

func filterMinMax(value any, args []any, findMax bool) (any, error) {
	v := sequenceValue(value)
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
	v := sequenceValue(value)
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

	var keys valueIndex
	type group struct {
		key   any
		items []any
	}
	var groups []group
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		key := getAttr(item, attribute)
		index := keys.intern(key, len(groups))
		if index == len(groups) {
			groups = append(groups, group{key: key})
		}
		groups[index].items = append(groups[index].items, item)
	}
	result := make([]any, len(groups))
	for i, g := range groups {
		result[i] = map[string]any{"grouper": g.key, "list": g.items}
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

	if by != "key" && by != "value" {
		return nil, fmt.Errorf("dictsort filter: expected 'key' or 'value', got %q", by)
	}
	sort.Slice(pairs, func(i, j int) bool {
		if reverse {
			i, j = j, i
		}
		var a, b any = pairs[i].key, pairs[j].key
		if by == "value" {
			a, b = pairs[i].value, pairs[j].value
		}
		if compareValues(a, b, caseSensitive) {
			return true
		}
		if compareValues(b, a, caseSensitive) {
			return false
		}
		return pairs[i].key < pairs[j].key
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
