package langtest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFSHandlesAndDirsAgreeOnBothEngines(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "make", "whole", "path")
	path := filepath.Join(root, "notes.txt")

	source := `
use("fs");
fs.mkdirAll("` + root + `");
let file = fs.create("` + path + `");
file.write("abcdef");
file.seek(0, fs.SEEK_SET);
print(string(file.read(3)));
print(string(file.readAt(2, 4)));
file.seek(3, fs.SEEK_SET);
file.write("XYZ");
file.close();
print(string(fs.read("` + path + `")));
let info = fs.stat("` + path + `");
print(info.size);
print(info.isDir);
print(fs.exists("` + root + `"));
fs.removeAll("` + filepath.Join(dir, "make") + `");
print(fs.exists("` + path + `"));
`

	vmResult := RunVMStdlib(t, source, dir)
	evalResult := RunEvalStdlib(t, source, dir)
	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	want := "abc\nef\nabcXYZ\n6\nfalse\ntrue\nfalse\n"
	if vmResult.Stdout != want {
		t.Fatalf("vm stdout = %q, want %q", vmResult.Stdout, want)
	}
	if evalResult.Stdout != want {
		t.Fatalf("eval stdout = %q, want %q", evalResult.Stdout, want)
	}
}

func TestFSMissingFileHaltsOnBothEngines(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "missing.txt")
	source := `use("fs"); fs.open("` + missing + `");`

	vmResult := RunVMStdlib(t, source, dir)
	evalResult := RunEvalStdlib(t, source, dir)
	if vmResult.Err == "" {
		t.Fatal("expected VM missing file to halt")
	}
	if evalResult.Err == "" {
		t.Fatal("expected evaluator missing file to halt")
	}
}

func TestFSUseAfterCloseHalts(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	source := `
use("fs");
let file = fs.open("` + path + `");
file.close();
file.read(1);
`
	vmResult := RunVMStdlib(t, source, dir)
	evalResult := RunEvalStdlib(t, source, dir)
	if vmResult.Err == "" || !strings.Contains(vmResult.Err, "closed") {
		t.Fatalf("vm error = %q", vmResult.Err)
	}
	if evalResult.Err == "" || !strings.Contains(evalResult.Err, "closed") {
		t.Fatalf("eval error = %q", evalResult.Err)
	}
}

func TestFSOpenFileFlagsArray(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	source := `
use("fs");
let file = fs.openFile("` + path + `", [fs.O_RDWR, fs.O_CREATE, fs.O_TRUNC], 420);
file.write(bytes("hi"));
file.close();
print(string(fs.read("` + path + `")));
`
	vmResult := RunVMStdlib(t, source, dir)
	evalResult := RunEvalStdlib(t, source, dir)
	if vmResult.Err != "" {
		t.Fatalf("vm: %s", vmResult.Err)
	}
	if evalResult.Err != "" {
		t.Fatalf("eval: %s", evalResult.Err)
	}
	if vmResult.Stdout != "hi\n" || evalResult.Stdout != "hi\n" {
		t.Fatalf("stdout vm=%q eval=%q", vmResult.Stdout, evalResult.Stdout)
	}
}
