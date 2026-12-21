package ast

import (
	"bytes"
	"strings"

	"github.com/bosley/boq/token"
)

// UseStatement loads one or more native modules and binds each module env
// under the module name. Structure: use("fs") or use("fs", "net")
type UseStatement struct {
	Token token.Token // The 'use' token
	Names []*StringLiteral
}

func (us *UseStatement) statementNode() {}

// TokenLiteral returns the UseStatement's Literal and satisfies the Node interface.
func (us *UseStatement) TokenLiteral() string { return us.Token.Literal }

// String returns a string representation of the UseStatement.
func (us *UseStatement) String() string {
	var out bytes.Buffer

	names := []string{}
	for _, n := range us.Names {
		names = append(names, n.String())
	}

	out.WriteString("use(")
	out.WriteString(strings.Join(names, ", "))
	out.WriteString(");")

	return out.String()
}
