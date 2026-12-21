// Package lexer tokenizes Boq source code.
package lexer

import (
	"fmt"

	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/token"
)

// Lexer performs our lexical analysis/scanning
type Lexer struct {
	input        []rune
	char         rune // current char under examination
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	line         int  // line number for better error reporting, etc
	column       int  // 1-based column of char
	filename     string
	errors       []diag.Diagnostic
}

// New creates and returns a pointer to the Lexer
func New(input string) *Lexer {
	return NewFile("<input>", input)
}

// NewFile creates a lexer that tags diagnostics with filename.
func NewFile(filename, input string) *Lexer {
	if filename == "" {
		filename = "<input>"
	}
	l := &Lexer{input: []rune(input), line: 1, column: 0, filename: filename}
	l.readChar()
	return l
}

// Errors returns lex diagnostics recorded so far.
func (l *Lexer) Errors() []diag.Diagnostic {
	return append([]diag.Diagnostic(nil), l.errors...)
}

// Filename is the source name used in diagnostics.
func (l *Lexer) Filename() string {
	return l.filename
}

func (l *Lexer) readChar() {
	if l.char == '\n' {
		l.line++
		l.column = 0
	}

	if l.readPosition >= len(l.input) {
		// End of input (haven't read anything yet or EOF)
		// 0 is ASCII code for "NUL" character
		l.char = 0
	} else {
		l.char = l.input[l.readPosition]
	}

	l.position = l.readPosition
	l.readPosition++
	if l.char != 0 {
		l.column++
	}
}

func (l *Lexer) readString() (string, bool) {
	position := l.position + 1
	for {
		l.readChar()
		if l.char == '"' {
			return string(l.input[position:l.position]), true
		}
		if l.char == 0 {
			return string(l.input[position:l.position]), false
		}
	}
}

func newToken(tokenType token.Type, line, column int, char ...rune) token.Token {
	literal := string(char)
	return token.Token{
		Type:    tokenType,
		Literal: literal,
		Line:    line,
		Column:  column,
		Length:  len(char),
	}
}

func spannedToken(tokenType token.Type, literal string, line, column, length int) token.Token {
	if length <= 0 {
		length = len([]rune(literal))
	}
	if length <= 0 {
		length = 1
	}
	return token.Token{
		Type:    tokenType,
		Literal: literal,
		Line:    line,
		Column:  column,
		Length:  length,
	}
}

// Allow a-z, A-Z, _, ?
func isLetter(char rune) bool {
	return 'a' <= char && char <= 'z' || 'A' <= char && char <= 'Z' || char == '_' || char == '?'
}

func isInteger(char rune) bool {
	return '0' <= char && char <= '9'
}

func (l *Lexer) readIdentifier() string {
	position := l.position

	for isLetter(l.char) {
		l.readChar()
	}

	return string(l.input[position:l.position])
}

func (l *Lexer) readNumber() (token.Type, string) {
	position := l.position
	isFloat := false

	if l.char == '.' {
		l.readChar()
		for isInteger(l.char) {
			l.readChar()
		}
		return token.Float, string(l.input[position:l.position])
	}

	for isInteger(l.char) {
		l.readChar()
	}

	if l.char == '.' && isInteger(l.peek()) {
		isFloat = true
		l.readChar()
		for isInteger(l.char) {
			l.readChar()
		}
	}

	literal := string(l.input[position:l.position])
	if isFloat {
		return token.Float, literal
	}
	return token.Integer, literal
}

func (l *Lexer) skipWhitespace() {
	for l.char == ' ' || l.char == '\t' || l.char == '\n' || l.char == '\r' {
		l.readChar()
	}
}

func (l *Lexer) skipSingleLineComment() {
	for l.char != '\n' && l.char != 0 {
		l.readChar()
	}
	l.skipWhitespace()
}

func (l *Lexer) skipMultiLineComment() bool {
	closed := false

	for {
		if l.char == 0 {
			return false
		}

		if l.char == '*' && l.peek() == '/' {
			closed = true
			l.readChar()
			l.readChar()
			break
		}

		l.readChar()
	}

	l.skipWhitespace()
	return closed
}

func (l *Lexer) peek() rune {
	if l.readPosition >= len(l.input) {
		return 0
	}
	return l.input[l.readPosition]
}

func (l *Lexer) record(code diag.Code, line, column, length int, message, label string) {
	l.errors = append(l.errors, diag.Lex(code, l.filename, line, column, length, message, label))
}

func (l *Lexer) illegal(line, column int, literal string) token.Token {
	l.record(
		diag.E0101,
		line,
		column,
		len([]rune(literal)),
		fmt.Sprintf("unexpected character %q", literal),
		"unexpected character",
	)
	return spannedToken(token.Illegal, literal, line, column, len([]rune(literal)))
}

// NextToken switches through the lexer's current char and creates a new token.
// It then it calls readChar() to advance the lexer and it returns the token
func (l *Lexer) NextToken() token.Token {
	var t token.Token

	l.skipWhitespace()

	line := l.line
	column := l.column

	switch l.char {
	case '=':
		if l.peek() == '=' {
			ch := l.char
			l.readChar()
			literal := string(ch) + string(l.char)
			t = spannedToken(token.EqualEqual, literal, line, column, 2)
		} else {
			t = newToken(token.Equal, line, column, l.char)
		}
	case '+':
		if l.peek() == '+' {
			ch := l.char
			l.readChar()
			t = spannedToken(token.PlusPlus, string(ch)+string(l.char), line, column, 2)
		} else {
			t = newToken(token.Plus, line, column, l.char)
		}
	case '-':
		if l.peek() == '-' {
			ch := l.char
			l.readChar()
			t = spannedToken(token.MinusMinus, string(ch)+string(l.char), line, column, 2)
		} else {
			t = newToken(token.Minus, line, column, l.char)
		}
	case '!':
		if l.peek() == '=' {
			ch := l.char
			l.readChar()
			literal := string(ch) + string(l.char)
			t = spannedToken(token.BangEqual, literal, line, column, 2)
		} else {
			t = newToken(token.Bang, line, column, l.char)
		}
	case '*':
		t = newToken(token.Star, line, column, l.char)
	case '/':
		if l.peek() == '/' {
			l.skipSingleLineComment()
			return l.NextToken()
		}
		if l.peek() == '*' {
			closed := l.skipMultiLineComment()
			if !closed {
				l.record(diag.E0103, line, column, 2, "unterminated block comment", "comment starts here")
			}
			return l.NextToken()
		}
		t = newToken(token.Slash, line, column, l.char)
	case '%':
		t = newToken(token.Mod, line, column, l.char)
	case '<':
		if l.peek() == '=' {
			ch := l.char
			l.readChar()
			t = newToken(token.LessEqual, line, column, ch, l.char)
		} else {
			t = newToken(token.Less, line, column, l.char)
		}
	case '>':
		if l.peek() == '=' {
			ch := l.char
			l.readChar()
			t = newToken(token.GreaterEqual, line, column, ch, l.char)
		} else {
			t = newToken(token.Greater, line, column, l.char)
		}
	case '&':
		if l.peek() == '&' {
			ch := l.char
			l.readChar()
			t = newToken(token.And, line, column, ch, l.char)
		} else {
			t = l.illegal(line, column, string(l.char))
		}
	case '|':
		if l.peek() == '|' {
			ch := l.char
			l.readChar()
			t = newToken(token.Or, line, column, ch, l.char)
		} else {
			t = l.illegal(line, column, string(l.char))
		}
	case ',':
		t = newToken(token.Comma, line, column, l.char)
	case ':':
		t = newToken(token.Colon, line, column, l.char)
	case ';':
		t = newToken(token.Semicolon, line, column, l.char)
	case '(':
		t = newToken(token.LeftParen, line, column, l.char)
	case ')':
		t = newToken(token.RightParen, line, column, l.char)
	case '{':
		t = newToken(token.LeftBrace, line, column, l.char)
	case '}':
		t = newToken(token.RightBrace, line, column, l.char)
	case '[':
		t = newToken(token.LeftBracket, line, column, l.char)
	case ']':
		t = newToken(token.RightBracket, line, column, l.char)
	case '.':
		if isInteger(l.peek()) {
			t.Type, t.Literal = l.readNumber()
			return spannedToken(t.Type, t.Literal, line, column, len([]rune(t.Literal)))
		}
		t = newToken(token.Period, line, column, l.char)
	case '"':
		literal, closed := l.readString()
		length := len([]rune(literal)) + 1
		if closed {
			length++
		} else {
			l.record(diag.E0102, line, column, length, "unterminated string", "string starts here")
		}
		t = spannedToken(token.String, literal, line, column, length)
	case 0:
		t = spannedToken(token.EOF, "", line, column, 1)
		return t
	default:
		if isLetter(l.char) {
			literal := l.readIdentifier()
			return spannedToken(token.LookupIdentifier(literal), literal, line, column, len([]rune(literal)))
		} else if isInteger(l.char) || (l.char == '.' && isInteger(l.peek())) {
			tokType, literal := l.readNumber()
			return spannedToken(tokType, literal, line, column, len([]rune(literal)))
		} else {
			t = l.illegal(line, column, string(l.char))
		}
	}

	l.readChar()
	return t
}
