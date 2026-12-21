package boq

import (
	"fmt"
	"io"
	"strings"

	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/project"
	"github.com/bosley/boq/internal/stdlib"
	"github.com/bosley/boq/internal/trace"
)

const bytecodeSuffix = ".boqc"

type inputKind int

const (
	inputNone inputKind = iota
	inputFile
	inputSource
	inputBytecode
	inputDir
)

// Builder configures a compile-and-run session. Host symbol injection
// attaches here without changing File, Source, or Run.
type Builder struct {
	kind         inputKind
	inputs       int
	file         string
	sourceName   string
	sourceText   string
	bytecodeFile string
	dir          string
	externs      map[string]any
	libraries    []string
	modules      map[string]map[string]any
	stdlib       bool
	verbose      io.Writer
}

// New returns an empty builder.
func New() *Builder {
	return &Builder{}
}

// File selects a .boq source file, or a .boqc bytecode file when the path
// ends in .boqc.
func (b *Builder) File(path string) *Builder {
	b.inputs++
	if strings.HasSuffix(path, bytecodeSuffix) {
		b.kind = inputBytecode
		b.bytecodeFile = path
		b.file = ""
		return b
	}
	b.kind = inputFile
	b.file = path
	b.bytecodeFile = ""
	return b
}

// Source selects in-memory source tagged with name for diagnostics.
func (b *Builder) Source(name, text string) *Builder {
	b.inputs++
	b.kind = inputSource
	b.sourceName = name
	b.sourceText = text
	return b
}

// Extern injects a host function or value under name. Scripts must declare
// the name with `extern` before using it. Host functions use ordinary Go
// signatures; Boq converts arguments and returns.
func (b *Builder) Extern(name string, value any) *Builder {
	if b.externs == nil {
		b.externs = make(map[string]any)
	}
	b.externs[name] = value
	return b
}

// Library adds a library directory used to resolve import("name").
// The directory must contain lib.boq. Repeat Library for each dependency.
func (b *Builder) Library(path string) *Builder {
	b.libraries = append(b.libraries, path)
	return b
}

// Stdlib registers the built-in native modules. Scripts load them with `use`.
func (b *Builder) Stdlib() *Builder {
	b.stdlib = true
	return b
}

// Module registers a native module. Scripts bind it with `use("name")`.
// Members use the same conversion as Extern.
func (b *Builder) Module(name string, members map[string]any) *Builder {
	if b.modules == nil {
		b.modules = make(map[string]map[string]any)
	}
	b.modules[name] = members
	return b
}

// Verbose writes compile and build progress to w. A nil writer disables it.
func (b *Builder) Verbose(w io.Writer) *Builder {
	b.verbose = w
	return b
}

// Dir selects an app or library directory containing app.boq or lib.boq.
func (b *Builder) Dir(path string) *Builder {
	b.inputs++
	b.kind = inputDir
	b.dir = path
	b.file = ""
	b.bytecodeFile = ""
	return b
}

// BytecodeFile selects a compiled .boqc file to load and run.
func (b *Builder) BytecodeFile(path string) *Builder {
	b.inputs++
	b.kind = inputBytecode
	b.bytecodeFile = path
	b.file = ""
	return b
}

// Build validates the builder and returns a Program.
func (b *Builder) Build() (*Program, error) {
	if b.inputs == 0 {
		return nil, configError("boq requires a source file, source text, bytecode file, or directory")
	}
	if b.inputs > 1 {
		return nil, configError("boq accepts a single source file, source text, bytecode file, or directory")
	}

	externs, err := bindExternTable(b.externs)
	if err != nil {
		return nil, configError(err.Error())
	}

	log := trace.New(b.verbose)
	libraries, err := project.LoadLibrarySetTrace(b.libraries, log)
	if err != nil {
		return nil, configError(err.Error())
	}

	modules, moduleNames, err := bindModules(b.stdlib, b.modules)
	if err != nil {
		return nil, configError(err.Error())
	}
	for name := range libraries {
		if _, ok := modules[name]; ok {
			return nil, configError(fmt.Sprintf("library `%s` conflicts with a native module", name))
		}
	}

	switch b.kind {
	case inputFile:
		if b.file == "" {
			return nil, configError("source file path is empty")
		}
		return &Program{kind: inputFile, file: b.file, externs: externs, libraries: libraries, modules: modules, moduleNames: moduleNames, trace: log}, nil
	case inputSource:
		name := b.sourceName
		if name == "" {
			name = "<input>"
		}
		return &Program{kind: inputSource, sourceName: name, sourceText: b.sourceText, externs: externs, libraries: libraries, modules: modules, moduleNames: moduleNames, trace: log}, nil
	case inputBytecode:
		if b.bytecodeFile == "" {
			return nil, configError("bytecode file path is empty")
		}
		return &Program{kind: inputBytecode, bytecodeFile: b.bytecodeFile, externs: externs, libraries: libraries, modules: modules, moduleNames: moduleNames, trace: log}, nil
	case inputDir:
		if b.dir == "" {
			return nil, configError("directory path is empty")
		}
		return &Program{kind: inputDir, dir: b.dir, externs: externs, libraries: libraries, modules: modules, moduleNames: moduleNames, trace: log}, nil
	default:
		return nil, configError("boq requires a source file, source text, bytecode file, or directory")
	}
}

func bindModules(useStdlib bool, raw map[string]map[string]any) (map[string]object.Object, []string, error) {
	out := map[string]object.Object{}
	if useStdlib {
		for name, env := range stdlib.Modules() {
			out[name] = env
		}
	}
	for name, members := range raw {
		if name == "" {
			return nil, nil, fmt.Errorf("module name is empty")
		}
		if _, exists := out[name]; exists {
			return nil, nil, fmt.Errorf("module %s given more than once", name)
		}
		env, err := bindModuleEnv(name, members)
		if err != nil {
			return nil, nil, err
		}
		out[name] = env
	}
	if len(out) == 0 {
		return nil, nil, nil
	}
	names := make([]string, 0, len(out))
	for name := range out {
		names = append(names, name)
	}
	return out, names, nil
}

func bindModuleEnv(module string, members map[string]any) (*object.Env, error) {
	cells := make(map[string]*object.Cell, len(members))
	constants := make(map[string]bool, len(members))
	for name, value := range members {
		if name == "" {
			return nil, fmt.Errorf("module %s: member name is empty", module)
		}
		obj, err := bindExtern(module+"."+name, value)
		if err != nil {
			return nil, err
		}
		cells[name] = &object.Cell{Value: obj}
		constants[name] = true
	}
	return object.NewEnvFromCells(cells, constants), nil
}

func bindExternTable(raw map[string]any) (map[string]object.Object, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	out := make(map[string]object.Object, len(raw))
	for name, value := range raw {
		if name == "" {
			return nil, fmt.Errorf("extern name is empty")
		}
		obj, err := bindExtern(name, value)
		if err != nil {
			return nil, err
		}
		out[name] = obj
	}
	return out, nil
}
