package jinja2

import (
	"bytes"
	"fmt"
	"reflect"
)

type Evaluator struct {
	context    map[string]interface{}
	loader     TemplateLoader
	filters    map[string]FilterFunc
	tests      map[string]TestFunc
	autoEscape bool
}

func NewEvaluator(loader TemplateLoader) *Evaluator {
	return &Evaluator{
		context:    make(map[string]interface{}),
		loader:     loader,
		filters:    builtinFilters,
		tests:      builtinTests,
		autoEscape: false,
	}
}

func (e *Evaluator) SetContext(ctx map[string]interface{}) {
	e.context = ctx
}

func (e *Evaluator) AddFilter(name string, fn FilterFunc) {
	if e.filters == nil {
		e.filters = make(map[string]FilterFunc)
	}
	e.filters[name] = fn
}

func (e *Evaluator) AddTest(name string, fn TestFunc) {
	if e.tests == nil {
		e.tests = make(map[string]TestFunc)
	}
	e.tests[name] = fn
}

func (e *Evaluator) Eval(template *ASTTemplate) (string, error) {
	var buf bytes.Buffer
	for _, node := range template.Nodes {
		result, err := e.evalStatement(node)
		if err != nil {
			return "", err
		}
		buf.WriteString(result)
	}
	return buf.String(), nil
}

func (e *Evaluator) evalStatement(stmt Statement) (string, error) {
	switch node := stmt.(type) {
	case *TextNode:
		return node.Text, nil

	case *VariableNode:
		value, err := e.evalExpression(node.Expression)
		if err != nil {
			return "", err
		}
		return e.stringify(value), nil

	case *ForNode:
		return e.evalFor(node)

	case *IfNode:
		return e.evalIf(node)

	case *SetNode:
		return e.evalSet(node)

	case *IncludeNode:
		return e.evalInclude(node)

	default:
		return "", fmt.Errorf("unknown statement type: %T", stmt)
	}
}

func (e *Evaluator) evalFor(node *ForNode) (string, error) {
	iterable, err := e.evalExpression(node.Iterable)
	if err != nil {
		return "", err
	}

	v := reflect.ValueOf(iterable)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array && v.Kind() != reflect.Map {
		return "", fmt.Errorf("for loop requires iterable, got %T", iterable)
	}

	var buf bytes.Buffer
	if e.context == nil {
		e.context = make(map[string]interface{})
	}

	// Save old values for all variables
	oldValues := make(map[string]interface{})
	for _, varName := range node.Variables {
		if val, exists := e.context[varName]; exists {
			oldValues[varName] = val
		}
	}

	// Helper function to unpack value into variables
	unpackValue := func(value interface{}) error {
		if len(node.Variables) == 1 {
			// Single variable: assign directly
			e.context[node.Variables[0]] = value
			return nil
		}

		// Multiple variables: unpack tuple/array
		vVal := reflect.ValueOf(value)
		switch vVal.Kind() {
		case reflect.Slice, reflect.Array:
			if vVal.Len() != len(node.Variables) {
				return fmt.Errorf("cannot unpack %d values into %d variables", vVal.Len(), len(node.Variables))
			}
			for i, varName := range node.Variables {
				e.context[varName] = vVal.Index(i).Interface()
			}
		default:
			return fmt.Errorf("cannot unpack non-sequence type %T into %d variables", value, len(node.Variables))
		}
		return nil
	}

	if v.Kind() == reflect.Map {
		for _, key := range v.MapKeys() {
			if err := unpackValue(key.Interface()); err != nil {
				return "", err
			}
			for _, stmt := range node.Body {
				result, err := e.evalStatement(stmt)
				if err != nil {
					return "", err
				}
				buf.WriteString(result)
			}
		}
	} else {
		for i := 0; i < v.Len(); i++ {
			if err := unpackValue(v.Index(i).Interface()); err != nil {
				return "", err
			}
			for _, stmt := range node.Body {
				result, err := e.evalStatement(stmt)
				if err != nil {
					return "", err
				}
				buf.WriteString(result)
			}
		}
	}

	// Restore old values
	for _, varName := range node.Variables {
		if oldValue, exists := oldValues[varName]; exists {
			e.context[varName] = oldValue
		} else {
			delete(e.context, varName)
		}
	}

	return buf.String(), nil
}

func (e *Evaluator) evalIf(node *IfNode) (string, error) {
	condition, err := e.evalExpression(node.Condition)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if e.isTruthy(condition) {
		for _, stmt := range node.Body {
			result, err := e.evalStatement(stmt)
			if err != nil {
				return "", err
			}
			buf.WriteString(result)
		}
	} else {
		executed := false
		for _, elifBranch := range node.ElifBranch {
			elifCondition, err := e.evalExpression(elifBranch.Condition)
			if err != nil {
				return "", err
			}
			if e.isTruthy(elifCondition) {
				for _, stmt := range elifBranch.Body {
					result, err := e.evalStatement(stmt)
					if err != nil {
						return "", err
					}
					buf.WriteString(result)
				}
				executed = true
				break
			}
		}

		if !executed && len(node.ElseBody) > 0 {
			for _, stmt := range node.ElseBody {
				result, err := e.evalStatement(stmt)
				if err != nil {
					return "", err
				}
				buf.WriteString(result)
			}
		}
	}

	return buf.String(), nil
}

func (e *Evaluator) evalSet(node *SetNode) (string, error) {
	value, err := e.evalExpression(node.Value)
	if err != nil {
		return "", err
	}
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[node.Variable] = value
	return "", nil
}

func (e *Evaluator) evalInclude(node *IncludeNode) (string, error) {
	if e.loader == nil {
		return "", fmt.Errorf("no template loader configured")
	}

	templateName, err := e.evalExpression(node.Template)
	if err != nil {
		return "", err
	}

	name, ok := templateName.(string)
	if !ok {
		return "", fmt.Errorf("include requires string template name")
	}

	source, err := e.loader.Load(name)
	if err != nil {
		return "", fmt.Errorf("failed to load template %s: %w", name, err)
	}

	lex := NewLexer(source)
	tokens, err := lex.Tokenize()
	if err != nil {
		return "", fmt.Errorf("lexer error in included template %s: %w", name, err)
	}

	p := NewParser(tokens)
	ast, err := p.Parse()
	if err != nil {
		return "", fmt.Errorf("parser error in included template %s: %w", name, err)
	}

	result, err := e.Eval(ast)
	if err != nil {
		return "", fmt.Errorf("evaluation error in included template %s: %w", name, err)
	}

	return result, nil
}

func (e *Evaluator) evalExpression(expr Expression) (interface{}, error) {
	switch node := expr.(type) {
	case *LiteralExpr:
		return node.Value, nil

	case *IdentifierExpr:
		if value, ok := e.context[node.Name]; ok {
			return value, nil
		}
		return nil, nil

	case *BinaryExpr:
		return e.evalBinary(node)

	case *UnaryExpr:
		return e.evalUnary(node)

	case *AttributeExpr:
		return e.evalAttribute(node)

	case *IndexExpr:
		return e.evalIndex(node)

	case *FilterExpr:
		return e.evalFilter(node)

	case *TestExpr:
		return e.evalTest(node)

	case *CallExpr:
		return e.evalCall(node)

	default:
		return nil, fmt.Errorf("unknown expression type: %T", expr)
	}
}

func (e *Evaluator) evalBinary(node *BinaryExpr) (interface{}, error) {
	left, err := e.evalExpression(node.Left)
	if err != nil {
		return nil, err
	}

	right, err := e.evalExpression(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "+":
		return e.add(left, right)
	case "-":
		return e.subtract(left, right)
	case "*":
		return e.multiply(left, right)
	case "/":
		return e.divide(left, right)
	case "%":
		return e.modulo(left, right)
	case "==":
		return e.equal(left, right), nil
	case "!=":
		return !e.equal(left, right), nil
	case "<":
		return e.less(left, right), nil
	case "<=":
		return e.equal(left, right) || e.less(left, right), nil
	case ">":
		return e.less(right, left), nil
	case ">=":
		return e.equal(left, right) || e.less(right, left), nil
	case "and":
		return e.isTruthy(left) && e.isTruthy(right), nil
	case "or":
		return e.isTruthy(left) || e.isTruthy(right), nil
	case "in":
		return e.contains(right, left), nil
	default:
		return nil, fmt.Errorf("unknown operator: %s", node.Operator)
	}
}

func (e *Evaluator) evalUnary(node *UnaryExpr) (interface{}, error) {
	operand, err := e.evalExpression(node.Operand)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "not":
		return !e.isTruthy(operand), nil
	default:
		return nil, fmt.Errorf("unknown unary operator: %s", node.Operator)
	}
}

func (e *Evaluator) evalAttribute(node *AttributeExpr) (interface{}, error) {
	obj, err := e.evalExpression(node.Object)
	if err != nil {
		return nil, err
	}

	if obj == nil {
		return nil, nil
	}

	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Map {
		key := reflect.ValueOf(node.Attribute)
		value := v.MapIndex(key)
		if value.IsValid() {
			return value.Interface(), nil
		}
		return nil, nil
	}

	if v.Kind() == reflect.Struct {
		field := v.FieldByName(node.Attribute)
		if field.IsValid() {
			return field.Interface(), nil
		}
	}

	return nil, nil
}

func (e *Evaluator) evalIndex(node *IndexExpr) (interface{}, error) {
	obj, err := e.evalExpression(node.Object)
	if err != nil {
		return nil, err
	}

	index, err := e.evalExpression(node.Index)
	if err != nil {
		return nil, err
	}

	if obj == nil {
		return nil, nil
	}

	v := reflect.ValueOf(obj)

	switch v.Kind() {
	case reflect.Map:
		key := reflect.ValueOf(index)
		value := v.MapIndex(key)
		if value.IsValid() {
			return value.Interface(), nil
		}
		return nil, nil

	case reflect.Slice, reflect.Array:
		idx, ok := index.(int64)
		if !ok {
			if i, ok := index.(int); ok {
				idx = int64(i)
			} else {
				return nil, fmt.Errorf("index must be integer")
			}
		}
		if idx < 0 || idx >= int64(v.Len()) {
			return nil, fmt.Errorf("index out of range")
		}
		return v.Index(int(idx)).Interface(), nil

	default:
		return nil, fmt.Errorf("cannot index type %T", obj)
	}
}

func (e *Evaluator) evalFilter(node *FilterExpr) (interface{}, error) {
	value, err := e.evalExpression(node.Expression)
	if err != nil {
		return nil, err
	}

	filterFn, ok := e.filters[node.FilterName]
	if !ok {
		return nil, fmt.Errorf("unknown filter: %s", node.FilterName)
	}

	args := make([]interface{}, 0, len(node.Arguments))
	for _, arg := range node.Arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		args = append(args, argValue)
	}

	return filterFn(value, args)
}

func (e *Evaluator) evalTest(node *TestExpr) (interface{}, error) {
	value, err := e.evalExpression(node.Expression)
	if err != nil {
		return nil, err
	}

	testFn, ok := e.tests[node.TestName]
	if !ok {
		return nil, fmt.Errorf("unknown test: %s", node.TestName)
	}

	args := make([]interface{}, 0, len(node.Arguments))
	for _, arg := range node.Arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		args = append(args, argValue)
	}

	result, err := testFn(value, args)
	if err != nil {
		return nil, err
	}

	if node.Negated {
		return !result, nil
	}
	return result, nil
}

func (e *Evaluator) evalCall(node *CallExpr) (interface{}, error) {
	callee, err := e.evalExpression(node.Callee)
	if err != nil {
		return nil, err
	}

	fn := reflect.ValueOf(callee)
	if fn.Kind() != reflect.Func {
		return nil, fmt.Errorf("cannot call non-function")
	}

	args := make([]reflect.Value, 0, len(node.Arguments))
	for _, arg := range node.Arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		args = append(args, reflect.ValueOf(argValue))
	}

	results := fn.Call(args)
	if len(results) == 0 {
		return nil, nil
	}

	return results[0].Interface(), nil
}

func (e *Evaluator) add(left, right interface{}) (interface{}, error) {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			return l + r, nil
		}
		if r, ok := right.(int); ok {
			return l + int64(r), nil
		}
	case float64:
		if r, ok := right.(float64); ok {
			return l + r, nil
		}
	case string:
		if r, ok := right.(string); ok {
			return l + r, nil
		}
	case int:
		if r, ok := right.(int); ok {
			return l + r, nil
		}
		if r, ok := right.(int64); ok {
			return int64(l) + r, nil
		}
	}
	return nil, fmt.Errorf("cannot add %T and %T", left, right)
}

func (e *Evaluator) subtract(left, right interface{}) (interface{}, error) {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			return l - r, nil
		}
		if r, ok := right.(int); ok {
			return l - int64(r), nil
		}
	case float64:
		if r, ok := right.(float64); ok {
			return l - r, nil
		}
	case int:
		if r, ok := right.(int); ok {
			return l - r, nil
		}
		if r, ok := right.(int64); ok {
			return int64(l) - r, nil
		}
	}
	return nil, fmt.Errorf("cannot subtract %T and %T", left, right)
}

func (e *Evaluator) multiply(left, right interface{}) (interface{}, error) {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			return l * r, nil
		}
		if r, ok := right.(int); ok {
			return l * int64(r), nil
		}
	case float64:
		if r, ok := right.(float64); ok {
			return l * r, nil
		}
	case int:
		if r, ok := right.(int); ok {
			return l * r, nil
		}
		if r, ok := right.(int64); ok {
			return int64(l) * r, nil
		}
	}
	return nil, fmt.Errorf("cannot multiply %T and %T", left, right)
}

func (e *Evaluator) divide(left, right interface{}) (interface{}, error) {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			if r == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return l / r, nil
		}
		if r, ok := right.(int); ok {
			if r == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return l / int64(r), nil
		}
	case float64:
		if r, ok := right.(float64); ok {
			if r == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return l / r, nil
		}
	case int:
		if r, ok := right.(int); ok {
			if r == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return l / r, nil
		}
		if r, ok := right.(int64); ok {
			if r == 0 {
				return nil, fmt.Errorf("division by zero")
			}
			return int64(l) / r, nil
		}
	}
	return nil, fmt.Errorf("cannot divide %T and %T", left, right)
}

func (e *Evaluator) modulo(left, right interface{}) (interface{}, error) {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			if r == 0 {
				return nil, fmt.Errorf("modulo by zero")
			}
			return l % r, nil
		}
		if r, ok := right.(int); ok {
			if r == 0 {
				return nil, fmt.Errorf("modulo by zero")
			}
			return l % int64(r), nil
		}
	case int:
		if r, ok := right.(int); ok {
			if r == 0 {
				return nil, fmt.Errorf("modulo by zero")
			}
			return l % r, nil
		}
		if r, ok := right.(int64); ok {
			if r == 0 {
				return nil, fmt.Errorf("modulo by zero")
			}
			return int64(l) % r, nil
		}
	}
	return nil, fmt.Errorf("cannot modulo %T and %T", left, right)
}

func (e *Evaluator) equal(left, right interface{}) bool {
	return reflect.DeepEqual(left, right)
}

func (e *Evaluator) less(left, right interface{}) bool {
	switch l := left.(type) {
	case int64:
		if r, ok := right.(int64); ok {
			return l < r
		}
		if r, ok := right.(int); ok {
			return l < int64(r)
		}
	case float64:
		if r, ok := right.(float64); ok {
			return l < r
		}
	case string:
		if r, ok := right.(string); ok {
			return l < r
		}
	case int:
		if r, ok := right.(int); ok {
			return l < r
		}
		if r, ok := right.(int64); ok {
			return int64(l) < r
		}
	}
	return false
}

func (e *Evaluator) contains(container, item interface{}) bool {
	v := reflect.ValueOf(container)
	switch v.Kind() {
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if e.equal(v.Index(i).Interface(), item) {
				return true
			}
		}
	case reflect.Map:
		key := reflect.ValueOf(item)
		return v.MapIndex(key).IsValid()
	case reflect.String:
		if s, ok := item.(string); ok {
			return bytes.Contains([]byte(v.String()), []byte(s))
		}
	}
	return false
}

func (e *Evaluator) isTruthy(value interface{}) bool {
	if value == nil {
		return false
	}
	switch v := value.(type) {
	case bool:
		return v
	case int64:
		return v != 0
	case float64:
		return v != 0
	case string:
		return v != ""
	case int:
		return v != 0
	default:
		val := reflect.ValueOf(value)
		switch val.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map:
			return val.Len() > 0
		default:
			return true
		}
	}
}

func (e *Evaluator) stringify(value interface{}) string {
	if value == nil {
		return ""
	}
	s, _ := toString(value)
	return s
}
