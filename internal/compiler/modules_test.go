package compiler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosley/boq/internal/code"
	"github.com/bosley/boq/internal/object"
)

func TestCompileEnvLiteral(t *testing.T) {
	program := parse(`
let myObject = env({
  export n = 1;
});
`)
	comp := New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	bytecode := comp.Bytecode()
	if len(bytecode.Constants) != 3 {
		t.Fatalf("expected 3 constants, got %d", len(bytecode.Constants))
	}

	fn, ok := bytecode.Constants[2].(*object.CompiledFunction)
	if !ok {
		t.Fatalf("constant 2 is %T, want *object.CompiledFunction", bytecode.Constants[2])
	}
	if fn.NumLocals != 1 || fn.NumParameters != 0 {
		t.Fatalf("env function locals=%d params=%d, want 1 and 0", fn.NumLocals, fn.NumParameters)
	}

	expectedFn := concatInstructions([]code.Instructions{
		code.Make(code.OpConstant, 0),
		code.Make(code.OpSetLocal, 0),
		code.Make(code.OpConstant, 1),
		code.Make(code.OpGetLocalCell, 0),
		code.Make(code.OpFalse),
		code.Make(code.OpMakeEnv, 1),
		code.Make(code.OpReturnValue),
	})
	if err := testInstructions([]code.Instructions{expectedFn}, fn.Instructions); err != nil {
		t.Fatalf("env function instructions: %s", err)
	}

	expectedMain := []code.Instructions{
		code.Make(code.OpClosure, 2, 0),
		code.Make(code.OpCall, 0),
		code.Make(code.OpSetGlobal, 0),
	}
	if err := testInstructions(expectedMain, bytecode.Instructions); err != nil {
		t.Fatalf("main instructions: %s", err)
	}
}

func TestCompileMemberAccessAndAssign(t *testing.T) {
	program := parse(`
let myObject = env({
  export n = 1;
});
myObject.n;
myObject.n = 2;
`)
	comp := New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	ins := comp.Bytecode().Instructions.String()
	for _, op := range []string{"OpMember", "OpSetMember"} {
		if !strings.Contains(ins, op) {
			t.Fatalf("expected %s in instructions:\n%s", op, ins)
		}
	}
}

func TestCompileImportStatement(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mod.boq"), []byte("export n = 9;\n"), 0644); err != nil {
		t.Fatal(err)
	}

	program := parse(`import("mod.boq"); n;`)
	comp := NewWithDir(dir)
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	bytecode := comp.Bytecode()
	if len(bytecode.Pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(bytecode.Pages))
	}
	if len(bytecode.Pages[0].Exports) != 1 || bytecode.Pages[0].Exports[0].Name != "n" {
		t.Fatalf("unexpected page exports: %+v", bytecode.Pages[0].Exports)
	}

	expected := []code.Instructions{
		code.Make(code.OpImport, 0),
		code.Make(code.OpGetExport, 0),
		code.Make(code.OpSetGlobal, 0),
		code.Make(code.OpGetGlobal, 0),
		code.Make(code.OpPop),
	}
	if err := testInstructions(expected, bytecode.Instructions); err != nil {
		t.Fatalf("import instructions: %s", err)
	}
}

func TestCompileModuleErrors(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.boq"), []byte("let x = ;\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name    string
		input   string
		dir     string
		contain string
	}{
		{"export in if", `if (true) { export n = 1; }`, ".", "E0310"},
		{"return in env", `env({ return 1; })`, ".", "E0307"},
		{"assign builtin", `len = 1;`, ".", "E0303"},
		{"assign function name", `let f = func() { f = 1; };`, ".", "E0304"},
		{"missing import", `import("nope.boq");`, dir, "E0314"},
		{"import parse error", `import("bad.boq");`, dir, "E0315"},
		{"reexport", `export n = 1; export n = 2;`, ".", "E0311"},
		{"let then export", `let n = 1; export n = 2;`, ".", "E0311"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			err := NewWithDir(tt.dir).Compile(parse(tt.input))
			if err == nil {
				t.Fatalf("expected compile error for %q", tt.input)
			}
			if !strings.Contains(err.Error(), tt.contain) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.contain)
			}
		})
	}
}

func TestNewWithStateKeepsGlobals(t *testing.T) {
	symbolTable := NewSymbolTable()
	for i, v := range object.Builtins {
		symbolTable.DefineBuiltin(i, v.Name)
	}

	first := NewWithState(symbolTable, []object.Object{})
	if err := first.Compile(parse(`let x = 1;`)); err != nil {
		t.Fatalf("first compile: %s", err)
	}

	second := NewWithState(symbolTable, first.Bytecode().Constants)
	if err := second.Compile(parse(`x + 2;`)); err != nil {
		t.Fatalf("second compile: %s", err)
	}

	ins := second.Bytecode().Instructions.String()
	if !strings.Contains(ins, "OpGetGlobal 0") {
		t.Fatalf("expected persisted global lookup, got:\n%s", ins)
	}
}

func TestCompileUseStatement(t *testing.T) {
	comp := New()
	comp.SetModules([]string{"fs"})
	if err := comp.Compile(parse(`use("fs"); fs;`)); err != nil {
		t.Fatalf("compile: %s", err)
	}

	bytecode := comp.Bytecode()
	if len(bytecode.Modules) != 1 || bytecode.Modules[0] != "fs" {
		t.Fatalf("modules = %#v, want [fs]", bytecode.Modules)
	}

	expected := []code.Instructions{
		code.Make(code.OpGetModule, 0),
		code.Make(code.OpSetGlobal, 0),
		code.Make(code.OpGetGlobal, 0),
		code.Make(code.OpPop),
	}
	if err := testInstructions(expected, bytecode.Instructions); err != nil {
		t.Fatalf("use instructions: %s", err)
	}
}

func TestCompileUseErrors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		modules []string
		contain string
	}{
		{"unknown module", `use("fs");`, nil, "E0323"},
		{"use collision", "let fs = 1;\nuse(\"fs\");", []string{"fs"}, "E0324"},
		{"import native module", `import("fs");`, []string{"fs"}, "E0325"},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			comp := New()
			comp.SetModules(tt.modules)
			err := comp.Compile(parse(tt.input))
			if err == nil {
				t.Fatalf("expected compile error for %q", tt.input)
			}
			if !strings.Contains(err.Error(), tt.contain) {
				t.Fatalf("error %q does not contain %q", err.Error(), tt.contain)
			}
		})
	}
}

func TestImportedFileDoesNotInheritUse(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mod.boq"), []byte("export n = fs;\n"), 0644); err != nil {
		t.Fatal(err)
	}

	comp := NewWithDir(dir)
	comp.SetModules([]string{"fs"})
	err := comp.Compile(parse(`use("fs"); import("mod.boq");`))
	if err == nil {
		t.Fatal("expected imported file to reject unbound fs")
	}
	if !strings.Contains(err.Error(), "E0301") && !strings.Contains(err.Error(), "E0315") {
		t.Fatalf("error %q, want undefined fs in imported file", err.Error())
	}
}
