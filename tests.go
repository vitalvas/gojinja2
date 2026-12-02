package gojinja2

import (
	"reflect"
	"unicode"
)

type TestFunc func(value any, args []any) (bool, error)

var builtinTests = map[string]TestFunc{
	"defined":     testDefined,
	"undefined":   testUndefined,
	"none":        testNone,
	"boolean":     testBoolean,
	"true":        testTrue,
	"false":       testFalse,
	"odd":         testOdd,
	"even":        testEven,
	"divisibleby": testDivisibleBy,
	"iterable":    testIterable,
	"number":      testNumber,
	"string":      testString,
	"mapping":     testMapping,
	"sequence":    testSequence,
	"upper":       testUpper,
	"lower":       testLower,
}

func testDefined(value any, _ []any) (bool, error) {
	return !isNil(value), nil
}

func testUndefined(value any, _ []any) (bool, error) {
	return isNil(value), nil
}

func testNone(value any, _ []any) (bool, error) {
	return isNil(value), nil
}

func testBoolean(value any, _ []any) (bool, error) {
	_, ok := value.(bool)
	return ok, nil
}

func testTrue(value any, _ []any) (bool, error) {
	v, ok := value.(bool)
	return ok && v, nil
}

func testFalse(value any, _ []any) (bool, error) {
	v, ok := value.(bool)
	return ok && !v, nil
}

func testOdd(value any, _ []any) (bool, error) {
	switch v := value.(type) {
	case int64:
		return v%2 != 0, nil
	case int:
		return v%2 != 0, nil
	case float64:
		// Check if it's a whole number
		if v != float64(int64(v)) {
			return false, nil
		}
		return int64(v)%2 != 0, nil
	case float32:
		// Check if it's a whole number
		if v != float32(int64(v)) {
			return false, nil
		}
		return int64(v)%2 != 0, nil
	default:
		return false, nil
	}
}

func testEven(value any, _ []any) (bool, error) {
	switch v := value.(type) {
	case int64:
		return v%2 == 0, nil
	case int:
		return v%2 == 0, nil
	case float64:
		// Check if it's a whole number
		if v != float64(int64(v)) {
			return false, nil
		}
		return int64(v)%2 == 0, nil
	case float32:
		// Check if it's a whole number
		if v != float32(int64(v)) {
			return false, nil
		}
		return int64(v)%2 == 0, nil
	default:
		return false, nil
	}
}

func testDivisibleBy(value any, args []any) (bool, error) {
	if len(args) == 0 {
		return false, nil
	}

	var num, divisor int64

	switch v := value.(type) {
	case int64:
		num = v
	case int:
		num = int64(v)
	case float64:
		// Check if it's a whole number
		if v != float64(int64(v)) {
			return false, nil
		}
		num = int64(v)
	case float32:
		// Check if it's a whole number
		if v != float32(int64(v)) {
			return false, nil
		}
		num = int64(v)
	default:
		return false, nil
	}

	switch v := args[0].(type) {
	case int64:
		divisor = v
	case int:
		divisor = int64(v)
	case float64:
		// Check if it's a whole number
		if v != float64(int64(v)) {
			return false, nil
		}
		divisor = int64(v)
	case float32:
		// Check if it's a whole number
		if v != float32(int64(v)) {
			return false, nil
		}
		divisor = int64(v)
	default:
		return false, nil
	}

	if divisor == 0 {
		return false, nil
	}

	return num%divisor == 0, nil
}

func testIterable(value any, _ []any) (bool, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Array, reflect.Slice, reflect.Map, reflect.String:
		return true, nil
	default:
		return false, nil
	}
}

func testNumber(value any, _ []any) (bool, error) {
	switch value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true, nil
	default:
		return false, nil
	}
}

func testString(value any, _ []any) (bool, error) {
	_, ok := value.(string)
	return ok, nil
}

func testMapping(value any, _ []any) (bool, error) {
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Map, nil
}

func testSequence(value any, _ []any) (bool, error) {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Array, reflect.Slice, reflect.String:
		return true, nil
	default:
		return false, nil
	}
}

func testUpper(value any, _ []any) (bool, error) {
	s, ok := value.(string)
	if !ok {
		return false, nil
	}
	if len(s) == 0 {
		return false, nil
	}
	hasLetter := false
	for _, r := range s {
		if unicode.IsLower(r) || unicode.IsTitle(r) {
			return false, nil
		}
		if unicode.IsUpper(r) {
			hasLetter = true
		}
	}
	return hasLetter, nil
}

func testLower(value any, _ []any) (bool, error) {
	s, ok := value.(string)
	if !ok {
		return false, nil
	}
	if len(s) == 0 {
		return false, nil
	}
	hasLetter := false
	for _, r := range s {
		if unicode.IsUpper(r) || unicode.IsTitle(r) {
			return false, nil
		}
		if unicode.IsLower(r) {
			hasLetter = true
		}
	}
	return hasLetter, nil
}
