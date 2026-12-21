package compiler_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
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
	err := comp.Compile(program)
	if err == nil {
		t.Fatal("expected import without a library path to fail")
	}
	if !hasDiag(err, "E0319") {
		t.Fatalf("diagnostics = %v, want E0319", err)
	}
	if hasDiag(err, "E0315") {
		t.Fatalf("library import should not wrap as E0315: %v", err)
	}
}

func TestLibraryEntryDiagnostics(t *testing.T) {
	cases := []struct {
		name string
		src  string
		code string
	}{
		{"missing metadata", "library \"math\";\nexport n = 1;\n", "E0317"},
		{"duplicate library", "library \"math\";\nlibrary \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n", "E0316"},
		{"no exports", "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nlet n = 1;\n", "E0318"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "lib.boq"), []byte(tt.src), 0644); err != nil {
				t.Fatal(err)
			}
			_, err := compiler.CompileLibraryDir(dir)
			if err == nil {
				t.Fatal("expected compile error")
			}
			if !hasDiag(err, tt.code) {
				t.Fatalf("diagnostics = %v, want %s", err, tt.code)
			}
		})
	}
}

func TestDirectiveOutsideEntry(t *testing.T) {
	program, errs := parser.Parse(`library "math";`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	err := compiler.New().Compile(program)
	if err == nil {
		t.Fatal("expected library directive outside lib.boq to fail")
	}
	if !hasDiag(err, "E0316") {
		t.Fatalf("diagnostics = %v, want E0316", err)
	}
}

func TestLibraryCycleAndNameMismatch(t *testing.T) {
	root := t.TempDir()
	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	if err := os.MkdirAll(aDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(bDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aDir, "lib.boq"), []byte("library \"a\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"b\");\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bDir, "lib.boq"), []byte("library \"b\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"a\");\nexport m = 2;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{aDir, bDir})
	if err != nil {
		t.Fatal(err)
	}
	program, errs := parser.Parse(`import("a");`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	comp := compiler.NewWithDir(root)
	comp.SetLibraries(libs)
	err = comp.Compile(program)
	if err == nil {
		t.Fatal("expected library cycle")
	}
	if !hasDiag(err, "E0321") {
		t.Fatalf("diagnostics = %v, want E0321", err)
	}

	mismatch := compiler.NewWithDir(root)
	mismatch.SetLibraryLoader(wrongNameLoader{})
	err = mismatch.Compile(program)
	if err == nil {
		t.Fatal("expected name mismatch")
	}
	if !hasDiag(err, "E0320") {
		t.Fatalf("diagnostics = %v, want E0320", err)
	}
}

func TestLibraryImportsLibrary(t *testing.T) {
	root := t.TempDir()
	coreDir := filepath.Join(root, "core")
	wrapDir := filepath.Join(root, "wrap")
	if err := os.MkdirAll(coreDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wrapDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(coreDir, "lib.boq"), []byte("library \"core\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport add = func(a, b) { return a + b; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wrapDir, "lib.boq"), []byte("library \"wrap\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"core\");\nexport plus = add;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{coreDir, wrapDir})
	if err != nil {
		t.Fatal(err)
	}
	program, errs := parser.Parse(`import("wrap"); plus(2, 3);`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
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
	if got := machine.LastPoppedStackElement().Inspect(); got != "5" {
		t.Fatalf("got %s", got)
	}
}

func TestLibraryCompileFailureUsesE0322(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "math")
	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = missing;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	program, errs := parser.Parse(`import("math");`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	comp := compiler.NewWithDir(root)
	comp.SetLibraries(libs)
	err = comp.Compile(program)
	if err == nil {
		t.Fatal("expected library compile failure")
	}
	if !hasDiag(err, "E0322") || !hasDiag(err, "E0301") {
		t.Fatalf("diagnostics = %v, want E0301 and E0322", err)
	}
	if hasDiag(err, "E0315") {
		t.Fatalf("library import should not wrap as E0315: %v", err)
	}
}

type wrongNameLoader struct{}

func (wrongNameLoader) LoadLibrary(name string) (*compiler.Bytecode, error) {
	return &compiler.Bytecode{Kind: compiler.KindLibrary, Name: "other", Exports: []compiler.Export{{Name: "n"}}}, nil
}

func hasDiag(err error, code string) bool {
	var unit *compiler.UnitCompileError
	if errors.As(err, &unit) {
		err = unit.Err
	}
	for _, d := range diag.FromError(err) {
		if string(d.Code) == code {
			return true
		}
	}
	return false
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
