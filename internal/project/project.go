package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/trace"
	"github.com/bosley/boq/parser"
)

const (
	LibFile = "lib.boq"
	AppFile = "app.boq"
)

var (
	// ErrNoEntry means dir has neither app.boq nor lib.boq.
	ErrNoEntry = errors.New("directory has no app.boq or lib.boq")
	// ErrBothEntries means dir has both app.boq and lib.boq.
	ErrBothEntries = errors.New("directory has both app.boq and lib.boq")
)

// UnknownLibraryError is returned when import("name") has no matching -l directory.
type UnknownLibraryError struct {
	Name string
}

func (e *UnknownLibraryError) Error() string {
	if e == nil || e.Name == "" {
		return "library name is empty"
	}
	return "unknown library " + e.Name
}

// LibrarySet maps a library name to the directory that was given for it.
type LibrarySet map[string]string

// Clone returns a copy of the set. A nil set clones to an empty set.
func (s LibrarySet) Clone() LibrarySet {
	out := LibrarySet{}
	for name, dir := range s {
		out[name] = dir
	}
	return out
}

// Register adds name → dir. The same directory may be registered twice.
// A different directory for an existing name is an error.
func (s LibrarySet) Register(name, dir string) error {
	if s == nil {
		return fmt.Errorf("library set is nil")
	}
	if name == "" {
		return fmt.Errorf("library name is empty")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	if existing, ok := s[name]; ok && existing != abs {
		return fmt.Errorf("library %s given more than once", name)
	}
	s[name] = abs
	return nil
}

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
		return "", ErrBothEntries
	case lib:
		return "library", nil
	case app:
		return "app", nil
	default:
		return "", ErrNoEntry
	}
}

// DiscoverAppLibraries registers immediate child directories of an app that
// contain lib.boq. The library name comes from that lib.boq.
func DiscoverAppLibraries(appDir string) (LibrarySet, error) {
	return DiscoverAppLibrariesTrace(appDir, nil)
}

// DiscoverAppLibrariesTrace is DiscoverAppLibraries with optional verbose logging.
func DiscoverAppLibrariesTrace(appDir string, log *trace.Logger) (LibrarySet, error) {
	set := LibrarySet{}
	entries, err := os.ReadDir(appDir)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() || entry.Name() == "build" {
			continue
		}
		dir := filepath.Join(appDir, entry.Name())
		libPath := filepath.Join(dir, LibFile)
		if !fileExists(libPath) {
			continue
		}
		log.Printf("internal library path %s", dir)
		name, err := LibraryName(libPath)
		if err != nil {
			return nil, fmt.Errorf("internal library path %s: %s", dir, err)
		}
		log.Printf("  library %q", name)
		if err := set.Register(name, dir); err != nil {
			return nil, err
		}
	}
	return set, nil
}

// LoadLibrarySet reads each library directory and indexes it by the name in lib.boq.
func LoadLibrarySet(paths []string) (LibrarySet, error) {
	return LoadLibrarySetTrace(paths, nil)
}

// LoadLibrarySetTrace is LoadLibrarySet with optional verbose path checks.
func LoadLibrarySetTrace(paths []string, log *trace.Logger) (LibrarySet, error) {
	set := LibrarySet{}
	for _, path := range paths {
		log.Printf("library path %s", path)
		if path == "" {
			return nil, fmt.Errorf("library path is empty")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		log.Printf("  resolved %s", abs)
		info, err := os.Stat(abs)
		if err != nil {
			log.Printf("  stat failed: %s", err)
			return nil, fmt.Errorf("library path %s: %s", path, err)
		}
		if !info.IsDir() {
			log.Printf("  not a directory")
			return nil, fmt.Errorf("library path %s is not a directory", path)
		}
		libPath := filepath.Join(abs, LibFile)
		log.Printf("  checking %s", libPath)
		if !fileExists(libPath) {
			log.Printf("  missing lib.boq")
			return nil, fmt.Errorf("library path %s has no lib.boq", path)
		}
		name, err := LibraryName(libPath)
		if err != nil {
			return nil, fmt.Errorf("library path %s: %s", path, err)
		}
		log.Printf("  library %q", name)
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
		return "", &UnknownLibraryError{}
	}
	if s == nil {
		return "", &UnknownLibraryError{Name: name}
	}
	dir, ok := s[name]
	if !ok {
		return "", &UnknownLibraryError{Name: name}
	}
	return dir, nil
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
