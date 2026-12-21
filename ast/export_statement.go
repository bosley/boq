package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// ExportStatement publishes a binding from a file or env body.
// Structure: export name = expr  or  export const name = expr
type ExportStatement struct {
	Token    token.Token // The 'export' token
	Name     *Identifier
	Value    Expression
	Constant bool
}

func (es *ExportStatement) statementNode() {}

// TokenLiteral returns the ExportStatement's Literal and satisfies the Node interface.
func (es *ExportStatement) TokenLiteral() string { return es.Token.Literal }

// String returns a string representation of the ExportStatement.
func (es *ExportStatement) String() string {
	var out bytes.Buffer

	out.WriteString(es.TokenLiteral() + " ")
	if es.Constant {
		out.WriteString("const ")
	}
	out.WriteString(es.Name.String())
	out.WriteString(" = ")

	if es.Value != nil {
		out.WriteString(es.Value.String())
	}

	out.WriteString(";")

	return out.String()
}
