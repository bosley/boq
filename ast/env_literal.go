package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// EnvLiteral is an inline named scope: env({ ... }).
type EnvLiteral struct {
	Token token.Token // The 'env' token
	Body  *BlockStatement
}

func (el *EnvLiteral) expressionNode() {}

// TokenLiteral returns the EnvLiteral's Literal and satisfies the Node interface.
func (el *EnvLiteral) TokenLiteral() string { return el.Token.Literal }

// String returns a string representation of the EnvLiteral.
func (el *EnvLiteral) String() string {
	var out bytes.Buffer

	out.WriteString("env({")
	if el.Body != nil {
		out.WriteString(el.Body.String())
	}
	out.WriteString("})")

	return out.String()
}
