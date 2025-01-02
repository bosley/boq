package object

import (
	"encoding/gob"
)

// ObjectType - Type alias for a string.
type ObjectType string

// Define object types
const (
	IntegerObj          = "INTEGER"
	RealObj             = "REAL"
	BooleanObj          = "BOOLEAN"
	NullObj             = "NULL"
	ReturnValueObj      = "RETURN_VALUE"
	ErrorObj            = "ERROR"
	FunctionObj         = "FUNCTION"
	StringObj           = "STRING"
	BuiltinObj          = "BUILTIN"
	ArrayObj            = "ARRAY"
	HashObj             = "HASH"
	CompiledFunctionObj = "COMPILED_FUNCTION_OBJ"
	ClosureObj          = "CLOSURE"
)

// Object represents monkey's object system. Every value in monkey-lang
// must implement this interface
type Object interface {
	Type() ObjectType
	Inspect() string
	AsNativeTruthy() bool
}

func init() {
	gob.Register(&Integer{})
	gob.Register(&Real{})
	gob.Register(&Boolean{})
	gob.Register(&Null{})
	gob.Register(&ReturnValue{})
	gob.Register(&Error{})
	gob.Register(&Function{})
	gob.Register(&String{})
	gob.Register(&Array{})
	gob.Register(&Hash{})
	gob.Register(&CompiledFunction{})
	gob.Register(&Closure{})
}
