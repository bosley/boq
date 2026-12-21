package repl

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/evaluator"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/origin"
	"github.com/bosley/boq/internal/stdlib"
	"github.com/bosley/boq/internal/vm"
)

const replFilename = "<repl>"

// Start - starts REPL, passes stdin to lexer line by line
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)
	constants := []object.Object{}
	globals := make([]object.Object, vm.GlobalsSize)
	symbolTable := compiler.NewSymbolTable()

	for i, v := range object.Builtins {
		symbolTable.DefineBuiltin(i, v.Name)
	}

	for {
		fmt.Printf(">> ")

		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			continue
		}

		originator := origin.FromLine(line)
		if !originator.Ready() {
			continue
		}

		program := originator.Ast()
		if errs := originator.Errors(); len(errs) > 0 || program == nil {
			printDiagnostics(out, errs, originator.Sources())
			originator.Reset()
			continue
		}

		if err := compileAndExecute(symbolTable, constants, program, globals, line, out); err != nil {
			printDiagnostics(out, diag.FromError(err), map[string]string{replFilename: line})
			continue
		}
	}
}

func evaluate(program *ast.RootNode, env *object.Environment, out io.Writer) {
	evaluated := evaluator.Eval(program, env)
	if evaluated != nil {
		io.WriteString(out, evaluated.Inspect())
		io.WriteString(out, "\n")
	}
}

func compileAndExecute(
	symbolTable *compiler.SymbolTable,
	constants []object.Object,
	program *ast.RootNode,
	globals []object.Object,
	line string,
	out io.Writer,
) error {
	comp := compiler.NewWithState(symbolTable, constants)
	comp.SetSource(replFilename, line)
	comp.SetModules(stdlib.Names())
	err := comp.Compile(program)
	if err != nil {
		return err
	}

	code := comp.Bytecode()
	constants = code.Constants

	machine := vm.NewWithGlobalsState(code, globals)
	machine.SetModules(stdlib.Modules())
	err = machine.Run()
	if err != nil {
		fmt.Fprintf(out, "Executing bytecode failed:\n %s\n", err)
	}

	lastPopped := machine.LastPoppedStackElement()
	if lastPopped != nil {
		io.WriteString(out, lastPopped.Inspect())
		io.WriteString(out, "\n")
	}

	return nil
}

func printDiagnostics(out io.Writer, errors []diag.Diagnostic, sources map[string]string) {
	color := false
	if f, ok := out.(*os.File); ok {
		color = diag.ColorEnabled(f)
	}
	diag.Render(out, errors, sources, color, false)
}
