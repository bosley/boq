package repl

import (
	"bytes"
	"strings"
	"testing"
)

func TestREPLPersistsBindingsAndRecoversFromParseError(t *testing.T) {
	in := strings.NewReader(strings.Join([]string{
		"let x = 1;",
		"let x = ;",
		"x + 2;",
		"",
	}, "\n"))

	var out bytes.Buffer
	Start(in, &out)
	got := out.String()

	if !strings.Contains(got, "1\n") {
		t.Fatalf("expected first line to print 1, got %q", got)
	}
	if !strings.Contains(got, "error[E") {
		t.Fatalf("expected parse error output, got %q", got)
	}
	if !strings.Contains(got, "3\n") {
		t.Fatalf("expected persisted binding to print 3, got %q", got)
	}
}

func TestREPLUseFS(t *testing.T) {
	in := strings.NewReader("use(\"fs\");\nfs.exists(\".\");\n")
	var out bytes.Buffer
	Start(in, &out)
	got := out.String()
	if !strings.Contains(got, "true") {
		t.Fatalf("expected fs.exists to print true, got %q", got)
	}
}
