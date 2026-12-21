package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq/compiler"
	"github.com/bosley/boq/kit"
	"github.com/bosley/boq/origin"
	"github.com/bosley/boq/repl"
	"github.com/bosley/boq/vm"
)

func main() {
	compileOnly := flag.Bool("c", false, "compile source to bytecode")
	output := flag.String("o", "", "output bytecode path")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		if *compileOnly || *output != "" {
			fail("compile requires a source file")
		}
		repl.Start(os.Stdin, os.Stdout)
		return
	}
	if len(args) > 1 {
		fail("expected a single source or bytecode file")
	}

	path := args[0]
	if strings.HasSuffix(path, ".boqc") {
		if *compileOnly || *output != "" {
			fail("cannot compile a bytecode file")
		}
		runBytecodeFile(path)
		return
	}

	bytecode := compileSource(path)
	if *compileOnly {
		outPath := bytecodeOutputPath(path, *output)
		if err := bytecode.Save(outPath); err != nil {
			fail("%s", err)
		}
		fmt.Println(outPath)
		return
	}

	runBytecode(bytecode)
}

func compileSource(path string) compiler.Bytecode {
	originator := origin.FromFile(path)
	originator.Reset()

	if !originator.Ready() {
		fail("file not found: %s", path)
	}

	bytecode := originator.Bytecode()
	if errs := originator.Errors(); len(errs) > 0 {
		failErrors(errs)
	}
	return bytecode
}

func runBytecodeFile(path string) {
	if !kit.FileExists(path) {
		fail("file not found: %s", path)
	}

	var bytecode compiler.Bytecode
	if err := bytecode.Load(path); err != nil {
		fail("%s", err)
	}
	runBytecode(bytecode)
}

func runBytecode(bytecode compiler.Bytecode) {
	machine := vm.New(&bytecode)
	if err := machine.Run(); err != nil {
		fail("vm error: %s", err)
	}

	lastPopped := machine.LastPoppedStackElement()
	if lastPopped != nil {
		fmt.Println(lastPopped.Inspect())
	}
}

func bytecodeOutputPath(src, override string) string {
	if override != "" {
		return override
	}
	if strings.HasSuffix(src, ".boq") {
		return strings.TrimSuffix(src, ".boq") + ".boqc"
	}
	return filepath.Clean(src) + ".boqc"
}

func failErrors(errs []string) {
	fmt.Fprintf(os.Stderr, "%d errors:\n", len(errs))
	for _, err := range errs {
		fmt.Fprintf(os.Stderr, "\t%s\n", err)
	}
	os.Exit(1)
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
