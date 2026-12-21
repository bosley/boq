package ast

import (
	"bytes"
	"strings"

	"github.com/bosley/boq/token"
)

// ImportStatement loads one or more files and lifts their exports into the current scope.
// Structure: import("a.boq") or import("a.boq", "b.boq")
type ImportStatement struct {
	Token token.Token // The 'import' token
	Paths []*StringLiteral
}

func (is *ImportStatement) statementNode() {}

// TokenLiteral returns the ImportStatement's Literal and satisfies the Node interface.
func (is *ImportStatement) TokenLiteral() string { return is.Token.Literal }

// String returns a string representation of the ImportStatement.
func (is *ImportStatement) String() string {
	var out bytes.Buffer

	paths := []string{}
	for _, p := range is.Paths {
		paths = append(paths, p.String())
	}

	out.WriteString("import(")
	out.WriteString(strings.Join(paths, ", "))
	out.WriteString(");")

	return out.String()
}
