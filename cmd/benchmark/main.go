package main

import (
	"context"
	"fmt"
	"time"

	"github.com/bosley/boq/evaluator"
	"github.com/bosley/boq/lexer"
	"github.com/bosley/boq/object"
	"github.com/bosley/boq/parser"
)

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

	var duration time.Duration
	var result object.Object

	l := lexer.New(input)
	p := parser.New(l)
	program := p.ParseProgram()

	env := object.NewEnvironment()
	start := time.Now()
	evaluator := evaluator.New(context.Background())
	result = evaluator.Eval(program, env)
	duration = time.Since(start)

	fmt.Printf(
		"engine=%s, result=%s, duration=%s\n",
		"eval",
		result.Inspect(),
		duration,
	)
}
