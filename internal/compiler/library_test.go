package compiler_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/vm"
	"github.com/bosley/boq/parser"
)

func TestCompileLibraryRecordsExports(t *testing.T) {
	dir := t.TempDir()
	writeLibrary(t, dir)

	bc, err := compiler.CompileLibraryDir(dir)
	if err != nil {
		t.Fatalf("compile library: %s", err)
	}
	if bc.Kind != compiler.KindLibrary || bc.Name != "math" || bc.Version != "0.1.0" || bc.Author != "Boq" {
		t.Fatalf("metadata = %+v", bc)
	}
	if len(bc.Exports) != 1 || bc.Exports[0].Name != "add" {
		t.Fatalf("exports = %+v", bc.Exports)
	}
	if len(bc.Pages) == 0 || bc.Pages[0].Constants == nil {
		t.Fatal("expected source page with its own constants")
	}

	path := filepath.Join(dir, "math.boqc")
	if err := bc.Save(path); err != nil {
		t.Fatal(err)
	}
	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatal(err)
	}
	if loaded.Name != "math" || len(loaded.Exports) != 1 {
		t.Fatalf("loaded unit = %+v", loaded)
	}
}

func TestImportLibraryByName(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	writeLibrary(t, libDir)

	program, errs := parser.Parse(`import("math"); add(2, 3);`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	comp := compiler.NewWithDir(root)
	comp.SetLibraries(libs)
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}
	machine := vm.New(comp.Bytecode())
	if err := machine.Run(); err != nil {
		t.Fatalf("vm: %s", err)
	}
	got := machine.LastPoppedStackElement()
	if got.Inspect() != "5" {
		t.Fatalf("got %s", got.Inspect())
	}
}

func TestImportedExternsStayOnImportedPage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "host.boq"), []byte("extern greet;\nexport value = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	program, errs := parser.Parse(`import("host.boq");`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	comp := compiler.NewWithDir(dir)
	if err := comp.Compile(program); err != nil {
		t.Fatalf("compile: %s", err)
	}
	bc := comp.Bytecode()
	if len(bc.Externs) != 0 {
		t.Fatalf("root externs = %#v, want none", bc.Externs)
	}
	if len(bc.Pages) != 1 || len(bc.Pages[0].Externs) != 1 || bc.Pages[0].Externs[0] != "greet" {
		t.Fatalf("page externs = %+v", bc.Pages)
	}
}

func TestImportLibraryRequiresExplicitPath(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	writeLibrary(t, libDir)

	program, errs := parser.Parse(`import("math"); add(2, 3);`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	comp := compiler.NewWithDir(root)
	if err := comp.Compile(program); err == nil {
		t.Fatal("expected import without a library path to fail")
	}
}

func writeLibrary(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "add.boq"), []byte("export add = func(a, b) { return a + b; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	src := "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"add.boq\");\nexport add = add;\n"
	if err := os.WriteFile(filepath.Join(dir, "lib.boq"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}
}
