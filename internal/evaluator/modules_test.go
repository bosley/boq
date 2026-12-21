package evaluator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

func TestEvalEnvPrivateExportAndMembers(t *testing.T) {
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
	got := evalModule(t, input, ".")
	if got.Inspect() != "josh changed hi" {
		t.Fatalf("got %s", got.Inspect())
	}
}

func TestEvalEnvPrivateAndConstErrors(t *testing.T) {
	private := evalModule(t, `
let myObject = env({
  let someFunction = func() { return 1; };
  export ok = 1;
});
myObject.someFunction();
`, ".")
	if private.Type() != object.ErrorObj {
		t.Fatalf("expected private member error, got %v", private)
	}

	constant := evalModule(t, `
let myObject = env({
  export const PI = 3;
});
myObject.PI = 4;
`, ".")
	if constant.Type() != object.ErrorObj {
		t.Fatalf("expected const member error, got %v", constant)
	}
}

func TestEvalImportLiftIsolationCollision(t *testing.T) {
	dir := t.TempDir()
	writeEvalModule(t, dir, "some_file.boq", `
export myObject = env({
  let name = "This is a name";
  export setName = func(n) { name = n; };
  export getName = func() { return name; };
});
`)
	got := evalModule(t, `
import("some_file.boq");
myObject.setName("josh");
myObject.getName();
`, dir)
	if got.Inspect() != "josh" {
		t.Fatalf("got %s", got.Inspect())
	}

	writeEvalModule(t, dir, "iso.boq", `export read = func() { return secret; };`)
	iso := evalModule(t, `
let secret = 1;
import("iso.boq");
read();
`, dir)
	if iso.Type() != object.ErrorObj {
		t.Fatalf("expected isolation error, got %v", iso)
	}

	writeEvalModule(t, dir, "collide.boq", `export n = 1;`)
	collision := evalModule(t, `
let n = 2;
import("collide.boq");
`, dir)
	if collision.Type() != object.ErrorObj {
		t.Fatalf("expected collision error, got %v", collision)
	}
}

func TestEvalModuleErrors(t *testing.T) {
	returned := evalModule(t, `env({ return 1; })`, ".")
	if returned.Type() != object.ErrorObj {
		t.Fatalf("expected return-inside-env error, got %v", returned)
	}
	if returned.(*object.Error).Message != "Line 1: return inside env" {
		t.Fatalf("wrong return-inside-env message: %s", returned.(*object.Error).Message)
	}

	exported := evalModule(t, `if (true) { export n = 1; }`, ".")
	if exported.Type() != object.ErrorObj {
		t.Fatalf("expected illegal export error, got %v", exported)
	}

	missing := evalModule(t, `import("missing.boq");`, t.TempDir())
	if missing.Type() != object.ErrorObj {
		t.Fatalf("expected missing import error, got %v", missing)
	}
}

func TestEvalNestedAndCircularImport(t *testing.T) {
	dir := t.TempDir()
	writeEvalModule(t, dir, "inner.boq", `export n = 7;`)
	writeEvalModule(t, dir, "outer.boq", `
import("inner.boq");
export value = n;
`)
	got := evalModule(t, `
import("outer.boq");
value;
`, dir)
	integer, ok := got.(*object.Integer)
	if !ok || integer.Value != 7 {
		t.Fatalf("nested import got %v", got)
	}

	writeEvalModule(t, dir, "a.boq", `import("b.boq"); export a = 1;`)
	writeEvalModule(t, dir, "b.boq", `import("a.boq"); export b = 2;`)
	circular := evalModule(t, `import("a.boq");`, dir)
	if circular.Type() != object.ErrorObj {
		t.Fatalf("expected circular import error, got %v", circular)
	}
}

func evalModule(t *testing.T, input, dir string) object.Object {
	t.Helper()
	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()
	if len(p.Errors()) != 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	return EvalWithDir(program, object.NewEnvironment(), dir)
}

func writeEvalModule(t *testing.T, dir, name, src string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0644); err != nil {
		t.Fatalf("write %s: %s", name, err)
	}
}
