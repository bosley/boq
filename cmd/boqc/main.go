package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/origin"
	"github.com/bosley/boq/internal/repl"
	"github.com/bosley/boq/internal/vm"
)

func main() {
	compileOnly := flag.Bool("c", false, "compile source to bytecode")
	output := flag.String("o", "", "output bytecode path")
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		if *compileOnly || *output != "" {
			failDiag(diag.Driver(diag.E0002, "compile requires a source file"))
		}
		repl.Start(os.Stdin, os.Stdout)
		return
	}
	if len(args) > 1 {
		failDiag(diag.Driver(diag.E0003, "expected a single source or bytecode file"))
	}

	path := args[0]
	if strings.HasSuffix(path, ".boqc") {
		if *compileOnly || *output != "" {
			failDiag(diag.Driver(diag.E0004, "cannot compile a bytecode file"))
		}
		runBytecodeFile(path)
		return
	}

	bytecode := compileSource(path)
	if *compileOnly {
		outPath := bytecodeOutputPath(path, *output)
		if err := bytecode.Save(outPath); err != nil {
			failDiag(diag.Driver(diag.E0006, err.Error()))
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
		failDiag(diag.Driver(diag.E0001, "source file not found: "+path))
	}

	bytecode := originator.Bytecode()
	if errs := originator.Errors(); len(errs) > 0 {
		failErrors(errs, originator.Sources())
	}
	return bytecode
}

func runBytecodeFile(path string) {
	if !fileExists(path) {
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

func failErrors(errs []diag.Diagnostic, sources map[string]string) {
	diag.Render(os.Stderr, errs, sources, diag.ColorEnabled(os.Stderr), true)
	os.Exit(1)
}

func failDiag(d diag.Diagnostic) {
	diag.Render(os.Stderr, []diag.Diagnostic{d}, nil, diag.ColorEnabled(os.Stderr), false)
	os.Exit(1)
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
