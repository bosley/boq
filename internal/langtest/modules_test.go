package langtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUseFSAgreesOnBothEngines(t *testing.T) {
	dir := t.TempDir()
	vmPath := filepath.Join(dir, "vm.txt")
	evalPath := filepath.Join(dir, "eval.txt")
	if err := os.WriteFile(vmPath, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(evalPath, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	script := func(path string) string {
		return `
use("fs");
print(fs.exists("` + path + `"));
print(string(fs.read("` + path + `")));
fs.write("` + path + `", "updated");
print(string(fs.read("` + path + `")));
print(len(fs.list("` + dir + `")) > 0);
`
	}

	vmResult := RunVMStdlib(t, script(vmPath), dir)
	evalResult := RunEvalStdlib(t, script(evalPath), dir)
	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	want := "true\nhello\nupdated\ntrue\n"
	if vmResult.Stdout != want {
		t.Fatalf("vm stdout = %q, want %q", vmResult.Stdout, want)
	}
	if evalResult.Stdout != want {
		t.Fatalf("eval stdout = %q, want %q", evalResult.Stdout, want)
	}
}

func TestUseInsideIfAgreesOnBothEngines(t *testing.T) {
	source := `
if (true) {
  use("fs");
  print(fs.exists("."));
}
`
	vmResult := RunVMStdlib(t, source, t.TempDir())
	evalResult := RunEvalStdlib(t, source, t.TempDir())
	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	if vmResult.Stdout != "true\n" || evalResult.Stdout != "true\n" {
		t.Fatalf("stdout vm=%q eval=%q", vmResult.Stdout, evalResult.Stdout)
	}
}

func TestImportedFileMustUseFSItself(t *testing.T) {
	dir := t.TempDir()
	WriteFiles(t, dir, map[string]string{
		"mod.boq":  "use(\"fs\");\nexport present = fs.exists(\".\");\n",
		"bare.boq": "print(fs.exists(\".\"));\n",
	})

	source := `
use("fs");
import("mod.boq");
print(present);
`
	vmResult := RunVMStdlib(t, source, dir)
	evalResult := RunEvalStdlib(t, source, dir)
	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	if vmResult.Stdout != "true\n" || evalResult.Stdout != "true\n" {
		t.Fatalf("stdout vm=%q eval=%q", vmResult.Stdout, evalResult.Stdout)
	}

	isolatedVM := RunVMStdlib(t, "use(\"fs\");\nimport(\"bare.boq\");\n", dir)
	isolatedEval := RunEvalStdlib(t, "use(\"fs\");\nimport(\"bare.boq\");\n", dir)
	if isolatedVM.Err == "" {
		t.Fatal("expected VM imported file without use(\"fs\") to fail")
	}
	if isolatedEval.Err == "" {
		t.Fatal("expected evaluator imported file without use(\"fs\") to fail")
	}
	if !strings.Contains(isolatedVM.Err, "fs") && !strings.Contains(isolatedVM.Err, "E0301") && !strings.Contains(isolatedVM.Err, "not found") {
		t.Fatalf("vm isolation error = %q", isolatedVM.Err)
	}
	if !strings.Contains(isolatedEval.Err, "fs") && !strings.Contains(isolatedEval.Err, "not found") {
		t.Fatalf("eval isolation error = %q", isolatedEval.Err)
	}
}

func TestUseWithoutCatalogFails(t *testing.T) {
	got := RunVM(t, `use("fs");`, t.TempDir())
	if got.Err == "" {
		t.Fatal("expected use without a module catalog to fail")
	}
	evalGot := RunEval(t, `use("fs");`, t.TempDir())
	if evalGot.Err == "" {
		t.Fatal("expected evaluator use without modules to fail")
	}
}
