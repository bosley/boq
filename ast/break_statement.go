package ast

import "github.com/bosley/boq/token"

// BreakStatement exits the innermost enclosing for loop.
type BreakStatement struct {
	Token token.Token // The 'break' token
}

func (bs *BreakStatement) statementNode() {}

// TokenLiteral returns the BreakStatement's Literal and satisfies the Node interface.
func (bs *BreakStatement) TokenLiteral() string { return bs.Token.Literal }

// String returns a string representation of the BreakStatement and satisfies the Node interface.
func (bs *BreakStatement) String() string {
	return bs.TokenLiteral() + ";"
}
