package main

import (
	"errors"
	"flag"
	"fmt"
	"time"

	"github.com/bosley/boq"
	"github.com/bosley/boq/internal/evaluator"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/parser"
)

var engine = flag.String("engine", "vm", "use 'vm' or 'eval'")
var input = `
let fibonacci = func(x) {
	if (x == 0) {
		0
	} else {
		if (x == 1) {
			return 1;
		} else {
			fibonacci(x - 1) + fibonacci(x - 2);
		}
	}
};
fibonacci(35);
`

func main() {
	flag.Parse()

	var duration time.Duration
	var result string

	if *engine == "vm" {
		prog, err := boq.New().Source("bench.boq", input).Build()
		if err != nil {
			fmt.Printf("Compiler error: %s", err)
			return
		}
		if err := prog.Compile(); err != nil {
			fmt.Printf("Compiler error: %s", err)
			return
		}

		start := time.Now()
		err = prog.Run()
		if err != nil {
			fmt.Printf("VM error: %s", runtimeMessage(err))
			return
		}

		duration = time.Since(start)
		result = prog.Result()
	} else {
		l := lexer.New(input)
		p := parser.New(l)
		program := p.ParseProgram()

		env := object.NewEnvironment()
		start := time.Now()
		evaluated := evaluator.Eval(program, env)
		duration = time.Since(start)
		if evaluated != nil {
			result = evaluated.Inspect()
		} else {
			result = "null"
		}
	}

	fmt.Printf(
		"engine=%s, result=%s, duration=%s\n",
		*engine,
		result,
		duration,
	)
}

func runtimeMessage(err error) string {
	var ee *boq.Error
	if errors.As(err, &ee) && ee.Kind == boq.KindRuntime {
		return ee.Message
	}
	return err.Error()
}
