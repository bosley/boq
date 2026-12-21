package compiler

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"

	"github.com/bosley/boq/internal/code"
	"github.com/bosley/boq/internal/object"
)

const (
	// KindScript is a single-file program.
	KindScript = "script"
	// KindLibrary is a compiled lib.boq unit.
	KindLibrary = "library"
	// KindApp is a compiled app.boq unit.
	KindApp = "app"
)

// Export describes a name published by a compiled module page or unit.
type Export struct {
	Name     string
	Index    int
	Constant bool
}

// Page is a compiled imported file or linked library with its own instruction
// stream, optional constant pool, and exports.
type Page struct {
	Instructions code.Instructions
	NumLocals    int
	Exports      []Export
	Constants    []object.Object
	Pages        []Page
	Externs      []string
	Modules      []string
	Kind         string
	Name         string
}

// Bytecode contains the Instructions our Compiler generated and the Constants the
// Compiler evaluated
type Bytecode struct {
	Instructions code.Instructions
	Constants    []object.Object
	NumLocals    int
	Pages        []Page
	Externs      []string
	Modules      []string
	Exports      []Export
	Kind         string
	Name         string
	Version      string
	Author       string
}

// PageFromUnit converts a compiled library unit into an importable page.
func PageFromUnit(b *Bytecode) Page {
	if b == nil {
		return Page{}
	}
	return Page{
		Instructions: b.Instructions,
		NumLocals:    b.NumLocals,
		Exports:      append([]Export(nil), b.Exports...),
		Constants:    b.Constants,
		Pages:        b.Pages,
		Externs:      append([]string(nil), b.Externs...),
		Modules:      append([]string(nil), b.Modules...),
		Kind:         b.Kind,
		Name:         b.Name,
	}
}

// Save writes the bytecode (Instructions and Constants) to a file
func (b *Bytecode) Save(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)

	if err := encoder.Encode(b.Instructions); err != nil {
		return fmt.Errorf("failed to encode instructions: %w", err)
	}

	if err := encoder.Encode(b.Constants); err != nil {
		return fmt.Errorf("failed to encode constants: %w", err)
	}

	if err := encoder.Encode(b.NumLocals); err != nil {
		return fmt.Errorf("failed to encode locals: %w", err)
	}

	if err := encoder.Encode(b.Pages); err != nil {
		return fmt.Errorf("failed to encode pages: %w", err)
	}

	if err := encoder.Encode(b.Externs); err != nil {
		return fmt.Errorf("failed to encode externs: %w", err)
	}

	if err := encoder.Encode(b.Exports); err != nil {
		return fmt.Errorf("failed to encode exports: %w", err)
	}
	if err := encoder.Encode(b.Kind); err != nil {
		return fmt.Errorf("failed to encode kind: %w", err)
	}
	if err := encoder.Encode(b.Name); err != nil {
		return fmt.Errorf("failed to encode name: %w", err)
	}
	if err := encoder.Encode(b.Version); err != nil {
		return fmt.Errorf("failed to encode version: %w", err)
	}
	if err := encoder.Encode(b.Author); err != nil {
		return fmt.Errorf("failed to encode author: %w", err)
	}
	if err := encoder.Encode(b.Modules); err != nil {
		return fmt.Errorf("failed to encode modules: %w", err)
	}

	return nil
}

// Load reads the bytecode (Instructions and Constants) from a file
func (b *Bytecode) Load(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	decoder := gob.NewDecoder(file)

	var instructions code.Instructions
	if err := decoder.Decode(&instructions); err != nil {
		return fmt.Errorf("failed to decode instructions: %w", err)
	}
	b.Instructions = instructions

	var constants []object.Object
	if err := decoder.Decode(&constants); err != nil {
		return fmt.Errorf("failed to decode constants: %w", err)
	}
	b.Constants = constants

	var numLocals int
	if err := decoder.Decode(&numLocals); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode locals: %w", err)
		}
		numLocals = 0
	}
	b.NumLocals = numLocals

	var pages []Page
	if err := decoder.Decode(&pages); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode pages: %w", err)
		}
		pages = nil
	}
	b.Pages = pages

	var externs []string
	if err := decoder.Decode(&externs); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode externs: %w", err)
		}
		externs = nil
	}
	b.Externs = externs

	var exports []Export
	if err := decoder.Decode(&exports); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode exports: %w", err)
		}
		exports = nil
	}
	b.Exports = exports

	var kind string
	if err := decoder.Decode(&kind); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode kind: %w", err)
		}
		kind = ""
	}
	b.Kind = kind

	var name string
	if err := decoder.Decode(&name); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode name: %w", err)
		}
		name = ""
	}
	b.Name = name

	var version string
	if err := decoder.Decode(&version); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode version: %w", err)
		}
		version = ""
	}
	b.Version = version

	var author string
	if err := decoder.Decode(&author); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode author: %w", err)
		}
		author = ""
	}
	b.Author = author

	var modules []string
	if err := decoder.Decode(&modules); err != nil {
		if err != io.EOF {
			return fmt.Errorf("failed to decode modules: %w", err)
		}
		modules = nil
	}
	b.Modules = modules

	return nil
}
