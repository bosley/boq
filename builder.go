package boq

import (
	"fmt"
	"io"
	"strings"

	"github.com/bosley/boq/internal/object"
	"github.com/bosley/boq/internal/project"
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

	switch b.kind {
	case inputFile:
		if b.file == "" {
			return nil, configError("source file path is empty")
		}
		return &Program{kind: inputFile, file: b.file, externs: externs, libraries: libraries, trace: log}, nil
	case inputSource:
		name := b.sourceName
		if name == "" {
			name = "<input>"
		}
		return &Program{kind: inputSource, sourceName: name, sourceText: b.sourceText, externs: externs, libraries: libraries, trace: log}, nil
	case inputBytecode:
		if b.bytecodeFile == "" {
			return nil, configError("bytecode file path is empty")
		}
		return &Program{kind: inputBytecode, bytecodeFile: b.bytecodeFile, externs: externs, libraries: libraries, trace: log}, nil
	case inputDir:
		if b.dir == "" {
			return nil, configError("directory path is empty")
		}
		return &Program{kind: inputDir, dir: b.dir, externs: externs, libraries: libraries, trace: log}, nil
	default:
		return nil, configError("boq requires a source file, source text, bytecode file, or directory")
	}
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
