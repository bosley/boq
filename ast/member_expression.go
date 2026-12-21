package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// MemberExpression reads a published member: expr.name
type MemberExpression struct {
	Token  token.Token // The '.' token
	Object Expression
	Member *Identifier
}

func (me *MemberExpression) expressionNode() {}

// TokenLiteral returns the MemberExpression's Literal and satisfies the Node interface.
func (me *MemberExpression) TokenLiteral() string { return me.Token.Literal }

// String returns a string representation of the MemberExpression.
func (me *MemberExpression) String() string {
	var out bytes.Buffer

	out.WriteString("(")
	out.WriteString(me.Object.String())
	out.WriteString(".")
	out.WriteString(me.Member.String())
	out.WriteString(")")

	return out.String()
}
