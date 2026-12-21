package origin

import (
	"os"
	"path/filepath"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/parser"
)

func FromFile(path string) Originator {
	return &fileOrigin{
		path:   path,
		errors: make([]string, 0),
	}
}

type fileOrigin struct {
	path   string
	errors []string
}

var _ Originator = (*fileOrigin)(nil)

func (x *fileOrigin) load() string {
	result, err := os.ReadFile(x.path)
	if err != nil {
		x.errors = append(x.errors, err.Error())
		return ""
	}
	return string(result)
}

func (x *fileOrigin) Reset() {
	x.errors = make([]string, 0)
}

func (x *fileOrigin) Ast() *ast.RootNode {
	src := x.load()
	if len(x.errors) > 0 {
		return nil
	}

	result, errs := parser.Parse(src)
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
	c := compiler.NewWithDir(filepath.Dir(x.path))
	e := c.Compile(a)
	if e != nil {
		x.errors = append(x.errors, e.Error())
		return compiler.Bytecode{}
	}
	return *c.Bytecode()
}

func (x *fileOrigin) Errors() []string {
	return x.errors
}

func (x *fileOrigin) Ready() bool {
	info, err := os.Stat(x.path)
	return err == nil && !info.IsDir()
}
