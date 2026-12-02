package gojinja2

import (
	"cmp"
	"fmt"
	"maps"
	"math"
	"reflect"
	"strings"
)

type Evaluator struct {
	context      map[string]any
	loader       TemplateLoader
	filters      map[string]FilterFunc
	tests        map[string]TestFunc
	delimiters   Delimiters
	includeDepth int
	ownRegistry  bool
}

func NewEvaluator(loader TemplateLoader) *Evaluator {
	// context is left nil here; it is set by SetContext or lazily created by
	// evalSet/evalFor. Reads of a nil map return the zero value, so callers that
	// never assign a variable avoid an allocation entirely.
	return &Evaluator{
		loader:     loader,
		filters:    builtinFilters,
		tests:      builtinTests,
		delimiters: defaultDelimiters,
	}
}

func (e *Evaluator) SetContext(ctx map[string]any) {
	e.context = ctx
}

// A private registry lets collection filters resolve this evaluator's overrides.
func (e *Evaluator) ensurePrivateRegistry() {
	if !e.ownRegistry {
		e.tests = maps.Clone(builtinTests)
		e.filters = newFilterRegistry(e.tests)
		e.ownRegistry = true
	}
}

func (e *Evaluator) AddFilter(name string, fn FilterFunc) {
	e.ensurePrivateRegistry()
	e.filters[name] = fn
}

func (e *Evaluator) AddTest(name string, fn TestFunc) {
	e.ensurePrivateRegistry()
	e.tests[name] = fn
}

func (e *Evaluator) Eval(template *ASTTemplate) (string, error) {
	if template == nil {
		return "", fmt.Errorf("nil template")
	}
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

	v := sequenceValue(iterable)
	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array && v.Kind() != reflect.Map {
		return fmt.Errorf("for loop requires iterable, got %T", iterable)
	}

	if e.context == nil {
		e.context = make(map[string]any)
	}

	// Save old values for all variables so the loop variables can be restored.
	oldValues := make([]any, len(node.Variables))
	hadValue := make([]bool, len(node.Variables))
	for i, varName := range node.Variables {
		oldValues[i], hadValue[i] = e.context[varName]
	}

	defer func() {
		// Restore old values
		for i, varName := range node.Variables {
			if hadValue[i] {
				e.context[varName] = oldValues[i]
			} else {
				delete(e.context, varName)
			}
		}
	}()
	// Helper function to unpack value into variables
	unpackValue := func(value any) error {
		if len(node.Variables) == 1 {
			// Single variable: assign directly
			e.context[node.Variables[0]] = value
			return nil
		}

		// Multiple variables: unpack tuple/array
		vVal := sequenceValue(value)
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
		e.context = make(map[string]any)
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

	const maxIncludeDepth = 256
	if e.includeDepth >= maxIncludeDepth {
		return fmt.Errorf("maximum include depth %d reached in %s", maxIncludeDepth, name)
	}
	ast, err := parseTemplate(fmt.Sprintf("included template %s", name), source, e.delimiters)
	if err != nil {
		return err
	}
	child := *e
	child.includeDepth++
	child.context = maps.Clone(e.context)
	if err := child.evalNodes(buf, ast.Nodes); err != nil {
		return fmt.Errorf("evaluation error in included template %s: %w", name, err)
	}

	return nil
}

func (e *Evaluator) evalExpression(expr Expression) (any, error) {
	switch node := expr.(type) {
	case *LiteralExpr:
		return node.Value, nil

	case *ListExpr:
		return e.evalArgs(node.Items)

	case *IdentifierExpr:
		if value, ok := e.context[node.Name]; ok {
			return value, nil
		}
		return nil, nil

	case *ComparisonExpr:
		return e.evalComparison(node)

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

func (e *Evaluator) evalBinary(node *BinaryExpr) (any, error) {
	left, err := e.evalExpression(node.Left)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "and":
		if !e.isTruthy(left) {
			return left, nil
		}
		return e.evalExpression(node.Right)
	case "or":
		if e.isTruthy(left) {
			return left, nil
		}
		return e.evalExpression(node.Right)
	}
	right, err := e.evalExpression(node.Right)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "+", "-", "*", "/", "%":
		return arithmetic(node.Operator, left, right)
	default:
		return e.compare(node.Operator, left, right)
	}
}

func (e *Evaluator) evalComparison(node *ComparisonExpr) (bool, error) {
	left, err := e.evalExpression(node.Left)
	if err != nil {
		return false, err
	}
	for _, step := range node.Steps {
		right, err := e.evalExpression(step.Right)
		if err != nil {
			return false, err
		}
		ok, err := e.compare(step.Operator, left, right)
		if err != nil || !ok {
			return false, err
		}
		left = right
	}
	return true, nil
}

func (e *Evaluator) compare(op string, left, right any) (bool, error) {
	switch op {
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
	case "not in":
		return !e.contains(right, left), nil
	case "in":
		return e.contains(right, left), nil
	default:
		return false, fmt.Errorf("unknown operator: %s", op)
	}
}

func (e *Evaluator) evalUnary(node *UnaryExpr) (any, error) {
	operand, err := e.evalExpression(node.Operand)
	if err != nil {
		return nil, err
	}

	switch node.Operator {
	case "+", "-":
		switch n := operand.(type) {
		case int:
			if node.Operator == "-" {
				return -n, nil
			}
		case int64:
			if node.Operator == "-" {
				return -n, nil
			}
		case float32:
			if node.Operator == "-" {
				return -n, nil
			}
		case float64:
			if node.Operator == "-" {
				return -n, nil
			}
		default:
			return nil, fmt.Errorf("unary %s requires a number, got %T", node.Operator, operand)
		}
		return operand, nil
	case "not":
		return !e.isTruthy(operand), nil
	default:
		return nil, fmt.Errorf("unknown unary operator: %s", node.Operator)
	}
}

func (e *Evaluator) evalAttribute(node *AttributeExpr) (any, error) {
	obj, err := e.evalExpression(node.Object)
	if err != nil {
		return nil, err
	}

	return getAttr(obj, node.Attribute), nil
}

func (e *Evaluator) evalIndex(node *IndexExpr) (any, error) {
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

	// Avoid reflection for string-keyed template objects.
	if o, ok := obj.(map[string]any); ok {
		if key, ok := index.(string); ok {
			return o[key], nil
		}
	}

	v := sequenceValue(obj)

	switch v.Kind() {
	case reflect.Map:
		return mapIndex(v, index), nil

	case reflect.Slice, reflect.Array:
		idx, ok := toIndex(index)
		if !ok {
			return nil, fmt.Errorf("index must be integer")
		}
		if idx < 0 {
			idx += v.Len()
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
func toIndex(index any) (int, bool) {
	switch i := index.(type) {
	case int64:
		return int(i), int64(int(i)) == i
	case int:
		return i, true
	default:
		return 0, false
	}
}

// mapIndex looks up key in the reflected map v, returning nil if the key is
// absent or its type is not assignable to the map's key type. Guarding the key
// type avoids a panic from reflect.Value.MapIndex on a type mismatch.
func mapIndex(v reflect.Value, key any) any {
	k := reflect.ValueOf(key)
	if !k.IsValid() || !k.Type().AssignableTo(v.Type().Key()) || !k.Comparable() {
		return nil
	}
	value := v.MapIndex(k)
	if value.IsValid() {
		return value.Interface()
	}
	return nil
}

func (e *Evaluator) evalFilter(node *FilterExpr) (any, error) {
	value, err := e.evalExpression(node.Expression)
	if err != nil {
		return nil, err
	}

	filterFn, ok := e.filters[node.FilterName]
	if !ok || filterFn == nil {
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
var emptyArgs = []any{}

func (e *Evaluator) evalArgs(arguments []Expression) ([]any, error) {
	if len(arguments) == 0 {
		return emptyArgs, nil
	}
	args := make([]any, len(arguments))
	for i, arg := range arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		args[i] = argValue
	}
	return args, nil
}

func (e *Evaluator) evalTest(node *TestExpr) (any, error) {
	value, err := e.evalExpression(node.Expression)
	if err != nil {
		return nil, err
	}

	testFn, ok := e.tests[node.TestName]
	if !ok || testFn == nil {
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

func (e *Evaluator) evalCall(node *CallExpr) (any, error) {
	callee, err := e.evalExpression(node.Callee)
	if err != nil {
		return nil, err
	}

	fn := reflect.ValueOf(callee)
	if fn.Kind() != reflect.Func || fn.IsNil() {
		return nil, fmt.Errorf("cannot call non-function")
	}

	sig := fn.Type()
	fixed := sig.NumIn()
	if sig.IsVariadic() {
		fixed--
	}
	n := len(node.Arguments)
	if n < fixed || (!sig.IsVariadic() && n != fixed) {
		return nil, fmt.Errorf("wrong number of arguments for %s: got %d", sig, n)
	}

	args := make([]reflect.Value, n)
	for i, arg := range node.Arguments {
		argValue, err := e.evalExpression(arg)
		if err != nil {
			return nil, err
		}
		var want reflect.Type
		if i < fixed {
			want = sig.In(i)
		} else {
			want = sig.In(fixed).Elem()
		}
		v := reflect.ValueOf(argValue)
		if !v.IsValid() {
			switch want.Kind() {
			case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
				v = reflect.Zero(want)
			}
		}
		// Template integer literals have type int64. Let Go integer parameters
		// accept them when the value fits without truncation or a sign change.
		if n, ok := integerValue(argValue); ok && !v.Type().AssignableTo(want) {
			switch want.Kind() {
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				if !reflect.Zero(want).OverflowInt(n) {
					v = v.Convert(want)
				}
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
				if n >= 0 && !reflect.Zero(want).OverflowUint(uint64(n)) {
					v = v.Convert(want)
				}
			}
		}
		if !v.IsValid() || !v.Type().AssignableTo(want) {
			return nil, fmt.Errorf("argument %d has type %T, expected %s", i+1, argValue, want)
		}
		args[i] = v
	}
	results := fn.Call(args)
	if len(results) > 0 && sig.Out(len(results)-1) == reflect.TypeFor[error]() {
		last := results[len(results)-1]
		if !last.IsNil() {
			return nil, last.Interface().(error)
		}
		results = results[:len(results)-1]
	}

	if len(results) == 0 {
		return nil, nil
	}

	return results[0].Interface(), nil
}

func integerValue(value any) (int64, bool) {
	switch n := value.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}

func arithmetic(op string, left, right any) (any, error) {
	if op == "+" {
		a, okA := left.(string)
		b, okB := right.(string)
		if okA && okB {
			return a + b, nil
		}
	}
	a, okA := integerValue(left)
	b, okB := integerValue(right)
	if okA && okB && op != "/" {
		var result int64
		switch op {
		case "+":
			result = a + b
		case "-":
			result = a - b
		case "*":
			result = a * b
		case "%":
			if b == 0 {
				return nil, fmt.Errorf("modulo by zero")
			}
			result = a % b
			if result != 0 && (result < 0) != (b < 0) {
				result += b
			}
		}
		_, intLeft := left.(int)
		_, intRight := right.(int)
		if intLeft && intRight {
			return int(result), nil
		}
		return result, nil
	}
	x, y := toFloat64(left), toFloat64(right)
	if x == nil || y == nil {
		return nil, fmt.Errorf("cannot apply %s to %T and %T", op, left, right)
	}
	switch op {
	case "+":
		return *x + *y, nil
	case "-":
		return *x - *y, nil
	case "*":
		return *x * *y, nil
	case "/":
		if *y == 0 {
			return nil, fmt.Errorf("division by zero")
		}
		return *x / *y, nil
	default:
		if *y == 0 {
			return nil, fmt.Errorf("modulo by zero")
		}
		r := math.Mod(*x, *y)
		if r != 0 && (r < 0) != (*y < 0) {
			r += *y
		}
		return r, nil
	}
}

// Compare the integer before converting it to float, which can round away low bits.
func compareIntFloat(i int64, f float64) int {
	switch {
	case f >= 1<<63:
		return -1
	case f < -1<<63:
		return 1
	}
	if order := cmp.Compare(i, int64(f)); order != 0 {
		return order
	}
	return cmp.Compare(float64(i), f)
}

func compareNumbers(left, right any) (int, bool) {
	a, isIntA := integerValue(left)
	b, isIntB := integerValue(right)
	if isIntA && isIntB {
		return cmp.Compare(a, b), true
	}
	x, y := toFloat64(left), toFloat64(right)
	if x == nil || y == nil || math.IsNaN(*x) || math.IsNaN(*y) {
		return 0, false
	}
	if isIntA {
		return compareIntFloat(a, *y), true
	}
	if isIntB {
		return -compareIntFloat(b, *x), true
	}
	return cmp.Compare(*x, *y), true
}

func (e *Evaluator) equal(left, right any) bool {
	if order, ok := compareNumbers(left, right); ok {
		return order == 0
	}
	return reflect.DeepEqual(left, right)
}

func (e *Evaluator) less(left, right any) bool {
	if order, ok := compareNumbers(left, right); ok {
		return order < 0
	}
	a, okA := left.(string)
	b, okB := right.(string)
	return okA && okB && a < b
}

func (e *Evaluator) contains(container, item any) bool {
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
		if !k.IsValid() || !k.Type().AssignableTo(v.Type().Key()) || !k.Comparable() {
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

func (e *Evaluator) isTruthy(value any) bool {
	return !isEmpty(value)
}

func (e *Evaluator) stringify(value any) string {
	if value == nil {
		return ""
	}
	return toString(value)
}
