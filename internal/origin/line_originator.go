package origin

import (
	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/parser"
)

func FromLine(data string) Originator {
	return &lineOrigin{
		data:   data,
		errors: make([]string, 0),
	}
}

type lineOrigin struct {
	data   string
	errors []string
}

var _ Originator = (*lineOrigin)(nil)

func (x *lineOrigin) Reset() {
	x.errors = make([]string, 0)
}

func (x *lineOrigin) Ast() *ast.RootNode {
	result, errs := parser.Parse(x.data)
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
	e := c.Compile(a)
	if e != nil {
		x.errors = append(x.errors, e.Error())
		return compiler.Bytecode{}
	}
	return *c.Bytecode()
}

func (x *lineOrigin) Errors() []string {
	return x.errors
}

func (x *lineOrigin) Ready() bool {
	return len(x.data) > 0
}
