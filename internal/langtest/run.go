package langtest

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/evaluator"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/stdlib"
	"github.com/bosley/boq/internal/vm"
	"github.com/bosley/boq/parser"
)

type Result struct {
	Stdout  string
	Inspect string
	Err     string
}

func CapturePrint(t *testing.T, fn func()) string {
	t.Helper()

	var buf bytes.Buffer
	old := object.Output
	object.Output = &buf
	defer func() { object.Output = old }()

	fn()
	return buf.String()
}

func RunVM(t *testing.T, source, dir string) Result {
	t.Helper()
	return RunVMHost(t, source, dir, nil)
}

func RunVMHost(t *testing.T, source, dir string, host map[string]object.Object) Result {
	t.Helper()
	return RunVMHostModules(t, source, dir, host, nil, nil)
}

func RunVMStdlib(t *testing.T, source, dir string) Result {
	t.Helper()
	return RunVMHostModules(t, source, dir, nil, stdlib.Names(), stdlib.Modules())
}

func RunVMHostModules(t *testing.T, source, dir string, host map[string]object.Object, moduleNames []string, modules map[string]object.Object) Result {
	t.Helper()

	program, errs := parser.Parse(source)
	if len(errs) > 0 {
		return Result{Err: errs[0].Error()}
	}

	comp := compiler.NewWithDir(dir)
	comp.SetModules(moduleNames)
	if err := comp.Compile(program); err != nil {
		return Result{Err: err.Error()}
	}

	machine := vm.NewWithHost(comp.Bytecode(), host, modules)
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = machine.Run()
	})
	if runErr != nil {
		return Result{Stdout: stdout, Err: runErr.Error()}
	}

	return Result{Stdout: stdout, Inspect: inspect(machine.LastPoppedStackElement())}
}

func RunEval(t *testing.T, source, dir string) Result {
	t.Helper()
	return RunEvalHost(t, source, dir, nil)
}

func RunEvalHost(t *testing.T, source, dir string, host map[string]object.Object) Result {
	t.Helper()
	return RunEvalHostModules(t, source, dir, host, nil)
}

func RunEvalStdlib(t *testing.T, source, dir string) Result {
	t.Helper()
	return RunEvalHostModules(t, source, dir, nil, stdlib.Modules())
}

func RunEvalHostModules(t *testing.T, source, dir string, host map[string]object.Object, modules map[string]object.Object) Result {
	t.Helper()

	program, errs := parser.Parse(source)
	if len(errs) > 0 {
		return Result{Err: errs[0].Error()}
	}

	var evaluated object.Object
	stdout := CapturePrint(t, func() {
		evaluated = evaluator.EvalWithHostModules(program, object.NewEnvironment(), dir, host, modules)
	})
	if evaluated != nil && evaluated.Type() == object.ErrorObj {
		return Result{Stdout: stdout, Err: evaluated.(*object.Error).Message}
	}
	return Result{Stdout: stdout, Inspect: inspect(evaluated)}
}

func WriteFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, src := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("mkdir %s: %s", path, err)
		}
		if err := os.WriteFile(path, []byte(src), 0644); err != nil {
			t.Fatalf("write %s: %s", path, err)
		}
	}
}

func inspect(obj object.Object) string {
	if obj == nil {
		return "null"
	}
	return obj.Inspect()
}
