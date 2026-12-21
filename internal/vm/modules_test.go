package vm

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/stdlib"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

func TestEnvPrivateExportAndMembers(t *testing.T) {
	input := `
let prefix = "hi";
let myObject = env({
  let name = "This is a name";
  let someFunction = func() { return prefix; };
  export somethingElse = "this is mutable externally";
  export setName = func(n) { name = n; };
  export getName = func() { return name; };
  export greet = func() { return someFunction(); };
  export const PI = 3;
});
myObject.setName("josh");
myObject.somethingElse = "changed";
myObject.getName() + " " + myObject.somethingElse + " " + myObject.greet();
`
	got := runModuleVM(t, input, ".")
	if got.Inspect() != "josh changed hi" {
		t.Fatalf("got %s", got.Inspect())
	}
}

func TestEnvPrivateMemberError(t *testing.T) {
	input := `
let myObject = env({
  let someFunction = func() { return 1; };
  export ok = 1;
});
myObject.someFunction();
`
	err := runModuleVMError(t, input, ".")
	if err == nil {
		t.Fatal("expected error reading private member")
	}
}

func TestEnvConstMemberError(t *testing.T) {
	input := `
let myObject = env({
  export const PI = 3;
});
myObject.PI = 4;
`
	err := runModuleVMError(t, input, ".")
	if err == nil {
		t.Fatal("expected error assigning const member")
	}
}

func TestImportLiftsExports(t *testing.T) {
	dir := t.TempDir()
	writeModuleFile(t, dir, "some_file.boq", `
export myObject = env({
  let name = "This is a name";
  export setName = func(n) { name = n; };
  export getName = func() { return name; };
});
`)
	input := `
import("some_file.boq");
myObject.setName("josh");
myObject.getName();
`
	got := runModuleVM(t, input, dir)
	if got.Inspect() != "josh" {
		t.Fatalf("got %s", got.Inspect())
	}
}

func TestImportIsolationAndCollision(t *testing.T) {
	dir := t.TempDir()
	writeModuleFile(t, dir, "iso.boq", `
export read = func() { return secret; };
`)
	if err := compileModuleSource(t, `
let secret = 1;
import("iso.boq");
`, dir); err == nil {
		t.Fatal("expected isolated import to reject importer names")
	}

	writeModuleFile(t, dir, "collide.boq", `
export n = 1;
`)
	if err := compileModuleSource(t, `
let n = 2;
import("collide.boq");
`, dir); err == nil {
		t.Fatal("expected import collision")
	}
}

func TestNestedAndCircularImport(t *testing.T) {
	dir := t.TempDir()
	writeModuleFile(t, dir, "inner.boq", `
export n = 7;
`)
	writeModuleFile(t, dir, "outer.boq", `
import("inner.boq");
export value = n;
`)
	got := runModuleVM(t, `
import("outer.boq");
value;
`, dir)
	integer, ok := got.(*object.Integer)
	if !ok || integer.Value != 7 {
		t.Fatalf("nested import got %v", got)
	}

	writeModuleFile(t, dir, "a.boq", `import("b.boq"); export a = 1;`)
	writeModuleFile(t, dir, "b.boq", `import("a.boq"); export b = 2;`)
	if err := compileModuleSource(t, `import("a.boq");`, dir); err == nil {
		t.Fatal("expected circular import error")
	}
}

func TestBundledBytecodeImport(t *testing.T) {
	dir := t.TempDir()
	writeModuleFile(t, dir, "mod.boq", `export n = 9;`)
	program := parseModule(t, `import("mod.boq"); n;`)
	comp := compiler.NewWithDir(dir)
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	path := filepath.Join(dir, "main.boqc")
	if err := comp.Bytecode().Save(path); err != nil {
		t.Fatalf("save: %s", err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %s", err)
	}
	if len(loaded.Pages) != 1 {
		t.Fatalf("expected 1 page, got %d", len(loaded.Pages))
	}

	machine := New(&loaded)
	if err := machine.Run(); err != nil {
		t.Fatalf("vm: %s", err)
	}
	got := machine.LastPoppedStackElement()
	integer, ok := got.(*object.Integer)
	if !ok || integer.Value != 9 {
		t.Fatalf("bundled import got %v", got)
	}
}

func TestUseFSGetModule(t *testing.T) {
	program := parseModule(t, `use("fs"); fs.exists(".");`)
	comp := compiler.New()
	comp.SetModules(stdlib.Names())
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	machine := NewWithModules(comp.Bytecode(), stdlib.Modules())
	if err := machine.Run(); err != nil {
		t.Fatalf("vm: %s", err)
	}
	got, ok := machine.LastPoppedStackElement().(*object.Boolean)
	if !ok || !got.Value {
		t.Fatalf("got %v", machine.LastPoppedStackElement())
	}
}

func TestUseFSUnresolvedWithoutHost(t *testing.T) {
	program := parseModule(t, `use("fs");`)
	comp := compiler.New()
	comp.SetModules(stdlib.Names())
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	machine := New(comp.Bytecode())
	err := machine.Run()
	if err == nil {
		t.Fatal("expected unresolved module")
	}
	if !strings.Contains(err.Error(), "unresolved module fs") {
		t.Fatalf("error = %s", err)
	}
}

func runModuleVM(t *testing.T, input, dir string) object.Object {
	t.Helper()
	program := parseModule(t, input)
	comp := compiler.NewWithDir(dir)
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}
	machine := New(comp.Bytecode())
	if err := machine.Run(); err != nil {
		t.Fatalf("vm: %s", err)
	}
	return machine.LastPoppedStackElement()
}

func runModuleVMError(t *testing.T, input, dir string) error {
	t.Helper()
	program := parseModule(t, input)
	comp := compiler.NewWithDir(dir)
	if err := comp.Compile(program); err != nil {
		return err
	}
	machine := New(comp.Bytecode())
	return machine.Run()
}

func compileModuleSource(t *testing.T, input, dir string) error {
	t.Helper()
	program := parseModule(t, input)
	comp := compiler.NewWithDir(dir)
	return comp.Compile(program)
}

func parseModule(t *testing.T, input string) *ast.RootNode {
	t.Helper()
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	return program
}

func writeModuleFile(t *testing.T, dir, name, src string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); err != nil {
		t.Fatalf("write %s: %s", name, err)
	}
}
