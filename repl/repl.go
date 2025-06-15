package repl

import (
	"bufio"
	"context"
	"fmt"
	"io"

	"github.com/bosley/boq/ast"
	"github.com/bosley/boq/evaluator"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/object"
	"github.com/bosley/boq/parser"
)

// Oops ...need I explain?
const Oops = `            __,__
ooooooo                                      oo
o888   888o   ooooooo  ooooooooo    oooooooo8 8888
888     888 888     888 888    888 888ooooooo 8888
888o   o888 888     888 888    888         888 88
  88ooo88     88ooo88   888ooo88   88oooooo88  oo
                       o888
`

// Start - starts REPL, passes stdin to lexer line by line
func Start(in io.Reader, out io.Writer) {
	scanner := bufio.NewScanner(in)

	env := object.NewEnvironment()

	for {
		fmt.Printf(">> ")

		scanned := scanner.Scan()
		if !scanned {
			return
		}

		line := scanner.Text()
		l := lexer.New(line)
		p := parser.New(l)

		program := p.ParseProgram()
		if len(p.Errors()) != 0 {
			printParserErrors(out, p.Errors())
			continue
		}

		evaluate(program, env, out)
	}
}

func evaluate(program *ast.RootNode, env *object.Environment, out io.Writer) {
	evaluator := evaluator.New(context.Background())
	evaluated := evaluator.Eval(program, env)
	if evaluated != nil {
		io.WriteString(out, evaluated.Inspect())
		io.WriteString(out, "\n")
	}
}

func printParserErrors(out io.Writer, errors []string) {
	io.WriteString(out, Oops)
	io.WriteString(out, "Oops! We ran into some monkey business here!\n")
	io.WriteString(out, " parser errors:\n")
	for _, msg := range errors {
		io.WriteString(out, "\t"+msg+"\n")
	}
}
