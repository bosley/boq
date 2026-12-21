// Package boq compiles and runs Boq programs.
//
// Hosts configure a Builder, then Compile, Save, or Run the resulting Program.
// Compiler and VM details stay behind this API so the same path can serve the
// boqc driver and programs that embed Boq.
package boq

import (
	"errors"
	"os"

	"github.com/bosley/boq/internal/build"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/origin"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/trace"
	"github.com/bosley/boq/internal/vm"
	"github.com/bosley/boq/parser"
)

// Program holds one configured program and the bytecode produced from it.
type Program struct {
	kind         inputKind
	file         string
	sourceName   string
	sourceText   string
	bytecodeFile string
	dir          string
	artifact     string
	unitKind     string

	bytecode    compiler.Bytecode
	compiled    bool
	machine     *vm.VM
	ran         bool
	result      string
	externs     map[string]object.Object
	libraries   project.LibrarySet
	modules     map[string]object.Object
	moduleNames []string
	trace       *trace.Logger
}

// Compile parses and compiles source into bytecode. Bytecode inputs cannot be
// compiled again.
func (p *Program) Compile() error {
	if p.kind == inputBytecode {
		return configError("cannot compile a bytecode file")
	}

	p.compiled = false
	p.machine = nil
	p.ran = false
	p.result = ""
	p.bytecode = compiler.Bytecode{}

	switch p.kind {
	case inputFile:
		return p.compileFile()
	case inputSource:
		return p.compileSource()
	case inputDir:
		return p.compileDir()
	default:
		return configError("program has no source to compile")
	}
}

// Save writes compiled bytecode to path. Source inputs are compiled first when
// needed.
func (p *Program) Save(path string) error {
	if err := p.ensureBytecode(); err != nil {
		return err
	}
	p.trace.Printf("write %s", path)
	if err := p.bytecode.Save(path); err != nil {
		return compileError(err.Error(), []diag.Diagnostic{
			diag.Driver(diag.E0006, err.Error()),
		}, nil, false)
	}
	return nil
}

// Run compiles or loads bytecode if needed, then executes it on the VM.
func (p *Program) Run() error {
	if err := p.ensureBytecode(); err != nil {
		return err
	}

	if p.kind == inputDir && p.unitKind == compiler.KindLibrary {
		p.trace.Printf("run library tests for %s", p.bytecode.Name)
		if err := build.RunLibraryTestsTraceModules(p.dir, p.bytecode.Name, &p.bytecode, p.libraries, p.moduleNames, p.modules, p.trace); err != nil {
			return libraryTestError(err)
		}
		p.ran = true
		p.result = "null"
		return nil
	}

	p.trace.Printf("run")
	machine := vm.NewWithHost(&p.bytecode, p.externs, p.modules)
	p.machine = machine
	p.ran = false
	p.result = ""
	if err := machine.Run(); err != nil {
		return runtimeError(err)
	}
	p.ran = true
	p.result = inspectResult(machine)
	return nil
}

// Result returns the inspected last VM value, or "null" when no value is
// available.
func (p *Program) Result() string {
	if !p.ran {
		return "null"
	}
	return p.result
}

func (p *Program) ensureBytecode() error {
	if p.compiled {
		return nil
	}
	if p.kind == inputBytecode {
		return p.loadBytecode()
	}
	return p.Compile()
}

func (p *Program) compileFile() error {
	p.trace.Printf("input %s (source file)", p.file)
	originator := origin.FromFileWithLibrariesTraceModules(p.file, p.libraries, p.moduleNames, p.trace)
	originator.Reset()

	if !originator.Ready() {
		return compileError(
			"source file not found: "+p.file,
			[]diag.Diagnostic{diag.Driver(diag.E0001, "source file not found: "+p.file)},
			nil,
			false,
		)
	}

	bytecode := originator.Bytecode()
	if errs := originator.Errors(); len(errs) > 0 {
		return compileError(diag.Errors(errs).Error(), errs, originator.Sources(), true)
	}

	p.bytecode = bytecode
	p.compiled = true
	return nil
}

func (p *Program) compileDir() error {
	kind, err := project.EntryKind(p.dir)
	if err != nil {
		p.trace.Printf("input %s (directory)", p.dir)
		code := diag.E0007
		if errors.Is(err, project.ErrBothEntries) {
			code = diag.E0008
		}
		return compileError(err.Error(), []diag.Diagnostic{diag.Driver(code, err.Error())}, nil, false)
	}
	p.trace.Printf("input %s (%s directory)", p.dir, kind)
	result, err := build.BuildDirTraceModules(p.dir, p.libraries, p.moduleNames, p.trace)
	if err != nil {
		return dirCompileError(err)
	}
	p.bytecode = result.Bytecode
	p.compiled = true
	p.artifact = result.Artifact
	p.unitKind = result.Kind
	if p.unitKind == "" {
		p.unitKind = kind
	}
	return nil
}

func dirCompileError(err error) error {
	diags := diagnosticsFrom(err)
	if numberedDiagnostics(diags) {
		return compileError(err.Error(), diags, sourcesFor(diags), true)
	}
	if mapped := mappedBuildDiagnostic(err); mapped.Code != "" {
		return compileError(err.Error(), []diag.Diagnostic{mapped}, nil, false)
	}
	return compileError(err.Error(), []diag.Diagnostic{diag.Driver(diag.E0010, err.Error())}, nil, false)
}

func mappedBuildDiagnostic(err error) diag.Diagnostic {
	var unknown *project.UnknownLibraryError
	if errors.As(err, &unknown) {
		return diag.Driver(diag.E0319, err.Error())
	}
	var cycle *compiler.CycleError
	if errors.As(err, &cycle) {
		return diag.Driver(diag.E0321, err.Error())
	}
	var mismatch *compiler.NameMismatchError
	if errors.As(err, &mismatch) {
		return diag.Driver(diag.E0320, err.Error())
	}
	return diag.Diagnostic{}
}

func libraryTestError(err error) error {
	notePath := ""
	inner := err
	var testErr *build.LibraryTestError
	if errors.As(err, &testErr) {
		notePath = testErr.Path
		inner = testErr.Err
	}
	diags := diagnosticsFrom(inner)
	noteMsg := err.Error()
	if notePath != "" {
		noteMsg = "library test failed: " + notePath
	}
	note := diag.Driver(diag.E0009, noteMsg)
	if numberedDiagnostics(diags) {
		return compileError(err.Error(), append(diags, note), sourcesFor(diags), true)
	}
	return compileError(err.Error(), []diag.Diagnostic{note}, nil, false)
}

func diagnosticsFrom(err error) []diag.Diagnostic {
	if err == nil {
		return nil
	}
	var unit *compiler.UnitCompileError
	if errors.As(err, &unit) {
		return diagnosticsFrom(unit.Err)
	}
	return diag.FromError(err)
}

func numberedDiagnostics(diags []diag.Diagnostic) bool {
	for _, d := range diags {
		if d.Code != "" {
			return true
		}
	}
	return false
}

func sourcesFor(diags []diag.Diagnostic) map[string]string {
	sources := map[string]string{}
	for _, d := range diags {
		path := d.Span.File
		if path == "" {
			continue
		}
		if _, ok := sources[path]; ok {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		sources[path] = string(data)
	}
	if len(sources) == 0 {
		return nil
	}
	return sources
}

// Artifact returns the directory build output path, if any.
func (p *Program) Artifact() string {
	return p.artifact
}

func (p *Program) compileSource() error {
	p.trace.Printf("input %s (source text)", p.sourceName)
	sources := map[string]string{p.sourceName: p.sourceText}

	p.trace.Printf("parse %s", p.sourceName)
	program, errs := parser.ParseFile(p.sourceName, p.sourceText)
	if len(errs) > 0 {
		return compileError(diag.Errors(errs).Error(), errs, sources, true)
	}

	p.trace.Printf("compile %s", p.sourceName)
	c := compiler.New()
	c.SetSource(p.sourceName, p.sourceText)
	c.SetLibraries(p.libraries)
	c.SetModules(p.moduleNames)
	c.SetTrace(p.trace)
	if err := c.Compile(program); err != nil {
		for path, src := range c.Sources() {
			sources[path] = src
		}
		diags := diag.FromError(err)
		return compileError(err.Error(), diags, sources, true)
	}
	for path, src := range c.Sources() {
		sources[path] = src
	}

	p.bytecode = *c.Bytecode()
	p.compiled = true
	return nil
}

func (p *Program) loadBytecode() error {
	p.trace.Printf("input %s (bytecode file)", p.bytecodeFile)
	if !fileExists(p.bytecodeFile) {
		return loadError("file not found: " + p.bytecodeFile)
	}

	p.trace.Printf("load %s", p.bytecodeFile)
	var bytecode compiler.Bytecode
	if err := bytecode.Load(p.bytecodeFile); err != nil {
		return loadError(err.Error())
	}

	p.bytecode = bytecode
	p.compiled = true
	p.ran = false
	p.result = ""
	return nil
}

func inspectResult(machine *vm.VM) string {
	obj := machine.LastPoppedStackElement()
	if obj == nil {
		return "null"
	}
	return obj.Inspect()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
