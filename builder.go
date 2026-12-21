package boq

import (
	"fmt"
	"strings"

	"github.com/bosley/boq/internal/object"
)

const bytecodeSuffix = ".boqc"

type inputKind int

const (
	inputNone inputKind = iota
	inputFile
	inputSource
	inputBytecode
)

// Builder configures a compile-and-run session. Host symbol injection
// attaches here without changing File, Source, or Run. Bytecode linking
// will attach later.
type Builder struct {
	kind         inputKind
	inputs       int
	file         string
	sourceName   string
	sourceText   string
	bytecodeFile string
	externs      map[string]any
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
		return nil, configError("boq requires a source file, source text, or bytecode file")
	}
	if b.inputs > 1 {
		return nil, configError("boq accepts a single source file, source text, or bytecode file")
	}

	externs, err := bindExternTable(b.externs)
	if err != nil {
		return nil, configError(err.Error())
	}

	switch b.kind {
	case inputFile:
		if b.file == "" {
			return nil, configError("source file path is empty")
		}
		return &Program{kind: inputFile, file: b.file, externs: externs}, nil
	case inputSource:
		name := b.sourceName
		if name == "" {
			name = "<input>"
		}
		return &Program{kind: inputSource, sourceName: name, sourceText: b.sourceText, externs: externs}, nil
	case inputBytecode:
		if b.bytecodeFile == "" {
			return nil, configError("bytecode file path is empty")
		}
		return &Program{kind: inputBytecode, bytecodeFile: b.bytecodeFile, externs: externs}, nil
	default:
		return nil, configError("boq requires a source file, source text, or bytecode file")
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
