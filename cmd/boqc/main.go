package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bosley/boq"
	"github.com/bosley/boq/internal/build"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/repl"
)

type libFlags []string

func (l *libFlags) String() string {
	return strings.Join(*l, ",")
}

func (l *libFlags) Set(value string) error {
	*l = append(*l, value)
	return nil
}

func main() {
	compileOnly, output, libraries, args, err := parseCLI(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		fail("%s", err)
	}
	if output != "" {
		compileOnly = true
	}

	if len(args) == 0 {
		if compileOnly || output != "" {
			failDiag(diag.Driver(diag.E0002, "compile requires a source file"))
		}
		repl.Start(os.Stdin, os.Stdout)
		return
	}
	if len(args) > 1 {
		failDiag(diag.Driver(diag.E0003, "expected a single source or bytecode file"))
	}

	path := args[0]
	if build.IsDir(path) {
		runDir(path, compileOnly, output, libraries)
		return
	}
	if strings.HasSuffix(path, ".boqc") {
		if compileOnly || output != "" {
			failDiag(diag.Driver(diag.E0004, "cannot compile a bytecode file"))
		}
		runPath(path, libraries)
		return
	}

	prog := buildProgram(path, libraries)
	if compileOnly {
		if err := prog.Compile(); err != nil {
			failProgram(err)
		}
		outPath := bytecodeOutputPath(path, output)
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

func parseCLI(argv []string) (bool, string, []string, []string, error) {
	fs := flag.NewFlagSet("boqc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	compileOnly := fs.Bool("c", false, "compile source to bytecode")
	output := fs.String("o", "", "output bytecode path")
	var libraries libFlags
	fs.Var(&libraries, "l", "library directory containing lib.boq")

	var positional []string
	args := argv
	for {
		if err := fs.Parse(args); err != nil {
			return false, "", nil, nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
	return *compileOnly, *output, []string(libraries), positional, nil
}

func runDir(path string, compileOnly bool, output string, libraries []string) {
	builder := boq.New().Dir(path)
	for _, lib := range libraries {
		builder.Library(lib)
	}
	prog, err := builder.Build()
	if err != nil {
		failProgram(err)
	}
	if compileOnly {
		if err := prog.Compile(); err != nil {
			failProgram(err)
		}
		outPath := prog.Artifact()
		if output != "" {
			outPath = output
			if err := prog.Save(outPath); err != nil {
				failProgram(err)
			}
		}
		fmt.Println(outPath)
		return
	}
	if err := prog.Run(); err != nil {
		failProgram(err)
	}
}

func buildProgram(path string, libraries []string) *boq.Program {
	builder := boq.New().File(path)
	for _, lib := range libraries {
		builder.Library(lib)
	}
	prog, err := builder.Build()
	if err != nil {
		failProgram(err)
	}
	return prog
}

func runPath(path string, libraries []string) {
	prog := buildProgram(path, libraries)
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
