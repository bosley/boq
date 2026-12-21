package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/parser"
)

const (
	LibFile = "lib.boq"
	AppFile = "app.boq"
)

// LibrarySet maps a library name to the directory that was given for it.
type LibrarySet map[string]string

// IsSourceImport reports whether path is a relative .boq source import.
func IsSourceImport(path string) bool {
	return strings.HasSuffix(path, ".boq")
}

// EntryKind reports whether dir is an app, library, both, or neither.
func EntryKind(dir string) (kind string, err error) {
	lib := fileExists(filepath.Join(dir, LibFile))
	app := fileExists(filepath.Join(dir, AppFile))
	switch {
	case lib && app:
		return "", fmt.Errorf("directory has both app.boq and lib.boq")
	case lib:
		return "library", nil
	case app:
		return "app", nil
	default:
		return "", fmt.Errorf("directory has no app.boq or lib.boq")
	}
}

// LoadLibrarySet reads each library directory and indexes it by the name in lib.boq.
func LoadLibrarySet(paths []string) (LibrarySet, error) {
	set := LibrarySet{}
	for _, path := range paths {
		if path == "" {
			return nil, fmt.Errorf("library path is empty")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return nil, fmt.Errorf("library path %s: %s", path, err)
		}
		if !info.IsDir() {
			return nil, fmt.Errorf("library path %s is not a directory", path)
		}
		libPath := filepath.Join(abs, LibFile)
		if !fileExists(libPath) {
			return nil, fmt.Errorf("library path %s has no lib.boq", path)
		}
		name, err := LibraryName(libPath)
		if err != nil {
			return nil, fmt.Errorf("library path %s: %s", path, err)
		}
		if existing, ok := set[name]; ok && existing != abs {
			return nil, fmt.Errorf("library %s given more than once", name)
		}
		set[name] = abs
	}
	return set, nil
}

// Dir returns the directory registered for name.
func (s LibrarySet) Dir(name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("library name is empty")
	}
	if s == nil {
		return "", fmt.Errorf("unknown library %s", name)
	}
	dir, ok := s[name]
	if !ok {
		return "", fmt.Errorf("unknown library %s", name)
	}
	return dir, nil
}

// With returns a copy of the set that also includes dir under its library name.
func (s LibrarySet) With(dir string) (LibrarySet, error) {
	extra, err := LoadLibrarySet([]string{dir})
	if err != nil {
		return nil, err
	}
	out := LibrarySet{}
	for name, path := range s {
		out[name] = path
	}
	for name, path := range extra {
		if existing, ok := out[name]; ok && existing != path {
			return nil, fmt.Errorf("library %s given more than once", name)
		}
		out[name] = path
	}
	return out, nil
}

// LibraryName reads the library directive from lib.boq.
func LibraryName(path string) (string, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return "", fmt.Errorf("%s", errs[0].Error())
	}
	for _, stmt := range program.Statements {
		if lib, ok := stmt.(*ast.LibraryStatement); ok {
			return lib.Name, nil
		}
	}
	return "", fmt.Errorf("missing library directive")
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
