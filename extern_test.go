package boq

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosley/boq/internal/evaluator"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/parser"
)

func TestExternTypedFunctionAndValue(t *testing.T) {
	src := `
extern greet;
extern appName;
print(greet("josh"));
print(appName);
appName
`
	stdout, result, err := runHosted(t, src, map[string]any{
		"greet": func(name string) string {
			return "hello, " + name
		},
		"appName": "interop",
	})
	if err != nil {
		t.Fatalf("run: %s", err)
	}
	if stdout != "hello, josh\ninterop\n" {
		t.Fatalf("stdout = %q", stdout)
	}
	if result != "interop" {
		t.Fatalf("result = %q", result)
	}

	evalOut, evalInspect, evalErr := evalHosted(t, src, map[string]any{
		"greet": func(name string) string {
			return "hello, " + name
		},
		"appName": "interop",
	})
	if evalErr != "" {
		t.Fatalf("eval: %s", evalErr)
	}
	if evalOut != stdout {
		t.Fatalf("eval stdout = %q, vm stdout = %q", evalOut, stdout)
	}
	if evalInspect != result {
		t.Fatalf("eval inspect = %q, vm result = %q", evalInspect, result)
	}
}

func TestExternMissingAtRun(t *testing.T) {
	src := "extern greet;\ngreet(\"josh\");\n"
	_, _, err := runHosted(t, src, nil)
	if err == nil {
		t.Fatal("expected unresolved extern")
	}
	if !strings.Contains(err.Error(), "unresolved extern greet") {
		t.Fatalf("error = %q", err.Error())
	}

	_, _, evalErr := evalHosted(t, src, nil)
	if !strings.Contains(evalErr, "unresolved extern greet") {
		t.Fatalf("eval error = %q", evalErr)
	}
}

func TestExternUsedWithoutDeclaration(t *testing.T) {
	prog := mustBuild(t, New().Source("missing.boq", "greet(\"josh\");\n").Extern("greet", func(name string) string {
		return name
	}))
	err := prog.Run()
	ee := mustBoqError(t, err)
	if ee.Kind != KindCompile {
		t.Fatalf("kind = %s, want compile", ee.Kind)
	}
	found := false
	for _, d := range ee.Diagnostics {
		if d.Code == "E0301" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics = %#v, want E0301", ee.Diagnostics)
	}
}

func TestExternAssignRejected(t *testing.T) {
	src := "extern greet;\ngreet = func(x) { x };\n"
	prog := mustBuild(t, New().Source("assign.boq", src).Extern("greet", func(x string) string { return x }))
	err := prog.Run()
	ee := mustBoqError(t, err)
	found := false
	for _, d := range ee.Diagnostics {
		if d.Code == "E0302" {
			found = true
		}
	}
	if !found {
		t.Fatalf("diagnostics = %#v, want E0302", ee.Diagnostics)
	}
}

func TestExternDoesNotFreezeExportMembers(t *testing.T) {
	dir := t.TempDir()
	mod := filepath.Join(dir, "some_file.boq")
	if err := os.WriteFile(mod, []byte(`export myObject = env({
  export somethingElse = "this is mutable externally";
});
`), 0644); err != nil {
		t.Fatal(err)
	}
	srcPath := filepath.Join(dir, "main.boq")
	src := "import(\"some_file.boq\");\nmyObject.somethingElse = \"changed\";\nprint(myObject.somethingElse);\n"
	if err := os.WriteFile(srcPath, []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	old := object.Output
	object.Output = &buf
	defer func() { object.Output = old }()

	prog := mustBuild(t, New().File(srcPath).Extern("unused", "x"))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if buf.String() != "changed\n" {
		t.Fatalf("stdout = %q", buf.String())
	}
}

func TestExternTypedConversions(t *testing.T) {
	src := `
extern add;
extern mul;
extern flip;
extern count;
extern lookup;
extern sum;
extern kind;
extern members;
add(2, 3);
mul(1.5, 2.0);
flip(true);
count(["a", "b"]);
lookup({"n": 7}, "n");
sum(1, 2, 3);
kind(1);
let o = env({ export n = 1; });
members(o);
`
	externs := map[string]any{
		"add":    func(a, b int64) int64 { return a + b },
		"mul":    func(a, b float64) float64 { return a * b },
		"flip":   func(v bool) bool { return !v },
		"count":  func(xs []string) int { return len(xs) },
		"lookup": func(m map[string]int64, k string) int64 { return m[k] },
		"sum": func(xs ...int64) int64 {
			var n int64
			for _, x := range xs {
				n += x
			}
			return n
		},
		"kind":    func(v Value) string { return v.GetType().String() },
		"members": func(e *Env) int { return len(e.Names()) },
	}

	_, result, err := runHosted(t, src, externs)
	if err != nil {
		t.Fatalf("run: %s", err)
	}
	if result != "1" {
		t.Fatalf("result = %q, want 1", result)
	}

	_, evalInspect, evalErr := evalHosted(t, src, externs)
	if evalErr != "" {
		t.Fatalf("eval: %s", evalErr)
	}
	if evalInspect != "1" {
		t.Fatalf("eval inspect = %q, want 1", evalInspect)
	}

	_, overflow, err := runHosted(t, "extern narrow;\nnarrow(1000);\n", map[string]any{
		"narrow": func(v int8) int8 { return v },
	})
	if err != nil {
		t.Fatalf("overflow run: %s", err)
	}
	if !strings.Contains(overflow, "overflows integer") {
		t.Fatalf("overflow result = %q", overflow)
	}

	_, hostErr, err := runHosted(t, "extern boom;\nboom();\n", map[string]any{
		"boom": func() (string, error) { return "", fmt.Errorf("nope") },
	})
	if err != nil {
		t.Fatalf("error return run: %s", err)
	}
	if hostErr != "Error: nope" {
		t.Fatalf("error return = %q", hostErr)
	}
}

func TestExternWrongArgKind(t *testing.T) {
	called := false
	src := "extern greet;\ngreet(1);\n"
	_, result, err := runHosted(t, src, map[string]any{
		"greet": func(name string) string {
			called = true
			return name
		},
	})
	if err != nil {
		t.Fatalf("run: %s", err)
	}
	if called {
		t.Fatal("host function should not run on conversion failure")
	}
	if !strings.Contains(result, "expected string, got integer") {
		t.Fatalf("result = %q", result)
	}

	_, evalInspect, evalErr := evalHosted(t, src, map[string]any{
		"greet": func(name string) string { return name },
	})
	if evalErr != "" && !strings.Contains(evalErr, "expected string, got integer") {
		t.Fatalf("eval: %s", evalErr)
	}
	if !strings.Contains(evalInspect, "expected string, got integer") && !strings.Contains(evalErr, "expected string, got integer") {
		t.Fatalf("eval inspect = %q err = %q", evalInspect, evalErr)
	}
}

func TestExternCompileWithoutHost(t *testing.T) {
	src := writeTempSource(t, "extern greet;\ngreet(\"josh\");\n")
	out := filepath.Join(t.TempDir(), "program.boqc")

	compiler := mustBuild(t, New().File(src))
	if err := compiler.Compile(); err != nil {
		t.Fatalf("compile: %s", err)
	}
	if err := compiler.Save(out); err != nil {
		t.Fatalf("save: %s", err)
	}

	loaded := mustBuild(t, New().BytecodeFile(out))
	err := loaded.Run()
	if err == nil || !strings.Contains(err.Error(), "unresolved extern greet") {
		t.Fatalf("run without host: %v", err)
	}

	hosted := mustBuild(t, New().BytecodeFile(out).Extern("greet", func(name string) string {
		return "hello, " + name
	}))
	if err := hosted.Run(); err != nil {
		t.Fatalf("run with host: %s", err)
	}
	if hosted.Result() != "hello, josh" {
		t.Fatalf("result = %q", hosted.Result())
	}
}

func TestImportedFileDeclaresOwnExtern(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mod.boq"), []byte("extern greet;\nexport msg = greet(\"mod\");\n"), 0644); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "main.boq")
	if err := os.WriteFile(main, []byte("import(\"mod.boq\");\nprint(msg);\n"), 0644); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	old := object.Output
	object.Output = &buf
	defer func() { object.Output = old }()

	prog := mustBuild(t, New().File(main).Extern("greet", func(name string) string {
		return "hello, " + name
	}))
	if err := prog.Run(); err != nil {
		t.Fatalf("run: %s", err)
	}
	if buf.String() != "hello, mod\n" {
		t.Fatalf("stdout = %q", buf.String())
	}

	evalOut, _, evalErr := evalHostedDir(t, "import(\"mod.boq\");\nprint(msg);\n", dir, map[string]any{
		"greet": func(name string) string { return "hello, " + name },
	})
	if evalErr != "" {
		t.Fatalf("eval: %s", evalErr)
	}
	if evalOut != "hello, mod\n" {
		t.Fatalf("eval stdout = %q", evalOut)
	}
}

func TestHostNamesDoNotLeakThroughImport(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "mod.boq"), []byte("print(greet(\"mod\"));\n"), 0644); err != nil {
		t.Fatal(err)
	}
	main := filepath.Join(dir, "main.boq")
	if err := os.WriteFile(main, []byte("extern greet;\nimport(\"mod.boq\");\n"), 0644); err != nil {
		t.Fatal(err)
	}

	prog := mustBuild(t, New().File(main).Extern("greet", func(name string) string { return name }))
	err := prog.Run()
	if err == nil {
		t.Fatal("expected imported file to miss undeclared host name")
	}
}

func runHosted(t *testing.T, src string, externs map[string]any) (string, string, error) {
	t.Helper()
	var buf bytes.Buffer
	old := object.Output
	object.Output = &buf
	defer func() { object.Output = old }()

	b := New().Source("extern.boq", src)
	for name, value := range externs {
		b.Extern(name, value)
	}
	prog := mustBuild(t, b)
	err := prog.Run()
	return buf.String(), prog.Result(), err
}

func evalHosted(t *testing.T, src string, externs map[string]any) (string, string, string) {
	t.Helper()
	return evalHostedDir(t, src, ".", externs)
}

func evalHostedDir(t *testing.T, src, dir string, externs map[string]any) (string, string, string) {
	t.Helper()
	host, err := bindExternTable(externs)
	if err != nil {
		t.Fatalf("bind: %s", err)
	}

	program, errs := parser.Parse(src)
	if len(errs) > 0 {
		return "", "", errs[0].Error()
	}

	var buf bytes.Buffer
	old := object.Output
	object.Output = &buf
	defer func() { object.Output = old }()

	evaluated := evaluator.EvalWithHost(program, object.NewEnvironment(), dir, host)
	if evaluated != nil && evaluated.Type() == object.ErrorObj {
		return buf.String(), evaluated.Inspect(), evaluated.(*object.Error).Message
	}
	inspect := "null"
	if evaluated != nil {
		inspect = evaluated.Inspect()
	}
	return buf.String(), inspect, ""
}
