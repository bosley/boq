package langtest

import (
	"testing"

	"github.com/bosley/boq/internal/object"
)

func TestExternOnBothEngines(t *testing.T) {
	host := map[string]object.Object{
		"greet": &object.HostFunction{
			Name: "greet",
			Fn: func(args ...object.Object) object.Object {
				if len(args) != 1 {
					return &object.Error{Message: "greet expects 1 argument"}
				}
				name, ok := args[0].(*object.String)
				if !ok {
					return &object.Error{Message: "greet expects a string"}
				}
				return &object.String{Value: "hello, " + name.Value}
			},
		},
		"appName": &object.String{Value: "interop"},
	}

	source := "extern greet;\nextern appName;\nprint(greet(\"josh\"));\nappName;\n"
	dir := t.TempDir()

	vmResult := RunVMHost(t, source, dir, host)
	evalResult := RunEvalHost(t, source, dir, host)

	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	if vmResult.Stdout != "hello, josh\n" || evalResult.Stdout != vmResult.Stdout {
		t.Fatalf("stdout vm=%q eval=%q", vmResult.Stdout, evalResult.Stdout)
	}
	if vmResult.Inspect != "interop" || evalResult.Inspect != vmResult.Inspect {
		t.Fatalf("inspect vm=%q eval=%q", vmResult.Inspect, evalResult.Inspect)
	}

	missingVM := RunVMHost(t, "extern greet;\ngreet(\"josh\");\n", dir, nil)
	missingEval := RunEvalHost(t, "extern greet;\ngreet(\"josh\");\n", dir, nil)
	if missingVM.Err == "" || missingEval.Err == "" {
		t.Fatal("expected unresolved extern on both engines")
	}
	if missingVM.Err != "unresolved extern greet" {
		t.Fatalf("vm missing = %q", missingVM.Err)
	}
	if missingEval.Err != "unresolved extern greet" {
		t.Fatalf("eval missing = %q", missingEval.Err)
	}
}
