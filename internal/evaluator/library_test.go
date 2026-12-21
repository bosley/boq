package evaluator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/parser"
)

func TestEvalImportLibraryByName(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "libs", "math")
	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "add.boq"), []byte("export add = func(a, b) { return a + b; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	src := "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"add.boq\");\nexport add = add;\n"
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	program, errs := parser.Parse(`import("math"); add(2, 3);`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	libs, err := project.LoadLibrarySet([]string{libDir})
	if err != nil {
		t.Fatal(err)
	}
	got := EvalWithLibraries(program, object.NewEnvironment(), root, libs)
	if isError(got) {
		t.Fatalf("eval: %s", got.Inspect())
	}
	if got.Inspect() != "5" {
		t.Fatalf("got %s", got.Inspect())
	}
}

func TestEvalUnknownLibrary(t *testing.T) {
	program, errs := parser.Parse(`import("math");`)
	if len(errs) > 0 {
		t.Fatalf("parse: %v", errs)
	}
	got := EvalWithLibraries(program, object.NewEnvironment(), t.TempDir(), nil)
	if !isError(got) {
		t.Fatal("expected unknown library error")
	}
}

func TestEvalLibraryCycle(t *testing.T) {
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
	got := EvalWithLibraries(program, object.NewEnvironment(), root, libs)
	if !isError(got) {
		t.Fatal("expected library cycle")
	}
}
