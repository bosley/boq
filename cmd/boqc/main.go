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
	"github.com/bosley/boq/internal/trace"
)

type libFlags []string

func (l *libFlags) String() string {
	return strings.Join(*l, ",")
}

func (l *libFlags) Set(value string) error {
	*l = append(*l, value)
	return nil
}

type cliOptions struct {
	compileOnly bool
	output      string
	libraries   []string
	verbose     bool
	args        []string
}

func main() {
	opts, err := parseCLI(os.Args[1:])
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			os.Exit(0)
		}
		fail("%s", err)
	}
	if opts.output != "" {
		opts.compileOnly = true
	}

	var log *trace.Logger
	if opts.verbose {
		log = trace.New(os.Stderr)
	}

	if len(opts.args) == 0 {
		if opts.compileOnly || opts.output != "" {
			failDiag(diag.Driver(diag.E0002, "compile requires a source file"))
		}
		repl.Start(os.Stdin, os.Stdout)
		return
	}
	if len(opts.args) > 1 {
		failDiag(diag.Driver(diag.E0003, "expected a single source or bytecode file"))
	}

	path := opts.args[0]
	log.Printf("flags compile=%v output=%q libraries=%v verbose=%v", opts.compileOnly, opts.output, opts.libraries, opts.verbose)
	if isDir(path) {
		runDir(path, opts, log)
		return
	}
	if strings.HasSuffix(path, ".boqc") {
		if opts.compileOnly || opts.output != "" {
			failDiag(diag.Driver(diag.E0004, "cannot compile a bytecode file"))
		}
		runPath(path, opts, log)
		return
	}

	prog := buildProgram(path, opts, log)
	if opts.compileOnly {
		if err := prog.Compile(); err != nil {
			failProgram(err)
		}
		outPath := bytecodeOutputPath(path, opts.output)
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

func parseCLI(argv []string) (cliOptions, error) {
	fs := flag.NewFlagSet("boqc", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	compileOnly := fs.Bool("c", false, "compile source to bytecode")
	output := fs.String("o", "", "output bytecode path")
	verbose := fs.Bool("v", false, "print build and compile stages")
	var libraries libFlags
	fs.Var(&libraries, "l", "library directory containing lib.boq")

	var positional []string
	args := argv
	for {
		if err := fs.Parse(args); err != nil {
			return cliOptions{}, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			break
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
	return cliOptions{
		compileOnly: *compileOnly,
		output:      *output,
		libraries:   []string(libraries),
		verbose:     *verbose,
		args:        positional,
	}, nil
}

func runDir(path string, opts cliOptions, log *trace.Logger) {
	builder := withVerbose(boq.New().Stdlib().Dir(path), opts, log)
	for _, lib := range opts.libraries {
		builder.Library(lib)
	}
	prog, err := builder.Build()
	if err != nil {
		failProgram(err)
	}
	if opts.compileOnly {
		if err := prog.Compile(); err != nil {
			failProgram(err)
		}
		outPath := prog.Artifact()
		if opts.output != "" {
			outPath = opts.output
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

func buildProgram(path string, opts cliOptions, log *trace.Logger) *boq.Program {
	builder := withVerbose(boq.New().Stdlib().File(path), opts, log)
	for _, lib := range opts.libraries {
		builder.Library(lib)
	}
	prog, err := builder.Build()
	if err != nil {
		failProgram(err)
	}
	return prog
}

func runPath(path string, opts cliOptions, log *trace.Logger) {
	prog := buildProgram(path, opts, log)
	if err := prog.Run(); err != nil {
		failProgram(err)
	}
}

func withVerbose(builder *boq.Builder, opts cliOptions, log *trace.Logger) *boq.Builder {
	if opts.verbose {
		return builder.Verbose(os.Stderr)
	}
	return builder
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

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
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
