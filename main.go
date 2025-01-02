package main

import (
	"fmt"
	"os"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/compiler"
	"github.com/bosley/boq/object"
	"github.com/bosley/boq/origin"
	"github.com/bosley/boq/repl"
	"github.com/bosley/boq/vm"
)

func main() {
	// If console flag is provided, run interactive console - otherwise read file and execute
	if len(os.Args) <= 1 {
		repl.Start(os.Stdin, os.Stdout)
		return
	}

	originator := origin.FromFile(os.Args[1])
	program := originator.Ast()

	if l := originator.Errors(); len(l) > 0 {
		fmt.Println(len(l), "errors:", l)
	}

	fmt.Println(compileBytecodeAndRun(program).Inspect())
}

// Compile program to bytecode, pass to VM, and run. Returns the last popped stack element (result)
func compileBytecodeAndRun(program *ast.RootNode) object.Object {
	comp := compiler.New()

	err := comp.Compile(program)
	if err != nil {
		fmt.Printf("compiler error: %s", err)
	}

	vm := vm.New(comp.Bytecode())

	err = vm.Run()
	if err != nil {
		fmt.Printf("vm error: %s", err)
	}

	return vm.LastPoppedStackElement()
}
