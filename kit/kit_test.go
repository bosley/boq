package kit

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadWriteFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.txt")
	want := []byte("hello boq")

	if err := WriteFile(path, want, 0644); err != nil {
		t.Fatalf("WriteFile: %s", err)
	}

	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %s", err)
	}
	if string(got) != string(want) {
		t.Fatalf("ReadFile got %q, want %q", got, want)
	}
}

func TestReadFileMissing(t *testing.T) {
	_, err := ReadFile(filepath.Join(t.TempDir(), "missing.txt"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestEmptyPathErrors(t *testing.T) {
	if _, err := ReadFile(""); !errors.Is(err, ErrEmptyPath) {
		t.Fatalf("ReadFile empty path: got %v, want %v", err, ErrEmptyPath)
	}
	if err := WriteFile("", []byte("x"), 0644); !errors.Is(err, ErrEmptyPath) {
		t.Fatalf("WriteFile empty path: got %v, want %v", err, ErrEmptyPath)
	}
	if err := WriteFile("out.txt", nil, 0644); !errors.Is(err, ErrNilData) {
		t.Fatalf("WriteFile nil data: got %v, want %v", err, ErrNilData)
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "exists.txt")
	if err := os.WriteFile(path, []byte("ok"), 0644); err != nil {
		t.Fatalf("write file: %s", err)
	}

	if !FileExists(path) {
		t.Fatal("expected existing file to exist")
	}
	if FileExists(filepath.Join(dir, "missing.txt")) {
		t.Fatal("expected missing file to not exist")
	}
	if FileExists(dir) {
		t.Fatal("expected directory to not count as a file")
	}
	if FileExists("") {
		t.Fatal("expected empty path to not exist")
	}
}
