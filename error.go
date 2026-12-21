package boq

import (
	"fmt"
	"io"
	"os"

	"github.com/bosley/boq/internal/diag"
)

// Kind classifies a Boq failure.
type Kind string

const (
	// KindConfig is a builder or program usage error.
	KindConfig Kind = "config"
	// KindCompile is a lex, parse, or compile diagnostic failure.
	KindCompile Kind = "compile"
	// KindLoad is a bytecode file read or decode failure.
	KindLoad Kind = "load"
	// KindRuntime is a VM failure while running a program.
	KindRuntime Kind = "runtime"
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
	Code     string
	Category string
	Message  string
	Span     Span
	Label    string
	Notes    []string
}

// Error is a public Boq failure. Compile errors carry diagnostics and
// sources so a host can render the same snippets as the CLI.
type Error struct {
	Kind        Kind
	Message     string
	Abort       bool
	Diagnostics []Diagnostic
	Sources     map[string]string
}

// Error formats the failure for logs and CLI output.
func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Kind == KindRuntime && e.Message != "" {
		return "vm error: " + e.Message
	}
	if e.Message != "" {
		return e.Message
	}
	if len(e.Diagnostics) == 1 {
		return diagnosticError(e.Diagnostics[0])
	}
	if len(e.Diagnostics) > 1 {
		return fmt.Sprintf("%d diagnostics", len(e.Diagnostics))
	}
	return "boq error"
}

// Render writes compile diagnostics in the CLI rustc layout. Runtime and load
// errors write Message as a single line.
func (e *Error) Render(w io.Writer, color bool, abort bool) {
	if e == nil {
		return
	}
	if len(e.Diagnostics) > 0 {
		diag.Render(w, toInternalDiagnostics(e.Diagnostics), e.Sources, color, abort)
		return
	}
	if e.Message != "" {
		fmt.Fprintln(w, e.Error())
	}
}

// ColorEnabled reports whether ANSI color should be used for f.
func ColorEnabled(f *os.File) bool {
	return diag.ColorEnabled(f)
}

func diagnosticError(d Diagnostic) string {
	if d.Code == "" {
		return d.Message
	}
	return d.Code + ": " + d.Message
}

func configError(message string) *Error {
	return &Error{Kind: KindConfig, Message: message}
}

func compileError(message string, diags []diag.Diagnostic, sources map[string]string, abort bool) *Error {
	return &Error{
		Kind:        KindCompile,
		Message:     message,
		Abort:       abort,
		Diagnostics: fromInternalDiagnostics(diags),
		Sources:     sources,
	}
}

func loadError(message string) *Error {
	return &Error{Kind: KindLoad, Message: message}
}

func runtimeError(err error) *Error {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	return &Error{Kind: KindRuntime, Message: msg}
}

func fromInternalDiagnostics(diags []diag.Diagnostic) []Diagnostic {
	if len(diags) == 0 {
		return nil
	}
	out := make([]Diagnostic, len(diags))
	for i, d := range diags {
		notes := append([]string(nil), d.Notes...)
		out[i] = Diagnostic{
			Code:     string(d.Code),
			Category: string(d.Category),
			Message:  d.Message,
			Span: Span{
				File:   d.Span.File,
				Line:   d.Span.Line,
				Column: d.Span.Column,
				Length: d.Span.Length,
			},
			Label: d.Label,
			Notes: notes,
		}
	}
	return out
}

func toInternalDiagnostics(diags []Diagnostic) []diag.Diagnostic {
	if len(diags) == 0 {
		return nil
	}
	out := make([]diag.Diagnostic, len(diags))
	for i, d := range diags {
		notes := append([]string(nil), d.Notes...)
		out[i] = diag.Diagnostic{
			Code:     diag.Code(d.Code),
			Category: diag.Category(d.Category),
			Message:  d.Message,
			Span: diag.Span{
				File:   d.Span.File,
				Line:   d.Span.Line,
				Column: d.Span.Column,
				Length: d.Span.Length,
			},
			Label: d.Label,
			Notes: notes,
		}
	}
	return out
}
