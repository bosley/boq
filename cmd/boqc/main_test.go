package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var boqcBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "boqc-bin")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)

	boqcBin = filepath.Join(dir, "boqc")
	cmd := exec.Command("go", "build", "-o", boqcBin, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		panic(err)
	}

	os.Exit(m.Run())
}

func TestCLIRunFSExample(t *testing.T) {
	root := repoRoot(t)
	work := filepath.Join(root, "examples", "fs", "work")
	t.Cleanup(func() { _ = os.RemoveAll(work) })

	stdout, stderr, code := runBoqcDir(t, root, filepath.Join("examples", "fs", "main.boq"))
	if code != 0 {
		t.Fatalf("exit %d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "hello\nfrom\ntrue\nhello from fs\n") {
		t.Fatalf("stdout = %q", stdout)
	}
}

func TestCLIRunSourceFile(t *testing.T) {
	root := repoRoot(t)
	stdout, stderr, code := runBoqc(t, filepath.Join(root, "examples", "env.boq"))
	if code != 0 {
		t.Fatalf("exit %d stderr=%q", code, stderr)
	}
	want := "this is mutable externally\njosh\nchanged\n3.14159\nexported\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
}

func TestCLICompileAndLoadBytecode(t *testing.T) {
	root := repoRoot(t)
	src := filepath.Join(root, "examples", "some_other_file.boq")
	out := filepath.Join(t.TempDir(), "program.boqc")

	stdout, stderr, code := runBoqc(t, "-c", "-o", out, src)
	if code != 0 {
		t.Fatalf("compile exit %d stderr=%q", code, stderr)
	}
	if strings.TrimSpace(stdout) != out {
		t.Fatalf("compile stdout = %q, want %q", stdout, out)
	}

	stdout, stderr, code = runBoqc(t, out)
	if code != 0 {
		t.Fatalf("load exit %d stderr=%q", code, stderr)
	}
	want := "josh\nthis is mutable externally\n3.14159\n"
	if stdout != want {
		t.Fatalf("bytecode stdout = %q, want %q", stdout, want)
	}
}

func TestCLIDefaultBytecodePath(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "hello.boq")
	if err := os.WriteFile(src, []byte("print(1);\n"), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, code := runBoqc(t, "-c", src)
	if code != 0 {
		t.Fatalf("exit %d stderr=%q", code, stderr)
	}
	wantPath := filepath.Join(dir, "hello.boqc")
	if strings.TrimSpace(stdout) != wantPath {
		t.Fatalf("stdout = %q, want %q", stdout, wantPath)
	}
	if _, err := os.Stat(wantPath); err != nil {
		t.Fatalf("expected bytecode file: %s", err)
	}
}

func TestCLIErrors(t *testing.T) {
	root := repoRoot(t)

	_, stderr, code := runBoqc(t, filepath.Join(root, "examples", "missing.boq"))
	if code == 0 {
		t.Fatal("expected missing file to fail")
	}
	if !strings.Contains(stderr, "source file not found") {
		t.Fatalf("missing file stderr = %q", stderr)
	}

	dir := t.TempDir()
	bad := filepath.Join(dir, "bad.boq")
	if err := os.WriteFile(bad, []byte("let x = ;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runBoqc(t, bad)
	if code == 0 {
		t.Fatal("expected parse error to fail")
	}
	if !strings.Contains(stderr, "error[E") {
		t.Fatalf("parse error stderr = %q", stderr)
	}
	if !strings.Contains(stderr, "^") {
		t.Fatalf("parse error stderr missing caret: %q", stderr)
	}

	_, stderr, code = runBoqc(t, "one.boq", "two.boq")
	if code == 0 {
		t.Fatal("expected extra args to fail")
	}
	if !strings.Contains(stderr, "expected a single source or bytecode file") {
		t.Fatalf("extra args stderr = %q", stderr)
	}

	_, stderr, code = runBoqc(t, "-c")
	if code == 0 {
		t.Fatal("expected compile without file to fail")
	}
	if !strings.Contains(stderr, "compile requires a source file") {
		t.Fatalf("compile without file stderr = %q", stderr)
	}
}

func TestCLILibraryAndAppDirs(t *testing.T) {
	root := repoRoot(t)

	stdout, stderr, code := runBoqc(t, filepath.Join(root, "examples", "libs", "math"))
	if code != 0 {
		t.Fatalf("library exit %d stderr=%q", code, stderr)
	}
	if stdout != "5\n12\n" {
		t.Fatalf("library stdout = %q", stdout)
	}

	mathLib := filepath.Join(root, "examples", "libs", "math")
	stdout, stderr, code = runBoqc(t, "-c", "-l", mathLib, filepath.Join(root, "examples", "app"))
	if code != 0 {
		t.Fatalf("app compile exit %d stderr=%q", code, stderr)
	}
	if !strings.Contains(stdout, "application-example.boqc") {
		t.Fatalf("app compile stdout = %q", stdout)
	}

	stdout, stderr, code = runBoqc(t, "-l", mathLib, filepath.Join(root, "examples", "app"))
	if code != 0 {
		t.Fatalf("app run exit %d stderr=%q", code, stderr)
	}
	if stdout != "5\n12\n" {
		t.Fatalf("app stdout = %q", stdout)
	}

	stdout, stderr, code = runBoqc(t, filepath.Join(root, "examples", "demo"))
	if code != 0 {
		t.Fatalf("demo run exit %d stderr=%q", code, stderr)
	}
	if stdout != "Hello, Ada!\n" {
		t.Fatalf("demo stdout = %q", stdout)
	}

	_, stderr, code = runBoqc(t, filepath.Join(root, "examples", "app"))
	if code == 0 {
		t.Fatal("expected app run without -l to fail")
	}
	if !strings.Contains(stderr, "unknown library math") {
		t.Fatalf("missing library stderr = %q", stderr)
	}
	if !strings.Contains(stderr, "E0319") {
		t.Fatalf("missing library stderr = %q, want E0319", stderr)
	}
}

func TestCLILibraryDiagnostics(t *testing.T) {
	root := t.TempDir()

	both := filepath.Join(root, "both")
	if err := os.Mkdir(both, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(both, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(both, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nprint(1);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code := runBoqc(t, both)
	if code == 0 || !strings.Contains(stderr, "E0008") {
		t.Fatalf("both entries stderr = %q code=%d", stderr, code)
	}

	missing := filepath.Join(root, "missing-meta")
	if err := os.Mkdir(missing, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(missing, "app.boq"), []byte("app \"demo\";\nprint(1);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runBoqc(t, missing)
	if code == 0 || !strings.Contains(stderr, "E0317") {
		t.Fatalf("missing metadata stderr = %q code=%d", stderr, code)
	}

	src := filepath.Join(root, "use.boq")
	if err := os.WriteFile(src, []byte("import(\"math\");\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runBoqc(t, src)
	if code == 0 || !strings.Contains(stderr, "E0319") {
		t.Fatalf("unknown library stderr = %q code=%d", stderr, code)
	}
	if strings.Contains(stderr, "E0315") {
		t.Fatalf("library import wrapped as E0315: %q", stderr)
	}

	aDir := filepath.Join(root, "a")
	bDir := filepath.Join(root, "b")
	appDir := filepath.Join(root, "cycle-app")
	if err := os.MkdirAll(aDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(bDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(appDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(aDir, "lib.boq"), []byte("library \"a\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"b\");\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bDir, "lib.boq"), []byte("library \"b\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"a\");\nexport m = 2;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(appDir, "app.boq"), []byte("app \"demo\";\nversion \"0.1.0\";\nauthor \"Boq\";\nimport(\"a\");\nprint(n);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runBoqc(t, "-l", aDir, "-l", bDir, appDir)
	if code == 0 || !strings.Contains(stderr, "E0321") {
		t.Fatalf("cycle stderr = %q code=%d", stderr, code)
	}

	_, stderr, code = runBoqc(t, "-l", bDir, aDir)
	if code == 0 || !strings.Contains(stderr, "E0321") {
		t.Fatalf("library dir cycle stderr = %q code=%d", stderr, code)
	}

	badLib := filepath.Join(root, "badlib")
	if err := os.MkdirAll(filepath.Join(badLib, "tests"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badLib, "lib.boq"), []byte("library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(badLib, "tests", "bad.boq"), []byte("print(missing);\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, stderr, code = runBoqc(t, badLib)
	if code == 0 || !strings.Contains(stderr, "E0009") || !strings.Contains(stderr, "E0301") {
		t.Fatalf("library test failure stderr = %q code=%d", stderr, code)
	}
}

func TestCLIVerboseStages(t *testing.T) {
	root := repoRoot(t)

	stdout, stderr, code := runBoqc(t, "-v", filepath.Join(root, "examples", "env.boq"))
	if code != 0 {
		t.Fatalf("file exit %d stderr=%q", code, stderr)
	}
	want := "this is mutable externally\njosh\nchanged\n3.14159\nexported\n"
	if stdout != want {
		t.Fatalf("file stdout = %q, want %q", stdout, want)
	}
	for _, needle := range []string{"source file", "parse", "compile", "run"} {
		if !strings.Contains(stderr, needle) {
			t.Fatalf("file verbose stderr %q missing %q", stderr, needle)
		}
	}

	mathLib := filepath.Join(root, "examples", "libs", "math")
	stdout, stderr, code = runBoqc(t, "-v", mathLib)
	if code != 0 {
		t.Fatalf("library exit %d stderr=%q", code, stderr)
	}
	if stdout != "5\n12\n" {
		t.Fatalf("library stdout = %q", stdout)
	}
	for _, needle := range []string{"library", "hash", "run test"} {
		if !strings.Contains(stderr, needle) {
			t.Fatalf("library verbose stderr %q missing %q", stderr, needle)
		}
	}

	stdout, stderr, code = runBoqc(t, "-v", "-l", mathLib, filepath.Join(root, "examples", "app"))
	if code != 0 {
		t.Fatalf("app exit %d stderr=%q", code, stderr)
	}
	if stdout != "5\n12\n" {
		t.Fatalf("app stdout = %q", stdout)
	}
	for _, needle := range []string{"library path", "checking", "lib.boq", "library \"math\"", "import math"} {
		if !strings.Contains(stderr, needle) {
			t.Fatalf("app verbose stderr %q missing %q", stderr, needle)
		}
	}

	src := filepath.Join(t.TempDir(), "use_math.boq")
	if err := os.WriteFile(src, []byte("import(\"math\");\nprint(add(2, 3));\n"), 0644); err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code = runBoqc(t, "-v", "-l", mathLib, src)
	if code != 0 {
		t.Fatalf("file library exit %d stderr=%q", code, stderr)
	}
	if stdout != "5\n" {
		t.Fatalf("file library stdout = %q", stdout)
	}
	for _, needle := range []string{"source file", "library path", "checking", "lib.boq", "import math", "lookup math"} {
		if !strings.Contains(stderr, needle) {
			t.Fatalf("file library verbose stderr %q missing %q", stderr, needle)
		}
	}

	out := filepath.Join(t.TempDir(), "env.boqc")
	_, stderr, code = runBoqc(t, "-c", "-o", out, filepath.Join(root, "examples", "env.boq"))
	if code != 0 {
		t.Fatalf("bytecode compile exit %d stderr=%q", code, stderr)
	}
	stdout, stderr, code = runBoqc(t, "-v", out)
	if code != 0 {
		t.Fatalf("bytecode verbose exit %d stderr=%q", code, stderr)
	}
	want = "this is mutable externally\njosh\nchanged\n3.14159\nexported\n"
	if stdout != want {
		t.Fatalf("bytecode stdout = %q, want %q", stdout, want)
	}
	for _, needle := range []string{"bytecode file", "load"} {
		if !strings.Contains(stderr, needle) {
			t.Fatalf("bytecode verbose stderr %q missing %q", stderr, needle)
		}
	}
}

func TestCLIRuntimeError(t *testing.T) {
	root := repoRoot(t)
	stdout, stderr, code := runBoqc(t, filepath.Join(root, "examples", "bug-1.boq"))
	if code == 0 {
		t.Fatal("expected runtime error to fail")
	}
	if !strings.Contains(stdout, "50") {
		t.Fatalf("expected program output before error, got %q", stdout)
	}
	if !strings.Contains(stderr, "wrong number of arguments") {
		t.Fatalf("stderr = %q", stderr)
	}
}

func runBoqc(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	return runBoqcDir(t, "", args...)
}

func runBoqcDir(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()

	cmd := exec.Command(boqcBin, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			code = exit.ExitCode()
		} else {
			t.Fatalf("run boqc: %s", err)
		}
	}
	return stdout.String(), stderr.String(), code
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
