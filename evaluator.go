package gojinja2

import (
	"fmt"
	"maps"
	"reflect"
	"strings"
)

type Evaluator struct {
	context    map[string]interface{}
	loader     TemplateLoader
	filters    map[string]FilterFunc
	tests      map[string]TestFunc
	autoEscape bool
	// ownFilters/ownTests track whether filters/tests are a private copy
	// (true) or the shared global default (false), enabling copy-on-write.
	ownFilters bool
	ownTests   bool
}

func NewEvaluator(loader TemplateLoader) *Evaluator {
	// context is left nil here; it is set by SetContext or lazily created by
	// evalSet/evalFor. Reads of a nil map return the zero value, so callers that
	// never assign a variable avoid an allocation entirely.
	return &Evaluator{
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
	// Copy-on-write: NewEvaluator shares the global builtinFilters map, so clone
	// it before the first custom filter to avoid mutating the shared default.
	if e.filters == nil || !e.ownFilters {
		e.filters = maps.Clone(e.filters)
		if e.filters == nil {
			e.filters = make(map[string]FilterFunc)
		}
		e.ownFilters = true
	}
	e.filters[name] = fn
}

func (e *Evaluator) AddTest(name string, fn TestFunc) {
	if e.tests == nil || !e.ownTests {
		e.tests = maps.Clone(e.tests)
		if e.tests == nil {
			e.tests = make(map[string]TestFunc)
		}
		e.ownTests = true
	}
	e.tests[name] = fn
}

func (e *Evaluator) Eval(template *ASTTemplate) (string, error) {
	var buf strings.Builder
	buf.Grow(256)
	if err := e.evalNodes(&buf, template.Nodes); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// evalNodes writes the rendered output of each statement directly into buf,
// avoiding the per-node and per-block intermediate string allocations that a
// string-returning design would incur.
func (e *Evaluator) evalNodes(buf *strings.Builder, nodes []Statement) error {
	for _, node := range nodes {
		if err := e.writeStatement(buf, node); err != nil {
			return err
		}
	}
	return nil
}

func (e *Evaluator) writeStatement(buf *strings.Builder, stmt Statement) error {
	switch node := stmt.(type) {
	case *TextNode:
		buf.WriteString(node.Text)
		return nil

	case *VariableNode:
		value, err := e.evalExpression(node.Expression)
		if err != nil {
			return err
		}
		buf.WriteString(e.stringify(value))
		return nil

	case *ForNode:
		return e.evalFor(buf, node)

	case *IfNode:
		return e.evalIf(buf, node)

	case *SetNode:
		return e.evalSet(node)

	case *IncludeNode:
		return e.evalInclude(buf, node)

	default:
		return fmt.Errorf("unknown statement type: %T", stmt)
	}
}

func (e *Evaluator) evalFor(buf *strings.Builder, node *ForNode) error {
	iterable, err := e.evalExpression(node.Iterable)
	if err != nil {
		return err
	}

	v := reflect.ValueOf(iterable)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array && v.Kind() != reflect.Map {
		return fmt.Errorf("for loop requires iterable, got %T", iterable)
	}

	if e.context == nil {
		e.context = make(map[string]interface{})
	}

	// Save old values for all variables so the loop variables can be restored.
	oldValues := make([]interface{}, len(node.Variables))
	hadValue := make([]bool, len(node.Variables))
	for i, varName := range node.Variables {
		oldValues[i], hadValue[i] = e.context[varName]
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
				return err
			}
			if err := e.evalNodes(buf, node.Body); err != nil {
				return err
			}
		}
	} else {
		for i := 0; i < v.Len(); i++ {
			if err := unpackValue(v.Index(i).Interface()); err != nil {
				return err
			}
			if err := e.evalNodes(buf, node.Body); err != nil {
				return err
			}
		}
	}

	// Restore old values
	for i, varName := range node.Variables {
		if hadValue[i] {
			e.context[varName] = oldValues[i]
		} else {
			delete(e.context, varName)
		}
	}

	return nil
}

func (e *Evaluator) evalIf(buf *strings.Builder, node *IfNode) error {
	condition, err := e.evalExpression(node.Condition)
	if err != nil {
		return err
	}

	if e.isTruthy(condition) {
		return e.evalNodes(buf, node.Body)
	}

	for _, elifBranch := range node.ElifBranch {
		elifCondition, err := e.evalExpression(elifBranch.Condition)
		if err != nil {
			return err
		}
		if e.isTruthy(elifCondition) {
			return e.evalNodes(buf, elifBranch.Body)
		}
	}

	if len(node.ElseBody) > 0 {
		return e.evalNodes(buf, node.ElseBody)
	}

	return nil
}

func (e *Evaluator) evalSet(node *SetNode) error {
	value, err := e.evalExpression(node.Value)
	if err != nil {
		return err
	}
	if e.context == nil {
		e.context = make(map[string]interface{})
	}
	e.context[node.Variable] = value
	return nil
}

func (e *Evaluator) evalInclude(buf *strings.Builder, node *IncludeNode) error {
	if e.loader == nil {
		return fmt.Errorf("no template loader configured")
	}

	templateName, err := e.evalExpression(node.Template)
	if err != nil {
		return err
	}

	name, ok := templateName.(string)
	if !ok {
		return fmt.Errorf("include requires string template name")
	}

	source, err := e.loader.Load(name)
	if err != nil {
		return fmt.Errorf("failed to load template %s: %w", name, err)
	}

	lex := NewLexer(source)
	tokens, err := lex.Tokenize()
	if err != nil {
		return fmt.Errorf("lexer error in included template %s: %w", name, err)
	}

	p := NewParser(tokens)
	ast, err := p.Parse()
	if err != nil {
		return fmt.Errorf("parser error in included template %s: %w", name, err)
	}

	if err := e.evalNodes(buf, ast.Nodes); err != nil {
		return fmt.Errorf("evaluation error in included template %s: %w", name, err)
	}

	return nil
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

	// Fast path for the common map type: avoids reflection entirely.
	if m, ok := obj.(map[string]interface{}); ok {
		return m[node.Attribute], nil
	}

	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Map {
		return mapIndex(v, node.Attribute), nil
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

	// Fast paths for the common concrete types: avoid reflection.
	switch o := obj.(type) {
	case map[string]interface{}:
		if key, ok := index.(string); ok {
			return o[key], nil
		}
	case []interface{}:
		idx, ok := toIndex(index)
		if !ok {
			return nil, fmt.Errorf("index must be integer")
		}
		if idx < 0 || idx >= len(o) {
			return nil, fmt.Errorf("index out of range")
		}
		return o[idx], nil
	}

	v := reflect.ValueOf(obj)

	switch v.Kind() {
	case reflect.Map:
		return mapIndex(v, index), nil

	case reflect.Slice, reflect.Array:
		idx, ok := toIndex(index)
		if !ok {
			return nil, fmt.Errorf("index must be integer")
		}
		if idx < 0 || idx >= v.Len() {
			return nil, fmt.Errorf("index out of range")
		}
		return v.Index(idx).Interface(), nil

	default:
		return nil, fmt.Errorf("cannot index type %T", obj)
	}
}

// toIndex converts a template index value (int or int64) to an int.
func toIndex(index interface{}) (int, bool) {
	switch i := index.(type) {
	case int64:
		return int(i), true
	case int:
		return i, true
	default:
		return 0, false
	}
}

// mapIndex looks up key in the reflected map v, returning nil if the key is
// absent or its type is not assignable to the map's key type. Guarding the key
// type avoids a panic from reflect.Value.MapIndex on a type mismatch.
func mapIndex(v reflect.Value, key interface{}) interface{} {
	k := reflect.ValueOf(key)
	if !k.IsValid() || !k.Type().AssignableTo(v.Type().Key()) {
		return nil
	}
	value := v.MapIndex(k)
	if value.IsValid() {
		return value.Interface()
	}
	return nil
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

	args, err := e.evalArgs(node.Arguments)
	if err != nil {
		return nil, err
	}

	return filterFn(value, args)
}

// emptyArgs is shared by filter/test calls that have no arguments, avoiding a
// per-call allocation of a zero-length slice on the hot path.
var emptyArgs = []interface{}{}

func (e *Evaluator) evalArgs(arguments []Expression) ([]interface{}, error) {
	if len(arguments) == 0 {
		return emptyArgs, nil
	}
	args := make([]interface{}, len(arguments))
	for i, arg := range arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		args[i] = argValue
	}
	return args, nil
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

	args, err := e.evalArgs(node.Arguments)
	if err != nil {
		return nil, err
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
		k := reflect.ValueOf(item)
		if !k.IsValid() || !k.Type().AssignableTo(v.Type().Key()) {
			return false
		}
		return v.MapIndex(k).IsValid()
	case reflect.String:
		if s, ok := item.(string); ok {
			return strings.Contains(v.String(), s)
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
	return toString(value)
}
