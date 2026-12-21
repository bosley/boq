// Package boq compiles and runs Boq programs.
//
// Hosts configure a Builder, then Compile, Save, or Run the resulting Program.
// Compiler and VM details stay behind this API so the same path can serve the
// boqc driver and programs that embed Boq.
package boq

import (
	"os"

	"github.com/bosley/boq/internal/compiler"
	"github.com/bosley/boq/internal/diag"
	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/origin"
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

	bytecode compiler.Bytecode
	compiled bool
	machine  *vm.VM
	ran      bool
	result   string
	externs  map[string]object.Object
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
	originator := origin.FromFile(p.file)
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

func (p *Program) compileSource() error {
	sources := map[string]string{p.sourceName: p.sourceText}

	program, errs := parser.ParseFile(p.sourceName, p.sourceText)
	if len(errs) > 0 {
		return compileError(diag.Errors(errs).Error(), errs, sources, true)
	}

	c := compiler.New()
	c.SetSource(p.sourceName, p.sourceText)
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
