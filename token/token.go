// Package token defines the lexical tokens of the Boq language.
package token

// Define all of Boq's tokens
const (
	Illegal = "ILLEGAL" // Token/character we don't know about
	EOF     = "EOF"     // End of file

	// Identifiers & literals
	Identifier = "IDENTIFIER" // add, foobar, x, y, ...
	Integer    = "INTEGER"
	Float      = "FLOAT"
	String     = "STRING"

	// Operators
	Equal        = "="
	Plus         = "+"
	PlusPlus     = "++"
	Minus        = "-"
	MinusMinus   = "--"
	Star         = "*"
	Slash        = "/"
	Mod          = "%"
	Bang         = "!"
	EqualEqual   = "=="
	Less         = "<"
	LessEqual    = "<="
	Greater      = ">"
	GreaterEqual = ">="
	BangEqual    = "!="
	And          = "&&"
	Or           = "||"

	// Delimiters
	Comma        = ","
	Colon        = ":"
	Semicolon    = ";"
	LeftParen    = "("
	RightParen   = ")"
	LeftBrace    = "{"
	RightBrace   = "}"
	LeftBracket  = "["
	RightBracket = "]"
	Period       = "."

	// Keywords
	Function = "FUNCTION"
	Let      = "LET"
	Const    = "CONST"
	True     = "TRUE"
	False    = "FALSE"
	If       = "IF"
	Else     = "ELSE"
	Return   = "RETURN"
	For      = "FOR"
	Break    = "BREAK"
	Continue = "CONTINUE"
	Env      = "ENV"
	Export   = "EXPORT"
	Import   = "IMPORT"
	Use      = "USE"
	Extern   = "EXTERN"
	Library  = "LIBRARY"
	App      = "APP"
	Version  = "VERSION"
	Author   = "AUTHOR"
)

// Type is a type alias for a string
type Type string

// Token is a struct representing a Boq token - holds a Type and a Literal
type Token struct {
	Type    Type
	Literal string
	Line    int
	Column  int
	Length  int
}

var keywords = map[string]Type{
	"func":     Function,
	"let":      Let,
	"const":    Const,
	"true":     True,
	"false":    False,
	"if":       If,
	"else":     Else,
	"return":   Return,
	"for":      For,
	"break":    Break,
	"continue": Continue,
	"env":      Env,
	"export":   Export,
	"import":   Import,
	"use":      Use,
	"extern":   Extern,
	"library":  Library,
	"app":      App,
	"version":  Version,
	"author":   Author,
}

// LookupIdentifier checks our keywords map for the scanned keyword. If it finds one, then
// the keywords Type is returned. If not, the user defined IDENTIFIER is returned
func LookupIdentifier(identifier string) Type {
	if token, ok := keywords[identifier]; ok {
		return token
	}

	return Identifier
}
