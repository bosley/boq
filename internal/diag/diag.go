// Package diag defines numbered Boq diagnostics and a rustc-style renderer.
package diag

import (
	"fmt"
	"strings"

	"github.com/bosley/boq/token"
)

// Code is a stable diagnostic identifier such as E0202.
type Code string

// Category groups diagnostics by the pipeline stage that produced them.
type Category string

const (
	CategoryDriver  Category = "driver"
	CategoryLex     Category = "lex"
	CategoryParse   Category = "parse"
	CategoryCompile Category = "compile"
)

// Driver codes.
const (
	E0001 Code = "E0001" // source file not found
	E0002 Code = "E0002" // compile requires a source file
	E0003 Code = "E0003" // expected a single source or bytecode file
	E0004 Code = "E0004" // cannot compile a bytecode file
	E0005 Code = "E0005" // failed to read source file
	E0006 Code = "E0006" // failed to write bytecode
	E0007 Code = "E0007" // directory has no app.boq or lib.boq
	E0008 Code = "E0008" // directory has both app.boq and lib.boq
	E0009 Code = "E0009" // library test failed
	E0010 Code = "E0010" // directory build or library import failed
)

// Lex codes.
const (
	E0101 Code = "E0101" // unexpected character
	E0102 Code = "E0102" // unterminated string
	E0103 Code = "E0103" // unterminated block comment
)

// Parse codes.
const (
	E0201 Code = "E0201" // expected token
	E0202 Code = "E0202" // expected expression
	E0203 Code = "E0203" // invalid integer literal
	E0204 Code = "E0204" // invalid float literal
	E0205 Code = "E0205" // invalid for initializer
	E0206 Code = "E0206" // invalid assignment target
	E0207 Code = "E0207" // import needs a path
	E0208 Code = "E0208" // unclosed delimiter
	E0209 Code = "E0209" // unexpected token
	E0210 Code = "E0210" // import used as expression
	E0211 Code = "E0211" // postfix requires identifier
	E0212 Code = "E0212" // malformed library/app/version/author directive
	E0213 Code = "E0213" // malformed use statement
)

// Compile codes.
const (
	E0301 Code = "E0301" // undefined variable
	E0302 Code = "E0302" // cannot assign to const
	E0303 Code = "E0303" // cannot assign to builtin
	E0304 Code = "E0304" // cannot assign to function name
	E0305 Code = "E0305" // cannot assign to this binding
	E0306 Code = "E0306" // unknown operator
	E0307 Code = "E0307" // return inside env
	E0308 Code = "E0308" // break outside loop
	E0309 Code = "E0309" // continue outside loop
	E0310 Code = "E0310" // export not at top level
	E0311 Code = "E0311" // name already defined
	E0312 Code = "E0312" // import name collision
	E0313 Code = "E0313" // circular import
	E0314 Code = "E0314" // cannot read imported file
	E0315 Code = "E0315" // imported file failed to compile
	E0316 Code = "E0316" // directive outside an entry file or duplicated
	E0317 Code = "E0317" // missing required metadata
	E0318 Code = "E0318" // library has no exports
	E0319 Code = "E0319" // unknown library import
	E0320 Code = "E0320" // library name mismatch
	E0321 Code = "E0321" // library cycle
	E0322 Code = "E0322" // library failed to compile
	E0323 Code = "E0323" // unknown native module
	E0324 Code = "E0324" // use name collision
	E0325 Code = "E0325" // import of a native module name
)

// Span is a 1-based source range. Length is measured in runes.
type Span struct {
	File   string
	Line   int
	Column int
	Length int
}

// Diagnostic is one numbered error with an optional source span.
type Diagnostic struct {
	Code     Code
	Category Category
	Message  string
	Span     Span
	Label    string
	Notes    []string
}

// Error formats the diagnostic as `E0001: message`.
func (d Diagnostic) Error() string {
	if d.Code == "" {
		return d.Message
	}
	return string(d.Code) + ": " + d.Message
}

// String implements fmt.Stringer.
func (d Diagnostic) String() string {
	return d.Error()
}

// Errors is a list of diagnostics that also implements error.
type Errors []Diagnostic

// Error joins diagnostic messages.
func (e Errors) Error() string {
	if len(e) == 0 {
		return ""
	}
	parts := make([]string, len(e))
	for i, d := range e {
		parts[i] = d.Error()
	}
	return strings.Join(parts, "\n")
}

// FromError extracts diagnostics from an error returned by Compile or similar.
func FromError(err error) []Diagnostic {
	if err == nil {
		return nil
	}
	if list, ok := err.(Errors); ok {
		return []Diagnostic(list)
	}
	if d, ok := err.(Diagnostic); ok {
		return []Diagnostic{d}
	}
	return []Diagnostic{{
		Message: err.Error(),
	}}
}

// HasCode reports whether any diagnostic uses code.
func HasCode(diags []Diagnostic, code Code) bool {
	for _, d := range diags {
		if d.Code == code {
			return true
		}
	}
	return false
}

// SpanFromToken builds a span from a token. Empty literals still get length 1
// so the renderer can draw a caret.
func SpanFromToken(file string, tok token.Token) Span {
	length := tok.Length
	if length <= 0 {
		length = len([]rune(tok.Literal))
	}
	if length <= 0 {
		length = 1
	}
	line := tok.Line
	if line <= 0 {
		line = 1
	}
	column := tok.Column
	if column <= 0 {
		column = 1
	}
	return Span{
		File:   file,
		Line:   line,
		Column: column,
		Length: length,
	}
}

// New builds a diagnostic with a span taken from tok.
func New(code Code, category Category, file string, tok token.Token, message, label string) Diagnostic {
	return Diagnostic{
		Code:     code,
		Category: category,
		Message:  message,
		Span:     SpanFromToken(file, tok),
		Label:    label,
	}
}

// Driver builds a diagnostic with no source caret.
func Driver(code Code, message string) Diagnostic {
	return Diagnostic{
		Code:     code,
		Category: CategoryDriver,
		Message:  message,
	}
}

// Lex builds a lex diagnostic at a source position.
func Lex(code Code, file string, line, column, length int, message, label string) Diagnostic {
	if length <= 0 {
		length = 1
	}
	return Diagnostic{
		Code:     code,
		Category: CategoryLex,
		Message:  message,
		Span: Span{
			File:   file,
			Line:   line,
			Column: column,
			Length: length,
		},
		Label: label,
	}
}

func (d Diagnostic) hasSpan() bool {
	return d.Span.File != "" && d.Span.Line > 0
}

func pluralErrors(n int) string {
	if n == 1 {
		return "error"
	}
	return "errors"
}

func abortLine(n int) string {
	return fmt.Sprintf("aborting due to %d previous %s", n, pluralErrors(n))
}
