package object

import "encoding/gob"

// ObjectType - Type alias for a string.
type ObjectType string

// Define object types
const (
	IntegerObj          = "INTEGER"
	FloatObj            = "FLOAT"
	BooleanObj          = "BOOLEAN"
	NullObj             = "NULL"
	ReturnValueObj      = "RETURN_VALUE"
	BreakObj            = "BREAK"
	ContinueObj         = "CONTINUE"
	ErrorObj            = "ERROR"
	FunctionObj         = "FUNCTION"
	StringObj           = "STRING"
	BuiltinObj          = "BUILTIN"
	ArrayObj            = "ARRAY"
	HashObj             = "HASH"
	CompiledFunctionObj = "COMPILED_FUNCTION_OBJ"
	ClosureObj          = "CLOSURE"
	CellObj             = "CELL"
	EnvObj              = "ENV"
	HostFunctionObj     = "HOST_FUNCTION"
	ExternObj           = "EXTERN"
	BytesObj            = "BYTES"
	HostObjectObj       = "HOST_OBJECT"
)

// Object represents Boq's object system. Every value in Boq
// must implement this interface
type Object interface {
	Type() ObjectType
	Inspect() string
}

func init() {
	gob.Register(&Integer{})
	gob.Register(&Float{})
	gob.Register(&Boolean{})
	gob.Register(&Null{})
	gob.Register(&ReturnValue{})
	gob.Register(&Break{})
	gob.Register(&Continue{})
	gob.Register(&Error{})
	gob.Register(&Function{})
	gob.Register(&String{})
	gob.Register(&Array{})
	gob.Register(&Hash{})
	gob.Register(&CompiledFunction{})
	gob.Register(&Closure{})
	gob.Register(&Cell{})
	gob.Register(&Env{})
	gob.Register(&Bytes{})
}
