package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// ForStatement is a C-style loop: for (<init>; <condition>; <post>) <body>
type ForStatement struct {
	Token     token.Token // The for token
	Init      Statement
	Condition Expression
	Post      Statement
	Body      *BlockStatement
}

func (fs *ForStatement) statementNode() {}

// TokenLiteral returns the ForStatement's Literal and satisfies the Node interface.
func (fs *ForStatement) TokenLiteral() string { return fs.Token.Literal }

// String returns a string representation of the ForStatement and satisfies the Node interface.
func (fs *ForStatement) String() string {
	var out bytes.Buffer

	out.WriteString("for (")
	if fs.Init != nil {
		out.WriteString(fs.Init.String())
	}
	out.WriteString(" ")
	if fs.Condition != nil {
		out.WriteString(fs.Condition.String())
	}
	out.WriteString("; ")
	if fs.Post != nil {
		out.WriteString(fs.Post.String())
	}
	out.WriteString(") ")
	if fs.Body != nil {
		out.WriteString(fs.Body.String())
	}

	return out.String()
}
