package ast

import (
	"github.com/bosley/boq/token"
)

type RealLiteral struct {
	Token token.Token
	Value float64
}

func (il *RealLiteral) expressionNode() {}

func (il *RealLiteral) TokenLiteral() string { return il.Token.Literal }

func (il *RealLiteral) String() string { return il.Token.Literal }
