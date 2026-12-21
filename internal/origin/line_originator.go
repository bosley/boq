package origin

import (
	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/parser"
)

const replFilename = "<repl>"

func FromLine(data string) Originator {
	return &lineOrigin{
		data:    data,
		errors:  make([]diag.Diagnostic, 0),
		sources: map[string]string{replFilename: data},
	}
}

type lineOrigin struct {
	data    string
	errors  []diag.Diagnostic
	sources map[string]string
}

var _ Originator = (*lineOrigin)(nil)

func (x *lineOrigin) Reset() {
	x.errors = make([]diag.Diagnostic, 0)
	x.sources = map[string]string{replFilename: x.data}
}

func (x *lineOrigin) Ast() *ast.RootNode {
	result, errs := parser.ParseFile(replFilename, x.data)
	if len(errs) > 0 {
		x.errors = append(x.errors, errs...)
		return nil
	}
	return result
}

func (x *lineOrigin) Bytecode() compiler.Bytecode {
	a := x.Ast()
	if a == nil || len(x.errors) > 0 {
		return compiler.Bytecode{}
	}
	c := compiler.New()
	c.SetSource(replFilename, x.data)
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

func (x *lineOrigin) Errors() []diag.Diagnostic {
	return x.errors
}

func (x *lineOrigin) Sources() map[string]string {
	return x.sources
}

func (x *lineOrigin) Ready() bool {
	return len(x.data) > 0
}
