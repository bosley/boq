package compiler

import (
	"encoding/gob"
	"fmt"
	"io"
	"os"

	"github.com/bosley/boq/internal/code"
	"github.com/bosley/boq/internal/object"
)

// Export describes a name published by a compiled module page.
type Export struct {
	Name     string
	Index    int
	Constant bool
}

// Page is a compiled imported file with its own instruction stream and exports.
type Page struct {
	Instructions code.Instructions
	NumLocals    int
	Exports      []Export
}

// Bytecode contains the Instructions our Compiler generated and the Constants the
// Compiler evaluated
type Bytecode struct {
	Instructions code.Instructions
	Constants    []object.Object
	NumLocals    int
	Pages        []Page
	Externs      []string
}

// Save writes the bytecode (Instructions and Constants) to a file
func (b *Bytecode) Save(filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)

	// Encode both Instructions and Constants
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

	// Decode Instructions
	var instructions code.Instructions
	if err := decoder.Decode(&instructions); err != nil {
		return fmt.Errorf("failed to decode instructions: %w", err)
	}
	b.Instructions = instructions

	// Decode Constants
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

	return nil
}
