package gojinja2

type Node interface {
	node()
}

type Statement interface {
	Node
	statement()
}

type Expression interface {
	Node
	expression()
}

type ASTTemplate struct {
	Nodes []Statement
}

func (*ASTTemplate) node() {}

type TextNode struct {
	Text string
}

func (*TextNode) node()      {}
func (*TextNode) statement() {}

type VariableNode struct {
	Expression Expression
}

func (*VariableNode) node()      {}
func (*VariableNode) statement() {}

type ForNode struct {
	Variables []string
	Iterable  Expression
	Body      []Statement
}

func (*ForNode) node()      {}
func (*ForNode) statement() {}

type IfNode struct {
	Condition  Expression
	Body       []Statement
	ElifBranch []*ElifBranch
	ElseBody   []Statement
}

func (*IfNode) node()      {}
func (*IfNode) statement() {}

type ElifBranch struct {
	Condition Expression
	Body      []Statement
}

type SetNode struct {
	Variable string
	Value    Expression
}

func (*SetNode) node()      {}
func (*SetNode) statement() {}

type IncludeNode struct {
	Template Expression
}

func (*IncludeNode) node()      {}
func (*IncludeNode) statement() {}

type IdentifierExpr struct {
	Name string
}

func (*IdentifierExpr) node()       {}
func (*IdentifierExpr) expression() {}

type LiteralExpr struct {
	Value any
}

func (*LiteralExpr) node()       {}
func (*LiteralExpr) expression() {}

type ListExpr struct {
	Items []Expression
}

func (*ListExpr) node()       {}
func (*ListExpr) expression() {}

type BinaryExpr struct {
	Left     Expression
	Operator string
	Right    Expression
}

func (*BinaryExpr) node()       {}
func (*BinaryExpr) expression() {}

type ComparisonExpr struct {
	Left  Expression
	Steps []ComparisonStep
}

type ComparisonStep struct {
	Operator string
	Right    Expression
}

func (*ComparisonExpr) node()       {}
func (*ComparisonExpr) expression() {}

type UnaryExpr struct {
	Operator string
	Operand  Expression
}

func (*UnaryExpr) node()       {}
func (*UnaryExpr) expression() {}

type AttributeExpr struct {
	Object    Expression
	Attribute string
}

func (*AttributeExpr) node()       {}
func (*AttributeExpr) expression() {}

type IndexExpr struct {
	Object Expression
	Index  Expression
}

func (*IndexExpr) node()       {}
func (*IndexExpr) expression() {}

type FilterExpr struct {
	Expression Expression
	FilterName string
	Arguments  []Expression
}

func (*FilterExpr) node()       {}
func (*FilterExpr) expression() {}

type TestExpr struct {
	Expression Expression
	TestName   string
	Arguments  []Expression
	Negated    bool
}

func (*TestExpr) node()       {}
func (*TestExpr) expression() {}

type CallExpr struct {
	Callee    Expression
	Arguments []Expression
}

func (*CallExpr) node()       {}
func (*CallExpr) expression() {}
