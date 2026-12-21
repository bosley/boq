package diag

import (
	"bytes"
	"strings"
	"testing"

	"github.com/bosley/boq/token"
)

func TestRenderCompileError(t *testing.T) {
	src := "const x = 1;\nx = 2;\n"
	d := Diagnostic{
		Code:     E0302,
		Category: CategoryCompile,
		Message:  "cannot assign to const `x`",
		Span:     Span{File: "program.boq", Line: 2, Column: 1, Length: 1},
		Label:    "`x` is constant",
	}

	var buf bytes.Buffer
	Render(&buf, []Diagnostic{d}, map[string]string{"program.boq": src}, false, true)
	got := buf.String()

	want := strings.Join([]string{
		"error[E0302]: cannot assign to const `x`",
		"  --> program.boq:2:1",
		"   |",
		" 1 | const x = 1;",
		" 2 | x = 2;",
		"   | ^ `x` is constant",
		"",
		"aborting due to 1 previous error",
		"",
	}, "\n")
	if got != want {
		t.Fatalf("render mismatch\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderDriverError(t *testing.T) {
	var buf bytes.Buffer
	Render(&buf, []Diagnostic{Driver(E0001, "source file not found: missing.boq")}, nil, false, false)
	got := buf.String()
	want := "error[E0001]: source file not found: missing.boq\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRenderColorContainsANSI(t *testing.T) {
	d := New(E0202, CategoryParse, "in.boq", token.Token{Literal: ";", Line: 1, Column: 9, Length: 1}, "expected expression", "expected an expression")
	var buf bytes.Buffer
	Render(&buf, []Diagnostic{d}, map[string]string{"in.boq": "let x = ;\n"}, true, false)
	got := buf.String()
	if !strings.Contains(got, "\x1b[") {
		t.Fatalf("expected ANSI color, got %q", got)
	}
	if !strings.Contains(got, "error") || !strings.Contains(got, "E0202") {
		t.Fatalf("colored output missing header: %q", got)
	}
}

func TestFromErrorList(t *testing.T) {
	err := Errors{Driver(E0002, "compile requires a source file")}
	got := FromError(err)
	if len(got) != 1 || got[0].Code != E0002 {
		t.Fatalf("FromError = %#v", got)
	}
}
