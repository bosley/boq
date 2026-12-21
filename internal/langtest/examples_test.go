package langtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bosley/boq"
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
				"hello boq",
				"3",
				"true",
				`bytes("hello")`,
				"5",
				"104",
				"hello!",
				"true",
				"hi",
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

func TestExampleLibraryAndApp(t *testing.T) {
	root := repoRoot(t)
	mathLib := filepath.Join(root, "examples", "libs", "math")

	lib, err := boq.New().Dir(mathLib).Build()
	if err != nil {
		t.Fatalf("library build: %s", err)
	}
	libOut := CapturePrint(t, func() {
		err = lib.Run()
	})
	if err != nil {
		t.Fatalf("library run: %s", err)
	}
	if libOut != "5\n12\n" {
		t.Fatalf("library stdout = %q", libOut)
	}

	demo, err := boq.New().Dir(filepath.Join(root, "examples", "demo")).Build()
	if err != nil {
		t.Fatalf("demo build: %s", err)
	}
	demoOut := CapturePrint(t, func() {
		err = demo.Run()
	})
	if err != nil {
		t.Fatalf("demo run: %s", err)
	}
	if demoOut != "Hello, Ada!\n" {
		t.Fatalf("demo stdout = %q", demoOut)
	}

	app, err := boq.New().Dir(filepath.Join(root, "examples", "app")).Library(mathLib).Build()
	if err != nil {
		t.Fatalf("app build: %s", err)
	}
	appOut := CapturePrint(t, func() {
		err = app.Run()
	})
	if err != nil {
		t.Fatalf("app run: %s", err)
	}
	if appOut != "5\n12\n" {
		t.Fatalf("app stdout = %q", appOut)
	}
}

func TestExampleInteropHost(t *testing.T) {
	root := repoRoot(t)
	prog, err := boq.New().
		File(filepath.Join(root, "examples", "interop", "script.boq")).
		Library(filepath.Join(root, "examples", "interop", "math")).
		Extern("greet", func(name string) string { return "hello, " + name }).
		Extern("add", func(a, b int64) int64 { return a + b }).
		Extern("appName", "interop").
		Extern("retries", 3).
		Extern("names", []string{"boq", "host"}).
		Extern("lookup", func(values map[string]int64, key string) int64 { return values[key] }).
		Build()
	if err != nil {
		t.Fatalf("interop build: %s", err)
	}
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = prog.Run()
	})
	if runErr != nil {
		t.Fatalf("interop run: %s", runErr)
	}
	want := "hello, josh\n5\ninterop\n3\n[boq, host]\n7\n5\n"
	if stdout != want {
		t.Fatalf("interop stdout = %q, want %q", stdout, want)
	}
}

func TestExampleInteropModules(t *testing.T) {
	root := repoRoot(t)
	prog, err := boq.New().
		File(filepath.Join(root, "examples", "interop", "modules.boq")).
		Stdlib().
		Module("demo", map[string]any{
			"greet": func(name string) string { return "hello, " + name },
		}).
		Build()
	if err != nil {
		t.Fatalf("interop modules build: %s", err)
	}
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = prog.Run()
	})
	if runErr != nil {
		t.Fatalf("interop modules run: %s", runErr)
	}
	want := "hello, josh\ntrue\n"
	if stdout != want {
		t.Fatalf("interop modules stdout = %q, want %q", stdout, want)
	}
}

func TestExampleFS(t *testing.T) {
	root := t.TempDir()
	src := `
use("fs");
let path = "` + filepath.Join(root, "notes.txt") + `";
fs.write(path, "hello from fs");
print(fs.exists(path));
print(string(fs.read(path)));
`
	prog, err := boq.New().Stdlib().Source("fs.boq", src).Build()
	if err != nil {
		t.Fatalf("fs build: %s", err)
	}
	var runErr error
	stdout := CapturePrint(t, func() {
		runErr = prog.Run()
	})
	if runErr != nil {
		t.Fatalf("fs run: %s", runErr)
	}
	if stdout != "true\nhello from fs\n" {
		t.Fatalf("fs stdout = %q", stdout)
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
