package boq

import "strings"

const bytecodeSuffix = ".boqc"

type inputKind int

const (
	inputNone inputKind = iota
	inputFile
	inputSource
	inputBytecode
)

// Builder configures a compile-and-run session. Host symbol injection and
// bytecode linking will attach here later without changing File, Source, or Run.
type Builder struct {
	kind         inputKind
	inputs       int
	file         string
	sourceName   string
	sourceText   string
	bytecodeFile string

	// Reserved for later growth:
	// externs map[string]host function
	// links   []compiled unit paths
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

	switch b.kind {
	case inputFile:
		if b.file == "" {
			return nil, configError("source file path is empty")
		}
		return &Program{kind: inputFile, file: b.file}, nil
	case inputSource:
		name := b.sourceName
		if name == "" {
			name = "<input>"
		}
		return &Program{kind: inputSource, sourceName: name, sourceText: b.sourceText}, nil
	case inputBytecode:
		if b.bytecodeFile == "" {
			return nil, configError("bytecode file path is empty")
		}
		return &Program{kind: inputBytecode, bytecodeFile: b.bytecodeFile}, nil
	default:
		return nil, configError("boq requires a source file, source text, or bytecode file")
	}
}
