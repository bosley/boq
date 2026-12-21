package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// ExternStatement declares a host-injected name.
// Structure: extern name;
type ExternStatement struct {
	Token token.Token // The 'extern' token
	Name  *Identifier
}

func (es *ExternStatement) statementNode() {}

// TokenLiteral returns the ExternStatement's Literal and satisfies the Node interface.
func (es *ExternStatement) TokenLiteral() string { return es.Token.Literal }

// String returns a string representation of the ExternStatement.
func (es *ExternStatement) String() string {
	var out bytes.Buffer

	out.WriteString("extern ")
	if es.Name != nil {
		out.WriteString(es.Name.String())
	}
	out.WriteString(";")

	return out.String()
}
