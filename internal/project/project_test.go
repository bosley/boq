package project

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestEntryKind(t *testing.T) {
	root := t.TempDir()

	lib := filepath.Join(root, "lib")
	if err := os.Mkdir(lib, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(lib, LibFile), []byte("library \"math\";\n"), 0644); err != nil {
		t.Fatal(err)
	}
	kind, err := EntryKind(lib)
	if err != nil || kind != "library" {
		t.Fatalf("library kind = %q, %v", kind, err)
	}

	app := filepath.Join(root, "app")
	if err := os.Mkdir(app, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(app, AppFile), []byte("app \"demo\";\n"), 0644); err != nil {
		t.Fatal(err)
	}
	kind, err = EntryKind(app)
	if err != nil || kind != "app" {
		t.Fatalf("app kind = %q, %v", kind, err)
	}

	both := filepath.Join(root, "both")
	if err := os.Mkdir(both, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(both, LibFile), []byte("library \"math\";\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(both, AppFile), []byte("app \"demo\";\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := EntryKind(both); !errors.Is(err, ErrBothEntries) {
		t.Fatalf("both entries error = %v", err)
	}

	empty := filepath.Join(root, "empty")
	if err := os.Mkdir(empty, 0755); err != nil {
		t.Fatal(err)
	}
	if _, err := EntryKind(empty); !errors.Is(err, ErrNoEntry) {
		t.Fatalf("no entry error = %v", err)
	}
}

func TestLoadLibrarySetAndLookup(t *testing.T) {
	dir := t.TempDir()
	src := "library \"math\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n"
	if err := os.WriteFile(filepath.Join(dir, LibFile), []byte(src), 0644); err != nil {
		t.Fatal(err)
	}

	set, err := LoadLibrarySet([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	got, err := set.Dir("math")
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got != abs {
		t.Fatalf("dir = %q, want %q", got, abs)
	}

	_, err = set.Dir("missing")
	var unknown *UnknownLibraryError
	if !errors.As(err, &unknown) || unknown.Name != "missing" {
		t.Fatalf("missing lookup = %v", err)
	}
}

func TestDiscoverAppLibraries(t *testing.T) {
	root := t.TempDir()
	person := filepath.Join(root, "person")
	if err := os.Mkdir(person, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(person, LibFile), []byte("library \"person\";\nversion \"0.1.0\";\nauthor \"Boq\";\nexport n = 1;\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "build"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("skip"), 0644); err != nil {
		t.Fatal(err)
	}

	set, err := DiscoverAppLibraries(root)
	if err != nil {
		t.Fatal(err)
	}
	got, err := set.Dir("person")
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(person)
	if err != nil {
		t.Fatal(err)
	}
	if got != abs {
		t.Fatalf("dir = %q, want %q", got, abs)
	}
}

func TestIsSourceImport(t *testing.T) {
	if !IsSourceImport("add.boq") || !IsSourceImport("dir/add.boq") {
		t.Fatal("expected .boq paths to be source imports")
	}
	if IsSourceImport("math") || IsSourceImport("math.boqc") {
		t.Fatal("expected bare names to be library imports")
	}
}
