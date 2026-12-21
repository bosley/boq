package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// MemberAssignStatement writes a published member: expr.name = value
type MemberAssignStatement struct {
	Token  token.Token // The '.' token
	Object Expression
	Member *Identifier
	Value  Expression
}

func (ms *MemberAssignStatement) statementNode() {}

// TokenLiteral returns the MemberAssignStatement's Literal and satisfies the Node interface.
func (ms *MemberAssignStatement) TokenLiteral() string { return ms.Token.Literal }

// String returns a string representation of the MemberAssignStatement.
func (ms *MemberAssignStatement) String() string {
	var out bytes.Buffer

	out.WriteString(ms.Object.String())
	out.WriteString(".")
	out.WriteString(ms.Member.String())
	out.WriteString(" = ")

	if ms.Value != nil {
		out.WriteString(ms.Value.String())
	}

	out.WriteString(";")

	return out.String()
}
