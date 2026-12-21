package boq

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceRunResult(t *testing.T) {
	prog := mustBuild(t, New().Source("add.boq", "1 + 2\n"))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if got := prog.Result(); got != "3" {
		t.Fatalf("result = %q, want 3", got)
	}
}

func TestFileRunResult(t *testing.T) {
	path := writeTempSource(t, "1 + 2\n")
	prog := mustBuild(t, New().File(path))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if got := prog.Result(); got != "3" {
		t.Fatalf("result = %q, want 3", got)
	}
}

func TestCompileSaveLoadRun(t *testing.T) {
	src := writeTempSource(t, "1 + 2\n")
	out := filepath.Join(t.TempDir(), "program.boqc")

	compiler := mustBuild(t, New().File(src))
	if err := compiler.Compile(); err != nil {
		t.Fatalf("compile: %s", err)
	}
	if err := compiler.Save(out); err != nil {
		t.Fatalf("save: %s", err)
	}

	loaded := mustBuild(t, New().BytecodeFile(out))
	if err := loaded.Run(); err != nil {
		t.Fatalf("run bytecode: %s", err)
	}
	if got := loaded.Result(); got != "3" {
		t.Fatalf("result = %q, want 3", got)
	}

	viaSuffix := mustBuild(t, New().File(out))
	if err := viaSuffix.Run(); err != nil {
		t.Fatalf("run file suffix: %s", err)
	}
	if got := viaSuffix.Result(); got != "3" {
		t.Fatalf("suffix result = %q, want 3", got)
	}
}

func TestParseError(t *testing.T) {
	prog := mustBuild(t, New().Source("bad.boq", "let x = ;\n"))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if ee.Kind != KindCompile {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindCompile)
	}
	if len(ee.Diagnostics) == 0 {
		t.Fatal("expected parse diagnostics")
	}
	if !strings.Contains(ee.Diagnostics[0].Code, "E") {
		t.Fatalf("diagnostic code = %q", ee.Diagnostics[0].Code)
	}

	var rendered bytes.Buffer
	ee.Render(&rendered, false, ee.Abort)
	if !strings.Contains(rendered.String(), "error[E") {
		t.Fatalf("rendered = %q", rendered.String())
	}
	if !strings.Contains(rendered.String(), "^") {
		t.Fatalf("rendered missing caret: %q", rendered.String())
	}
}

func TestCompileError(t *testing.T) {
	prog := mustBuild(t, New().Source("const.boq", "const x = 1;\nx = 2;\n"))
	err := prog.Run()
	ee := mustBoqError(t, err)
	if ee.Kind != KindCompile {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindCompile)
	}
	if len(ee.Diagnostics) == 0 {
		t.Fatal("expected compile diagnostics")
	}
	found := false
	for _, d := range ee.Diagnostics {
		if d.Code == "E0302" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("diagnostics = %#v, want E0302", ee.Diagnostics)
	}
}

func TestRuntimeError(t *testing.T) {
	prog := mustBuild(t, New().Source("arity.boq", "let sum = func(a, b) { a + b };\nsum();\n"))
	err := prog.Run()
	ee := mustBoqError(t, err)
	if ee.Kind != KindRuntime {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindRuntime)
	}
	if !strings.Contains(err.Error(), "vm error:") {
		t.Fatalf("error = %q, want vm error prefix", err.Error())
	}
	if !strings.Contains(err.Error(), "wrong number of arguments") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestMissingSourceFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.boq")
	prog := mustBuild(t, New().File(path))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if ee.Kind != KindCompile {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindCompile)
	}
	if !strings.Contains(ee.Error(), "source file not found") {
		t.Fatalf("error = %q", ee.Error())
	}
}

func TestMissingBytecodeFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.boqc")
	prog := mustBuild(t, New().BytecodeFile(path))
	err := prog.Run()
	ee := mustBoqError(t, err)
	if ee.Kind != KindLoad {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindLoad)
	}
	if !strings.Contains(ee.Error(), "file not found") {
		t.Fatalf("error = %q", ee.Error())
	}
}

func TestBuilderRequiresSingleInput(t *testing.T) {
	if _, err := New().Build(); err == nil {
		t.Fatal("expected empty builder to fail")
	}
	if _, err := New().File("a.boq").Source("b.boq", "1").Build(); err == nil {
		t.Fatal("expected multiple inputs to fail")
	}
}

func TestCompileBytecodeRejected(t *testing.T) {
	prog := mustBuild(t, New().BytecodeFile("program.boqc"))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if ee.Kind != KindConfig {
		t.Fatalf("kind = %s, want %s", ee.Kind, KindConfig)
	}
}

func mustBuild(t *testing.T, b *Builder) *Program {
	t.Helper()
	prog, err := b.Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	return prog
}

func mustBoqError(t *testing.T, err error) *Error {
	t.Helper()
	if err == nil {
		t.Fatal("expected error")
	}
	var ee *Error
	if !errors.As(err, &ee) {
		t.Fatalf("error type %T, want *boq.Error", err)
	}
	return ee
}

func writeTempSource(t *testing.T, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "program.boq")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatalf("write temp source: %s", err)
	}
	return path
}
