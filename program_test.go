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

func TestDirAndLibraryRun(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "math")
	appDir := filepath.Join(root, "app")
	if err := os.MkdirAll(filepath.Join(libDir, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		filepath.Join(libDir, "lib.boq"):          "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport add = func(a, b) { return a + b; };\n",
		filepath.Join(libDir, "tests", "add.boq"): "import(\"math\");\nprint(add(2, 3));\n",
		filepath.Join(appDir, "app.boq"):          "app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"math\");\nprint(add(2, 3));\n",
	}
	for path, src := range files {
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatal(err)
		}
	}

	lib := mustBuild(t, New().Dir(libDir))
	if err := lib.Run(); err != nil {
		t.Fatalf("library run: %s", err)
	}

	app := mustBuild(t, New().Dir(appDir).Library(libDir))
	if err := app.Compile(); err != nil {
		t.Fatalf("app compile: %s", err)
	}
	if app.Artifact() == "" {
		t.Fatal("expected app artifact path")
	}
	if err := app.Run(); err != nil {
		t.Fatalf("app run: %s", err)
	}
}

func TestFileLibraryRun(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "math")
	if err := os.MkdirAll(libDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(libDir, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport add = func(a, b) { return a + b; };\n"), 0644); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "use.boq")
	if err := os.WriteFile(src, []byte("import(\"math\");\nadd(2, 3);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	prog := mustBuild(t, New().File(src).Library(libDir))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if got := prog.Result(); got != "5" {
		t.Fatalf("result = %q, want 5", got)
	}
}

func TestFileLibraryUnknown(t *testing.T) {
	src := writeTempSource(t, "import(\"math\");\n")
	prog := mustBuild(t, New().File(src))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if !hasCode(ee, "E0319") {
		t.Fatalf("diagnostics = %+v, want E0319", ee.Diagnostics)
	}
	if hasCode(ee, "E0315") {
		t.Fatalf("library import should not wrap as E0315: %+v", ee.Diagnostics)
	}
}

func TestDirMissingMetadataKeepsE0317(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.boq"), []byte("app \"demo\";\nprint(1);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	prog := mustBuild(t, New().Dir(dir))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if !hasCode(ee, "E0317") {
		t.Fatalf("diagnostics = %+v, want E0317", ee.Diagnostics)
	}
}

func TestDirUnknownLibraryKeepsE0319(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"math\");\n"), 0644); err != nil {
		t.Fatal(err)
	}
	prog := mustBuild(t, New().Dir(dir))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if !hasCode(ee, "E0319") {
		t.Fatalf("diagnostics = %+v, want E0319", ee.Diagnostics)
	}
}

func TestLibraryTestFailureKeepsInnerDiagnostic(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tests", "bad.boq"), []byte("print(missing);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	prog := mustBuild(t, New().Dir(dir))
	err := prog.Run()
	ee := mustBoqError(t, err)
	if !hasCode(ee, "E0009") || !hasCode(ee, "E0301") {
		t.Fatalf("diagnostics = %+v, want E0301 and E0009", ee.Diagnostics)
	}
}

func hasCode(ee *Error, code string) bool {
	for _, d := range ee.Diagnostics {
		if d.Code == code {
			return true
		}
	}
	return false
}

func TestDirCompileKeepsDiagnostics(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nlet x = ;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	prog := mustBuild(t, New().Dir(dir))
	err := prog.Compile()
	ee := mustBoqError(t, err)
	if len(ee.Diagnostics) == 0 || ee.Diagnostics[0].Code != "E0202" {
		t.Fatalf("diagnostics = %+v", ee.Diagnostics)
	}
}

func TestVerboseWritesStages(t *testing.T) {
	path := writeTempSource(t, "print(1);\n")
	var buf bytes.Buffer
	prog := mustBuild(t, New().File(path).Verbose(&buf))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	got := buf.String()
	for _, want := range []string{"source file", "parse", "compile", "run"} {
		if !strings.Contains(got, want) {
			t.Fatalf("verbose output %q missing %q", got, want)
		}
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
