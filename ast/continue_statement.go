package ast

import "github.com/bosley/boq/token"

// ContinueStatement skips the rest of the innermost enclosing for-loop body.
type ContinueStatement struct {
	Token token.Token // The 'continue' token
}

func (cs *ContinueStatement) statementNode() {}

// TokenLiteral returns the ContinueStatement's Literal and satisfies the Node interface.
func (cs *ContinueStatement) TokenLiteral() string { return cs.Token.Literal }

// String returns a string representation of the ContinueStatement and satisfies the Node interface.
func (cs *ContinueStatement) String() string {
	return cs.TokenLiteral() + ";"
}
