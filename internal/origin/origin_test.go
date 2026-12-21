package origin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/vm"
)

func TestFromFileMissing(t *testing.T) {
	originator := FromFile(filepath.Join(t.TempDir(), "missing.boq"))

	if originator.Ready() {
		t.Fatal("expected missing file to be not ready")
	}

	if ast := originator.Ast(); ast != nil {
		t.Fatal("expected nil AST for missing file")
	}
	if len(originator.Errors()) == 0 {
		t.Fatal("expected load errors for missing file")
	}

	originator.Reset()
	if len(originator.Errors()) != 0 {
		t.Fatalf("expected Reset to clear errors, got %v", originator.Errors())
	}

	bytecode := originator.Bytecode()
	if len(originator.Errors()) == 0 {
		t.Fatal("expected Bytecode to record load errors for missing file")
	}
	if len(bytecode.Instructions) != 0 {
		t.Fatal("expected empty bytecode for missing file")
	}
}

func TestFromFileParseError(t *testing.T) {
	path := writeTempSource(t, "let x = ;\n")
	originator := FromFile(path)

	if !originator.Ready() {
		t.Fatal("expected existing file to be ready")
	}

	if ast := originator.Ast(); ast != nil {
		t.Fatal("expected nil AST for parse error")
	}
	if len(originator.Errors()) == 0 {
		t.Fatal("expected parse errors")
	}

	originator.Reset()
	bytecode := originator.Bytecode()
	if len(originator.Errors()) == 0 {
		t.Fatal("expected Bytecode to record parse errors")
	}
	if len(bytecode.Instructions) != 0 {
		t.Fatal("expected empty bytecode for parse error")
	}
}

func TestFromFileBytecode(t *testing.T) {
	path := writeTempSource(t, "1 + 2\n")
	originator := FromFile(path)

	if !originator.Ready() {
		t.Fatal("expected existing file to be ready")
	}

	program := originator.Ast()
	if program == nil {
		t.Fatalf("expected AST, got errors %v", originator.Errors())
	}
	if len(originator.Errors()) != 0 {
		t.Fatalf("expected no errors, got %v", originator.Errors())
	}

	originator.Reset()
	bytecode := originator.Bytecode()
	if len(originator.Errors()) != 0 {
		t.Fatalf("expected no compile errors, got %v", originator.Errors())
	}
	if len(bytecode.Instructions) == 0 {
		t.Fatal("expected compiled instructions")
	}

	machine := vm.New(&bytecode)
	if err := machine.Run(); err != nil {
		t.Fatalf("vm error: %s", err)
	}

	result := machine.LastPoppedStackElement()
	if result == nil || result.Inspect() != "3" {
		t.Fatalf("expected 3, got %v", result)
	}
}

func TestFromFileCompileError(t *testing.T) {
	path := writeTempSource(t, "const x = 1;\nx = 2;\n")
	originator := FromFile(path)
	originator.Reset()

	bytecode := originator.Bytecode()
	if len(originator.Errors()) == 0 {
		t.Fatal("expected compile errors")
	}
	if len(bytecode.Instructions) != 0 {
		t.Fatal("expected empty bytecode for compile error")
	}
}

func TestFromLineCompileError(t *testing.T) {
	originator := FromLine("const x = 1; x = 2;")
	bytecode := originator.Bytecode()
	if len(originator.Errors()) == 0 {
		t.Fatal("expected compile errors")
	}
	if len(bytecode.Instructions) != 0 {
		t.Fatal("expected empty bytecode for compile error")
	}
}

func TestFromLine(t *testing.T) {
	empty := FromLine("")
	if empty.Ready() {
		t.Fatal("expected empty line to be not ready")
	}

	bad := FromLine("let x = ;")
	if !bad.Ready() {
		t.Fatal("expected non-empty line to be ready")
	}
	if ast := bad.Ast(); ast != nil {
		t.Fatal("expected nil AST for parse error")
	}
	if len(bad.Errors()) == 0 {
		t.Fatal("expected parse errors")
	}
	bad.Reset()
	if len(bad.Errors()) != 0 {
		t.Fatalf("expected Reset to clear errors, got %v", bad.Errors())
	}

	good := FromLine("1 + 2")
	bytecode := good.Bytecode()
	if len(good.Errors()) != 0 {
		t.Fatalf("expected no errors, got %v", good.Errors())
	}
	if len(bytecode.Instructions) == 0 {
		t.Fatal("expected compiled instructions")
	}
}

func writeTempSource(t *testing.T, src string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "program.boq")
	if err := os.WriteFile(path, []byte(src), 0644); err != nil {
		t.Fatalf("write temp source: %s", err)
	}
	return path
}
