package boq

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStdlibFS(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	src := `
use("fs");
fs.write("` + path + `", "from-boq");
print(fs.read("` + path + `"));
print(fs.exists("` + path + `"));
`
	prog, err := New().Stdlib().Source("fs.boq", src).Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "from-boq" {
		t.Fatalf("file = %q", data)
	}
}

func TestUseWithoutStdlibFailsCompile(t *testing.T) {
	prog, err := New().Source("nofs.boq", `use("fs");`).Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	err = prog.Compile()
	if err == nil {
		t.Fatal("expected compile error without Stdlib")
	}
	if !strings.Contains(err.Error(), "E0323") && !strings.Contains(err.Error(), "unknown module") {
		t.Fatalf("error = %s", err)
	}
}

func TestCustomModule(t *testing.T) {
	prog, err := New().
		Source("demo.boq", "use(\"demo\");\nprint(demo.greet(\"josh\"));\n").
		Module("demo", map[string]any{
			"greet": func(name string) string { return "hello, " + name },
		}).
		Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if prog.Result() != "null" {
		t.Fatalf("result = %q", prog.Result())
	}
}

func TestDuplicateModuleRejected(t *testing.T) {
	_, err := New().
		Stdlib().
		Module("fs", map[string]any{"read": func(path string) string { return path }}).
		Source("dup.boq", `print(1);`).
		Build()
	if err == nil {
		t.Fatal("expected duplicate module error")
	}
}

func TestLoadedBytecodeNeedsModules(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "use.boq")
	if err := os.WriteFile(src, []byte("use(\"fs\");\nfs.exists(\".\");\n"), 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "use.boqc")

	compiled, err := New().Stdlib().File(src).Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	if err := compiled.Save(out); err != nil {
		t.Fatalf("save: %s", err)
	}

	loaded, err := New().File(out).Build()
	if err != nil {
		t.Fatalf("load build: %s", err)
	}
	err = loaded.Run()
	if err == nil {
		t.Fatal("expected unresolved module when host omitted fs")
	}
	if !strings.Contains(err.Error(), "unresolved module fs") {
		t.Fatalf("error = %s", err)
	}

	hosted, err := New().Stdlib().File(out).Build()
	if err != nil {
		t.Fatalf("hosted build: %s", err)
	}
	if err := hosted.Run(); err != nil {
		t.Fatalf("hosted run: %s", err)
	}
}

func TestLibraryCanUseFS(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "files")
	if err := os.MkdirAll(filepath.Join(libDir, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	lib := `library "files";
version "0.1.0";
author "test";

use("fs");

export exists = func(path) {
  return fs.exists(path);
};
`
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte(lib), 0644); err != nil {
		t.Fatal(err)
	}
	testSrc := `import("files");
if (!exists(".")) {
  print("missing");
}
`
	if err := os.WriteFile(filepath.Join(libDir, "tests", "exists.boq"), []byte(testSrc), 0644); err != nil {
		t.Fatal(err)
	}

	prog, err := New().Stdlib().Dir(libDir).Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	if err := prog.Run(); err != nil {
		t.Fatalf("library tests: %s", err)
	}
}

func TestLibraryNameConflictsWithNativeModule(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "fs")
	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}
	lib := `library "fs";
version "0.1.0";
author "test";
export n = 1;
`
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte(lib), 0644); err != nil {
		t.Fatal(err)
	}

	prog, err := New().Stdlib().Dir(libDir).Build()
	if err != nil {
		t.Fatalf("build: %s", err)
	}
	err = prog.Compile()
	if err == nil {
		t.Fatal("expected library name fs to conflict with native module")
	}
	if !strings.Contains(err.Error(), "conflicts with a native module") {
		t.Fatalf("error = %s", err)
	}
}
