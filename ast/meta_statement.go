package ast

import (
	"bytes"

	"github.com/bosley/boq/token"
)

// LibraryStatement names a library entry. Structure: library "math";
type LibraryStatement struct {
	Token token.Token
	Name  string
}

func (ls *LibraryStatement) statementNode() {}

func (ls *LibraryStatement) TokenLiteral() string { return ls.Token.Literal }

func (ls *LibraryStatement) String() string {
	var out bytes.Buffer
	out.WriteString("library \"")
	out.WriteString(ls.Name)
	out.WriteString("\";")
	return out.String()
}

// AppStatement names an app entry. Structure: app "demo";
type AppStatement struct {
	Token token.Token
	Name  string
}

func (as *AppStatement) statementNode() {}

func (as *AppStatement) TokenLiteral() string { return as.Token.Literal }

func (as *AppStatement) String() string {
	var out bytes.Buffer
	out.WriteString("app \"")
	out.WriteString(as.Name)
	out.WriteString("\";")
	return out.String()
}

// VersionStatement records unit version metadata. Structure: version "0.1.0";
type VersionStatement struct {
	Token token.Token
	Value string
}

func (vs *VersionStatement) statementNode() {}

func (vs *VersionStatement) TokenLiteral() string { return vs.Token.Literal }

func (vs *VersionStatement) String() string {
	var out bytes.Buffer
	out.WriteString("version \"")
	out.WriteString(vs.Value)
	out.WriteString("\";")
	return out.String()
}

// AuthorStatement records unit author metadata. Structure: author "Boq";
type AuthorStatement struct {
	Token token.Token
	Value string
}

func (as *AuthorStatement) statementNode() {}

func (as *AuthorStatement) TokenLiteral() string { return as.Token.Literal }

func (as *AuthorStatement) String() string {
	var out bytes.Buffer
	out.WriteString("author \"")
	out.WriteString(as.Value)
	out.WriteString("\";")
	return out.String()
}
