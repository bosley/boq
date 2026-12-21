package origin

import (
	"os"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/parser"
)

func FromFile(path string) Originator {
	return FromFileWithLibraries(path, nil)
}

// FromFileWithLibraries compiles a source file with the given library directories.
func FromFileWithLibraries(path string, libraries project.LibrarySet) Originator {
	return &fileOrigin{
		path:      path,
		errors:    make([]diag.Diagnostic, 0),
		sources:   make(map[string]string),
		libraries: libraries,
	}
}

type fileOrigin struct {
	path      string
	source    string
	errors    []diag.Diagnostic
	sources   map[string]string
	libraries project.LibrarySet
}

var _ Originator = (*fileOrigin)(nil)

func (x *fileOrigin) load() string {
	result, err := os.ReadFile(x.path)
	if err != nil {
		code := diag.E0005
		msg := "failed to read source file: " + err.Error()
		if os.IsNotExist(err) {
			code = diag.E0001
			msg = "source file not found: " + x.path
		}
		x.errors = append(x.errors, diag.Driver(code, msg))
		return ""
	}
	x.source = string(result)
	x.sources[x.path] = x.source
	return x.source
}

func (x *fileOrigin) Reset() {
	x.errors = make([]diag.Diagnostic, 0)
	x.sources = make(map[string]string)
	x.source = ""
}

func (x *fileOrigin) Ast() *ast.RootNode {
	src := x.load()
	if len(x.errors) > 0 {
		return nil
	}

	result, errs := parser.ParseFile(x.path, src)
	if len(errs) > 0 {
		x.errors = append(x.errors, errs...)
		return nil
	}
	return result
}

func (x *fileOrigin) Bytecode() compiler.Bytecode {
	a := x.Ast()
	if a == nil || len(x.errors) > 0 {
		return compiler.Bytecode{}
	}
	c := compiler.NewWithFile(x.path)
	c.SetSource(x.path, x.source)
	c.SetLibraries(x.libraries)
	e := c.Compile(a)
	for path, src := range c.Sources() {
		x.sources[path] = src
	}
	if e != nil {
		x.errors = append(x.errors, diag.FromError(e)...)
		return compiler.Bytecode{}
	}
	return *c.Bytecode()
}

func (x *fileOrigin) Errors() []diag.Diagnostic {
	return x.errors
}

func (x *fileOrigin) Sources() map[string]string {
	return x.sources
}

func (x *fileOrigin) Ready() bool {
	info, err := os.Stat(x.path)
	return err == nil && !info.IsDir()
}
