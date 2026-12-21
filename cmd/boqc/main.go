package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/repl"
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
		runPath(path)
		return
	}

	prog := buildProgram(path)
	if *compileOnly {
		if err := prog.Compile(); err != nil {
			failProgram(err)
		}
		outPath := bytecodeOutputPath(path, *output)
		if err := prog.Save(outPath); err != nil {
			failProgram(err)
		}
		fmt.Println(outPath)
		return
	}

	if err := prog.Run(); err != nil {
		failProgram(err)
	}
}

func buildProgram(path string) *boq.Program {
	prog, err := boq.New().File(path).Build()
	if err != nil {
		failProgram(err)
	}
	return prog
}

func runPath(path string) {
	prog := buildProgram(path)
	if err := prog.Run(); err != nil {
		failProgram(err)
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

func failProgram(err error) {
	var ee *boq.Error
	if errors.As(err, &ee) {
		if len(ee.Diagnostics) > 0 {
			ee.Render(os.Stderr, boq.ColorEnabled(os.Stderr), ee.Abort)
			os.Exit(1)
		}
		fail("%s", ee.Error())
	}
	fail("%s", err)
}

func failDiag(d diag.Diagnostic) {
	diag.Render(os.Stderr, []diag.Diagnostic{d}, nil, diag.ColorEnabled(os.Stderr), false)
	os.Exit(1)
}

func fail(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
