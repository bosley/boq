// Package boq compiles and runs Boq programs.
//
// Hosts configure a Builder, then Compile, Save, or Run the resulting Program.
// Compiler and VM details stay behind this API so the same path can serve the
// boqc driver and programs that embed Boq.
package boq

import (
	"os"
	"strings"

	"github.com/bosley/boq/internal/build"
	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/origin"
	"github.com/bosley/boq/internal/project"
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

	bytecode  compiler.Bytecode
	compiled  bool
	machine   *vm.VM
	ran       bool
	result    string
	externs   map[string]object.Object
	libraries project.LibrarySet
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
		if err := build.RunLibraryTests(p.dir, p.bytecode.Name, &p.bytecode, p.libraries); err != nil {
			return compileError(err.Error(), []diag.Diagnostic{
				diag.Driver(diag.E0009, err.Error()),
			}, nil, false)
		}
		p.ran = true
		p.result = "null"
		return nil
	}

	machine := vm.NewWithExterns(&p.bytecode, p.externs)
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
	originator := origin.FromFileWithLibraries(p.file, p.libraries)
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
		code := diag.E0007
		if strings.Contains(err.Error(), "both") {
			code = diag.E0008
		}
		return compileError(err.Error(), []diag.Diagnostic{diag.Driver(code, err.Error())}, nil, false)
	}
	result, err := build.BuildDir(p.dir, p.libraries)
	if err != nil {
		return compileError(err.Error(), []diag.Diagnostic{diag.Driver(diag.E0010, err.Error())}, nil, false)
	}
	p.bytecode = result.Bytecode
	p.compiled = true
	p.artifact = result.Artifact
	p.unitKind = result.Kind
	if kind == "library" {
		p.unitKind = compiler.KindLibrary
	}
	return nil
}

// Artifact returns the directory build output path, if any.
func (p *Program) Artifact() string {
	return p.artifact
}

func (p *Program) compileSource() error {
	sources := map[string]string{p.sourceName: p.sourceText}

	program, errs := parser.ParseFile(p.sourceName, p.sourceText)
	if len(errs) > 0 {
		return compileError(diag.Errors(errs).Error(), errs, sources, true)
	}

	c := compiler.New()
	c.SetSource(p.sourceName, p.sourceText)
	c.SetLibraries(p.libraries)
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
	if !fileExists(p.bytecodeFile) {
		return loadError("file not found: " + p.bytecodeFile)
	}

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
