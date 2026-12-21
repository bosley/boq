package langtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/origin"
	"github.com/bosley/boq/internal/vm"
)

func TestExamplePrograms(t *testing.T) {
	root := repoRoot(t)

	cases := []struct {
		file      string
		stdout    string
		wantError string
	}{
		{
			file: "program.boq",
			stdout: strings.Join([]string{
				"50",
				"should happen",
				"Nice",
				"neat",
				"1",
				"Thurman Murman",
				"56",
				"100",
				"98",
				"true",
				"true",
				"false",
				"false",
				"string comparison below should print true true true",
				"true",
				"true",
				"true",
				"pop some stuff",
				"[1, 2]",
				"[one, two]",
				"[1, 2, 3]",
				"[1, 2]",
				"It has the attribute!",
				"[hey, there, my, name, is, brad]",
				"hey there my name is brad",
				"2",
				"7",
				"8",
				"true",
				"true",
				"0",
				"2",
				"2",
				"inner",
				"1",
				"10",
				"6",
				"4",
				"3",
				"10",
				"10",
				"1",
				"2",
				"4.0",
				"2.5",
				"2",
				"2.5",
				"2.5",
				"true",
				"",
			}, "\n"),
		},
		{
			file:   "fibonacci.boq",
			stdout: "",
		},
		{
			file: "env.boq",
			stdout: strings.Join([]string{
				"this is mutable externally",
				"josh",
				"changed",
				"3.14159",
				"exported",
				"",
			}, "\n"),
		},
		{
			file: "some_other_file.boq",
			stdout: strings.Join([]string{
				"josh",
				"this is mutable externally",
				"3.14159",
				"",
			}, "\n"),
		},
		{
			file: "bug-1.boq",
			stdout: strings.Join([]string{
				"50",
				"Expect an error, rather than a segfault :",
				"",
			}, "\n"),
			wantError: "wrong number of arguments. Expected: 2. Got: 0",
		},
	}

	for _, tt := range cases {
		t.Run(tt.file, func(t *testing.T) {
			path := filepath.Join(root, "examples", tt.file)
			got := runFile(t, path)
			if got.Stdout != tt.stdout {
				t.Fatalf("stdout = %q, want %q", got.Stdout, tt.stdout)
			}
			if tt.wantError == "" {
				if got.Err != "" {
					t.Fatalf("unexpected error: %s", got.Err)
				}
				return
			}
			if got.Err != tt.wantError {
				t.Fatalf("error = %q, want %q", got.Err, tt.wantError)
			}
		})
	}
}

func TestExampleBytecodeRoundTrip(t *testing.T) {
	root := repoRoot(t)
	src := filepath.Join(root, "examples", "some_other_file.boq")

	originator := origin.FromFile(src)
	originator.Reset()
	bytecode := originator.Bytecode()
	if errs := originator.Errors(); len(errs) > 0 {
		t.Fatalf("compile errors: %v", errs)
	}
	if len(bytecode.Pages) == 0 {
		t.Fatal("expected imported pages in bytecode")
	}

	path := filepath.Join(t.TempDir(), "some_other_file.boqc")
	if err := bytecode.Save(path); err != nil {
		t.Fatalf("save: %s", err)
	}

	var loaded compiler.Bytecode
	if err := loaded.Load(path); err != nil {
		t.Fatalf("load: %s", err)
	}

	machine := vm.New(&loaded)
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = machine.Run()
	})
	if runErr != nil {
		t.Fatalf("vm: %s", runErr)
	}

	want := "josh\nthis is mutable externally\n3.14159\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func runFile(t *testing.T, path string) Result {
	t.Helper()

	originator := origin.FromFile(path)
	originator.Reset()
	bytecode := originator.Bytecode()
	if errs := originator.Errors(); len(errs) > 0 {
		parts := make([]string, len(errs))
		for i, err := range errs {
			parts[i] = err.Error()
		}
		return Result{Err: strings.Join(parts, "\n")}
	}

	machine := vm.New(&bytecode)
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = machine.Run()
	})
	if runErr != nil {
		return Result{Stdout: stdout, Err: runErr.Error()}
	}
	return Result{Stdout: stdout, Inspect: inspect(machine.LastPoppedStackElement())}
}

func repoRoot(t *testing.T) string {
	t.Helper()

	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %s", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("could not find go.mod")
		}
		dir = parent
	}
}
