package gojinja2

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestASTNodeMarkers(t *testing.T) {
	nodes := map[string]Node{
		"ASTTemplate":    &ASTTemplate{},
		"TextNode":       &TextNode{},
		"VariableNode":   &VariableNode{},
		"ForNode":        &ForNode{},
		"IfNode":         &IfNode{},
		"SetNode":        &SetNode{},
		"IncludeNode":    &IncludeNode{},
		"IdentifierExpr": &IdentifierExpr{},
		"LiteralExpr":    &LiteralExpr{},
		"BinaryExpr":     &BinaryExpr{},
		"UnaryExpr":      &UnaryExpr{},
		"AttributeExpr":  &AttributeExpr{},
		"IndexExpr":      &IndexExpr{},
		"FilterExpr":     &FilterExpr{},
		"TestExpr":       &TestExpr{},
		"CallExpr":       &CallExpr{},
	}

	for name, n := range nodes {
		t.Run(name, func(t *testing.T) {
			require.NotNil(t, n)
			n.node()
		})
	}
}

func TestASTStatementMarkers(t *testing.T) {
	statements := map[string]Statement{
		"TextNode":     &TextNode{},
		"VariableNode": &VariableNode{},
		"ForNode":      &ForNode{},
		"IfNode":       &IfNode{},
		"SetNode":      &SetNode{},
		"IncludeNode":  &IncludeNode{},
	}

	for name, s := range statements {
		t.Run(name, func(t *testing.T) {
			require.NotNil(t, s)
			s.node()
			s.statement()
		})
	}
}

func TestASTExpressionMarkers(t *testing.T) {
	expressions := map[string]Expression{
		"IdentifierExpr": &IdentifierExpr{},
		"LiteralExpr":    &LiteralExpr{},
		"BinaryExpr":     &BinaryExpr{},
		"UnaryExpr":      &UnaryExpr{},
		"AttributeExpr":  &AttributeExpr{},
		"IndexExpr":      &IndexExpr{},
		"FilterExpr":     &FilterExpr{},
		"TestExpr":       &TestExpr{},
		"CallExpr":       &CallExpr{},
	}

	for name, e := range expressions {
		t.Run(name, func(t *testing.T) {
			require.NotNil(t, e)
			e.node()
			e.expression()
		})
	}
}

func TestASTElifBranch(t *testing.T) {
	branch := &ElifBranch{}
	assert.NotNil(t, branch)
}
