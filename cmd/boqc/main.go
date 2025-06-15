package main

import (
	"context"
	"fmt"
	"os"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/evaluator"
	"github.com/bosley/boq/object"
	"github.com/bosley/boq/origin"
	"github.com/bosley/boq/repl"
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

	fmt.Println(evaluateAst(program).Inspect())
}
func evaluateAst(program *ast.RootNode) object.Object {
	env := object.NewEnvironment()
	evaluator := evaluator.New(context.Background())
	return evaluator.Eval(program, env)
}
