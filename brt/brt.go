package brt

import (
	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/compiler"
)

type Originator interface {
	Ast() *ast.RootNode
	Bytecode() compiler.Bytecode
	Errors() []string
	Reset()
}

type Rt struct {
	// Future runtime thing
}
