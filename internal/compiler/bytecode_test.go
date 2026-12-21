package compiler_test

import (
	"encoding/gob"
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/code"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/vm"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

func TestBytecodeSaveLoadRoundTrip(t *testing.T) {
	program := parseProgram(t, `let x = 1 + 2; x`)
	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	original := comp.Bytecode()
	path := filepath.Join(t.TempDir(), "program.boqc")
	if err := original.Save(path); err != nil {
		t.Fatalf("save: %s", err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %s", err)
	}

	if len(loaded.Instructions) != len(original.Instructions) {
		t.Fatalf("instructions length: got %d, want %d", len(loaded.Instructions), len(original.Instructions))
	}
	for i := range original.Instructions {
		if loaded.Instructions[i] != original.Instructions[i] {
			t.Fatalf("instruction %d: got %d, want %d", i, loaded.Instructions[i], original.Instructions[i])
		}
	}
	if len(loaded.Constants) != len(original.Constants) {
		t.Fatalf("constants length: got %d, want %d", len(loaded.Constants), len(original.Constants))
	}
	if loaded.NumLocals != original.NumLocals {
		t.Fatalf("locals: got %d, want %d", loaded.NumLocals, original.NumLocals)
	}

	machine := vm.New(&loaded)
	if err := machine.Run(); err != nil {
		t.Fatalf("vm error: %s", err)
	}

	result := machine.LastPoppedStackElement()
	integer, ok := result.(*object.Integer)
	if !ok {
		t.Fatalf("expected integer result, got %T (%v)", result, result)
	}
	if integer.Value != 3 {
		t.Fatalf("expected 3, got %d", integer.Value)
	}
}

func TestBytecodeSaveLoadFloatRoundTrip(t *testing.T) {
	program := parseProgram(t, `let x = 1.5 + 2.5; x`)
	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	original := comp.Bytecode()
	path := filepath.Join(t.TempDir(), "program.boqc")
	if err := original.Save(path); err != nil {
		t.Fatalf("save: %s", err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %s", err)
	}

	machine := vm.New(&loaded)
	if err := machine.Run(); err != nil {
		t.Fatalf("vm error: %s", err)
	}

	result := machine.LastPoppedStackElement()
	floatObj, ok := result.(*object.Float)
	if !ok {
		t.Fatalf("expected float result, got %T (%v)", result, result)
	}
	if floatObj.Value != 4.0 {
		t.Fatalf("expected 4.0, got %f", floatObj.Value)
	}
}

func TestBytecodeLoadMissing(t *testing.T) {
	var loaded compiler.Bytecode
	err := loaded.Load(filepath.Join(t.TempDir(), "missing.boqc"))
	if err == nil {
		t.Fatal("expected error loading missing bytecode")
	}
}

func TestBytecodeLoadLegacyWithoutUnitFields(t *testing.T) {
	program := parseProgram(t, `let x = 1 + 2; x`)
	comp := compiler.New()
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}
	original := comp.Bytecode()

	path := filepath.Join(t.TempDir(), "legacy.boqc")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := gob.NewEncoder(file)
	if err := enc.Encode(original.Instructions); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode(original.Constants); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load legacy: %s", err)
	}
	if loaded.NumLocals != 0 || loaded.Pages != nil || loaded.Exports != nil || loaded.Modules != nil {
		t.Fatalf("legacy defaults = %+v", loaded)
	}

	machine := vm.New(&loaded)
	if err := machine.Run(); err != nil {
		t.Fatalf("vm error: %s", err)
	}
	integer, ok := machine.LastPoppedStackElement().(*object.Integer)
	if !ok || integer.Value != 3 {
		t.Fatalf("expected 3, got %v", machine.LastPoppedStackElement())
	}
}

func TestBytecodeLoadLegacyPageWithoutConstants(t *testing.T) {
	type legacyPage struct {
		Instructions code.Instructions
		NumLocals    int
		Exports      []compiler.Export
	}

	path := filepath.Join(t.TempDir(), "legacy-page.boqc")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	enc := gob.NewEncoder(file)
	if err := enc.Encode(code.Instructions{}); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode([]object.Object{}); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode(0); err != nil {
		t.Fatal(err)
	}
	if err := enc.Encode([]legacyPage{{Instructions: code.Instructions{}, NumLocals: 0}}); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load legacy page: %s", err)
	}
	if len(loaded.Pages) != 1 {
		t.Fatalf("pages = %d", len(loaded.Pages))
	}
	if loaded.Pages[0].Constants != nil {
		t.Fatal("expected legacy page to keep a nil constant pool")
	}
}

func TestBytecodeSaveLoadModules(t *testing.T) {
	program := parseProgram(t, `use("fs");`)
	comp := compiler.New()
	comp.SetModules([]string{"fs"})
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}

	original := comp.Bytecode()
	path := filepath.Join(t.TempDir(), "modules.boqc")
	if err := original.Save(path); err != nil {
		t.Fatalf("save: %s", err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %s", err)
	}
	if len(loaded.Modules) != 1 || loaded.Modules[0] != "fs" {
		t.Fatalf("modules = %#v, want [fs]", loaded.Modules)
	}
}

func parseProgram(t *testing.T, input string) *ast.RootNode {
	t.Helper()
	p := parser.New(lexer.New(input))
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	return program
}
