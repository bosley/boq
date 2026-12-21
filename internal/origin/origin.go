package origin

import (
	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
)

// Something that produces/ contains source code that can be compiled
type Originator interface {

	// Attempt to parse the originator data
	// May return nil, check Error() for failure(s)
	Ast() *ast.RootNode

	// Attempt to compile the target
	// May return nil, check Error() for failure(s)
	Bytecode() compiler.Bytecode

	// Check for any and all errors that have accumulated since the last Ast() or Bytecode()
	// call
	Errors() []diag.Diagnostic

	// Sources returns source text keyed by the file names used in diagnostics.
	Sources() map[string]string

	// Specifies if the Originator dictates if the state is "ready" to have Ast() or Bytecode()
	// executed. This interface does not enforce Read() to check for Error() first.
	// One should not assume the implementation details of the originator
	Ready() bool

	// Implementation dependant; but this _should_ ensure that the Errors() are cleared
	// and that the user can at least check for Read()
	Reset()
}
