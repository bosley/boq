package compiler

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/trace"
	"github.com/bosley/boq/parser"
)

// CycleError reports a library import cycle.
type CycleError struct {
	Name string
}

func (e *CycleError) Error() string {
	if e == nil || e.Name == "" {
		return "library cycle"
	}
	return fmt.Sprintf("library cycle: %s", e.Name)
}

// NameMismatchError reports that a library directory declared a different name.
type NameMismatchError struct {
	Imported string
	Found    string
}

func (e *NameMismatchError) Error() string {
	if e == nil {
		return "library name mismatch"
	}
	if e.Found == "" {
		return fmt.Sprintf("library name mismatch: `%s` has no library name", e.Imported)
	}
	return fmt.Sprintf("library name mismatch: imported `%s`, found `%s`", e.Imported, e.Found)
}

// UnitCompileError wraps a library or app compile failure and keeps the inner error.
type UnitCompileError struct {
	Kind string
	Path string
	Err  error
}

func (e *UnitCompileError) Error() string {
	if e == nil {
		return "unit failed to compile"
	}
	if e.Err == nil {
		return fmt.Sprintf("%s failed to compile: %s", e.Kind, e.Path)
	}
	return fmt.Sprintf("%s failed to compile: %s", e.Kind, e.Err.Error())
}

func (e *UnitCompileError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func isSourceImport(path string) bool {
	return project.IsSourceImport(path)
}

func (c *Compiler) loadLibrary(pathLit *ast.StringLiteral) (int, []Export, error) {
	name := pathLit.Value
	c.trace.Printf("  import %s", name)
	if c.loadingLibs[name] {
		return 0, nil, c.diag(pathLit.Token, diag.E0321, fmt.Sprintf("library cycle: `%s`", name), "library cycle")
	}
	if idx, ok := c.compiledLibs[name]; ok {
		c.trace.Printf("    already linked %s", name)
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
		return 0, nil, c.libraryDiag(pathLit, err)
	}
	if unit.Name != "" && unit.Name != name {
		return 0, nil, c.diag(pathLit.Token, diag.E0320, fmt.Sprintf("library name mismatch: imported `%s`, found `%s`", name, unit.Name), "name mismatch")
	}

	page := PageFromUnit(unit)
	idx := len(c.pages)
	c.pages = append(c.pages, page)
	c.compiledLibs[name] = idx
	c.trace.Printf("    linked library %s", name)
	return idx, page.Exports, nil
}

func (c *Compiler) libraryDiag(pathLit *ast.StringLiteral, err error) error {
	var unknown *project.UnknownLibraryError
	if errors.As(err, &unknown) {
		return c.diag(pathLit.Token, diag.E0319, err.Error(), "library import failed")
	}
	var cycle *CycleError
	if errors.As(err, &cycle) {
		return c.diag(pathLit.Token, diag.E0321, err.Error(), "library cycle")
	}
	var mismatch *NameMismatchError
	if errors.As(err, &mismatch) {
		return c.diag(pathLit.Token, diag.E0320, err.Error(), "name mismatch")
	}

	inner := diagnosticsFrom(err)
	if hasNumbered(inner) {
		note := diag.New(
			diag.E0322,
			diag.CategoryCompile,
			c.sourcePath,
			pathLit.Token,
			fmt.Sprintf("library `%s` failed to compile", pathLit.Value),
			"library import failed",
		)
		return diag.Errors(append(inner, note))
	}
	return c.diag(pathLit.Token, diag.E0322, err.Error(), "library import failed")
}

func diagnosticsFrom(err error) []diag.Diagnostic {
	if err == nil {
		return nil
	}
	var unit *UnitCompileError
	if errors.As(err, &unit) {
		return diagnosticsFrom(unit.Err)
	}
	return diag.FromError(err)
}

func hasNumbered(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Code != "" {
			return true
		}
	}
	return false
}

func (c *Compiler) compileLibraryNamed(name string) (*Bytecode, error) {
	dir, err := c.libraries.Dir(name)
	if err != nil {
		c.trace.Printf("    lookup %s failed: %s", name, err)
		return nil, err
	}
	c.trace.Printf("    lookup %s -> %s", name, dir)
	c.trace.Printf("    compile library %s from source", name)
	return compileLibraryDir(dir, c.libraryLoader, c.libraries, c.loadingLibs, c.moduleNames(), c.trace)
}

// CompileLibraryDir compiles a library directory's lib.boq.
func CompileLibraryDir(dir string) (*Bytecode, error) {
	return compileLibraryDir(dir, nil, nil, map[string]bool{}, nil, nil)
}

// CompileLibraryDirWithLoader compiles a library directory with a cache loader.
func CompileLibraryDirWithLoader(dir string, loader LibraryLoader, libraries project.LibrarySet) (*Bytecode, error) {
	return CompileLibraryDirWithLoaderTrace(dir, loader, libraries, nil)
}

// CompileLibraryDirWithLoaderTrace compiles a library directory with verbose logging.
func CompileLibraryDirWithLoaderTrace(dir string, loader LibraryLoader, libraries project.LibrarySet, log *trace.Logger) (*Bytecode, error) {
	return CompileLibraryDirWithLoaderTraceModules(dir, loader, libraries, nil, log)
}

// CompileLibraryDirWithLoaderTraceModules compiles a library with native module names.
func CompileLibraryDirWithLoaderTraceModules(dir string, loader LibraryLoader, libraries project.LibrarySet, modules []string, log *trace.Logger) (*Bytecode, error) {
	return compileLibraryDir(dir, loader, libraries, map[string]bool{}, modules, log)
}

func compileLibraryDir(dir string, loader LibraryLoader, libraries project.LibrarySet, loading map[string]bool, modules []string, log *trace.Logger) (*Bytecode, error) {
	path := filepath.Join(dir, project.LibFile)
	log.Printf("  parse %s", path)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read library `%s`: %s", path, err)
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return nil, &UnitCompileError{Kind: "library", Path: path, Err: diag.Errors(errs)}
	}
	log.Printf("  compile %s", path)
	c := NewWithFile(path)
	c.SetSource(path, string(src))
	c.SetEntryKind(KindLibrary)
	c.SetTrace(log)
	c.libraryLoader = loader
	c.libraries = libraries
	c.SetModules(modules)
	if loading != nil {
		c.loadingLibs = loading
	}
	if err := c.Compile(program); err != nil {
		return nil, &UnitCompileError{Kind: "library", Path: path, Err: err}
	}
	bc := c.Bytecode()
	if bc.Name == "" {
		return nil, &NameMismatchError{Imported: path}
	}
	return bc, nil
}

// CompileAppDir compiles an app directory's app.boq.
func CompileAppDir(dir string) (*Bytecode, error) {
	return CompileAppDirWithLoader(dir, nil, nil)
}

// CompileAppDirWithLoader compiles an app directory with a cache loader.
func CompileAppDirWithLoader(dir string, loader LibraryLoader, libraries project.LibrarySet) (*Bytecode, error) {
	return CompileAppDirWithLoaderTrace(dir, loader, libraries, nil)
}

// CompileAppDirWithLoaderTrace compiles an app directory with verbose logging.
func CompileAppDirWithLoaderTrace(dir string, loader LibraryLoader, libraries project.LibrarySet, log *trace.Logger) (*Bytecode, error) {
	return CompileAppDirWithLoaderTraceModules(dir, loader, libraries, nil, log)
}

// CompileAppDirWithLoaderTraceModules compiles an app with native module names.
func CompileAppDirWithLoaderTraceModules(dir string, loader LibraryLoader, libraries project.LibrarySet, modules []string, log *trace.Logger) (*Bytecode, error) {
	path := filepath.Join(dir, project.AppFile)
	log.Printf("  parse %s", path)
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("cannot read app `%s`: %s", path, err)
	}
	program, errs := parser.ParseFile(path, string(src))
	if len(errs) > 0 {
		return nil, &UnitCompileError{Kind: "app", Path: path, Err: diag.Errors(errs)}
	}
	log.Printf("  compile %s", path)
	c := NewWithFile(path)
	c.SetSource(path, string(src))
	c.SetEntryKind(KindApp)
	c.SetTrace(log)
	c.libraryLoader = loader
	c.libraries = libraries
	c.SetModules(modules)
	if err := c.Compile(program); err != nil {
		return nil, &UnitCompileError{Kind: "app", Path: path, Err: err}
	}
	return c.Bytecode(), nil
}
