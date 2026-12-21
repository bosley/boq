package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// AssignStatement - Name holds the identifier of an existing binding and Value is the
// expression that produces the new value.
type AssignStatement struct {
	Token token.Token // The token.Identifier token of the left-hand side
	Name  *Identifier
	Value Expression
}

func (as *AssignStatement) statementNode() {}

// TokenLiteral returns the AssignStatement's Literal and satisfies the Node interface.
func (as *AssignStatement) TokenLiteral() string { return as.Token.Literal }

// String returns a string representation of the AssignStatement and satisfies the Node interface.
func (as *AssignStatement) String() string {
	var out bytes.Buffer

	out.WriteString(as.Name.String())
	out.WriteString(" = ")

	if as.Value != nil {
		out.WriteString(as.Value.String())
	}

	out.WriteString(";")

	return out.String()
}
