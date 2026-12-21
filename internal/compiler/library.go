package compiler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/parser"
)

func isSourceImport(path string) bool {
	return project.IsSourceImport(path)
}

func (c *Compiler) loadLibrary(pathLit *ast.StringLiteral) (int, []Export, error) {
	name := pathLit.Value
	if c.loadingLibs[name] {
		return 0, nil, c.diag(pathLit.Token, diag.E0321, fmt.Sprintf("library cycle: `%s`", name), "library cycle")
	}
	if idx, ok := c.compiledLibs[name]; ok {
		return idx, c.pages[idx].Exports, nil
	}

	c.loadingLibs[name] = true
	defer delete(c.loadingLibs, name)

	var unit *Bytecode
	var err error
	if c.libraryLoader != nil {
		unit, err = c.libraryLoader.LoadLibrary(name)
	} else {
		unit, err = c.compileLibraryNamed(name)
	}
	if err != nil {
		msg := err.Error()
		code := diag.E0319
		if strings.Contains(msg, "name mismatch") {
			code = diag.E0320
		} else if strings.Contains(msg, "cycle") {
			code = diag.E0321
		} else if strings.Contains(msg, "failed to compile") {
			code = diag.E0322
		}
		return 0, nil, c.diag(pathLit.Token, code, msg, "library import failed")
	}
	if unit.Name != "" && unit.Name != name {
		return 0, nil, c.diag(pathLit.Token, diag.E0320, fmt.Sprintf("library name mismatch: imported `%s`, found `%s`", name, unit.Name), "name mismatch")
	}

	page := PageFromUnit(unit)
	idx := len(c.pages)
	c.pages = append(c.pages, page)
	c.compiledLibs[name] = idx
	return idx, page.Exports, nil
}

func (c *Compiler) compileLibraryNamed(name string) (*Bytecode, error) {
	dir, err := c.libraries.Dir(name)
	if err != nil {
		return nil, err
	}
	return compileLibraryDir(dir, c.libraryLoader, c.libraries, c.loadingLibs)
}

// CompileLibraryDir compiles a library directory's lib.boq.
func CompileLibraryDir(dir string) (*Bytecode, error) {
	return compileLibraryDir(dir, nil, nil, map[string]bool{})
}

// CompileLibraryDirWithLoader compiles a library directory with a cache loader.
func CompileLibraryDirWithLoader(dir string, loader LibraryLoader, libraries project.LibrarySet) (*Bytecode, error) {
	return compileLibraryDir(dir, loader, libraries, map[string]bool{})
}

func compileLibraryDir(dir string, loader LibraryLoader, libraries project.LibrarySet, loading map[string]bool) (*Bytecode, error) {
	path := filepath.Join(dir, project.LibFile)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read library `%s`: %s", path, err)
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return nil, fmt.Errorf("library failed to compile: %s", errs[0].Error())
	}
	c := NewWithFile(path)
	c.SetSource(path, string(src))
	c.SetEntryKind(KindLibrary)
	c.libraryLoader = loader
	c.libraries = libraries
	if loading != nil {
		c.loadingLibs = loading
	}
	if err := c.Compile(program); err != nil {
		return nil, fmt.Errorf("library failed to compile: %s", err.Error())
	}
	bc := c.Bytecode()
	if bc.Name == "" {
		return nil, fmt.Errorf("library name mismatch: `%s` has no library name", path)
	}
	return bc, nil
}

// CompileAppDir compiles an app directory's app.boq.
func CompileAppDir(dir string) (*Bytecode, error) {
	return CompileAppDirWithLoader(dir, nil, nil)
}

// CompileAppDirWithLoader compiles an app directory with a cache loader.
func CompileAppDirWithLoader(dir string, loader LibraryLoader, libraries project.LibrarySet) (*Bytecode, error) {
	path := filepath.Join(dir, project.AppFile)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read app `%s`: %s", path, err)
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return nil, fmt.Errorf("app failed to compile: %s", errs[0].Error())
	}
	c := NewWithFile(path)
	c.SetSource(path, string(src))
	c.SetEntryKind(KindApp)
	c.libraryLoader = loader
	c.libraries = libraries
	if err := c.Compile(program); err != nil {
		return nil, fmt.Errorf("app failed to compile: %s", err.Error())
	}
	return c.Bytecode(), nil
}
