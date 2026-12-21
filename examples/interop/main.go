package main

import (
	"fmt"
	"os"

	"github.com/bosley/boq"
)

func greet(name string) string {
	return "hello, " + name
}

func add(a, b int64) int64 {
	return a + b
}

func lookup(values map[string]int64, key string) int64 {
	return values[key]
}

func main() {
	prog, err := boq.New().
		File("examples/interop/script.boq").
		Library("examples/interop/math").
		Extern("greet", greet).
		Extern("add", add).
		Extern("appName", "interop").
		Extern("retries", 3).
		Extern("names", []string{"boq", "host"}).
		Extern("lookup", lookup).
		Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := prog.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	modules, err := boq.New().
		File("examples/interop/modules.boq").
		Stdlib().
		Module("demo", map[string]any{
			"greet": greet,
		}).
		Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := modules.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	rejected, err := boq.New().
		Source("assign.boq", "extern greet;\ngreet = func(x) { x };\n").
		Extern("greet", greet).
		Build()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := rejected.Run(); err != nil {
		fmt.Println("rejected reassignment:")
		if boqErr, ok := err.(*boq.Error); ok {
			boqErr.Render(os.Stdout, false, boqErr.Abort)
			return
		}
		fmt.Println(err)
		return
	}
	fmt.Fprintln(os.Stderr, "expected greet reassignment to fail")
	os.Exit(1)
}
