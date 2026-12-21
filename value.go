package boq

import (
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Type is the hard kind of a Boq value. Hosts compare against these
// constants instead of string type tags.
type Type int

const (
	TypeInteger Type = iota
	TypeFloat
	TypeBoolean
	TypeString
	TypeNull
	TypeArray
	TypeHash
	TypeEnv
	TypeCallable
	TypeHostError
	TypeBytes
	TypeHostObject
)

// String returns a debug name for the type enum.
func (t Type) String() string {
	switch t {
	case TypeInteger:
		return "integer"
	case TypeFloat:
		return "float"
	case TypeBoolean:
		return "boolean"
	case TypeString:
		return "string"
	case TypeNull:
		return "null"
	case TypeArray:
		return "array"
	case TypeHash:
		return "hash"
	case TypeEnv:
		return "env"
	case TypeCallable:
		return "callable"
	case TypeHostError:
		return "host error"
	case TypeBytes:
		return "bytes"
	case TypeHostObject:
		return "host object"
	default:
		return fmt.Sprintf("Type(%d)", int(t))
	}
}

// Value is a public Boq runtime value. The unexported isValue method
// seals the interface so only Boq types implement it.
type Value interface {
	Inspect() string
	GetType() Type
	isValue()
}

// Integer is a Boq integer.
type Integer struct{ Value int64 }

func (v *Integer) Inspect() string { return fmt.Sprintf("%d", v.Value) }
func (v *Integer) GetType() Type   { return TypeInteger }
func (v *Integer) isValue()        {}

// Float is a Boq float.
type Float struct{ Value float64 }

func (v *Float) Inspect() string {
	s := fmt.Sprintf("%g", v.Value)
	if !strings.Contains(s, ".") && !strings.Contains(s, "e") && !strings.Contains(s, "E") {
		s += ".0"
	}
	return s
}
func (v *Float) GetType() Type { return TypeFloat }
func (v *Float) isValue()      {}

// Boolean is a Boq boolean.
type Boolean struct{ Value bool }

func (v *Boolean) Inspect() string { return fmt.Sprintf("%t", v.Value) }
func (v *Boolean) GetType() Type   { return TypeBoolean }
func (v *Boolean) isValue()        {}

// String is a Boq string.
type String struct{ Value string }

func (v *String) Inspect() string { return v.Value }
func (v *String) GetType() Type   { return TypeString }
func (v *String) isValue()        {}

// Bytes is a Boq byte payload.
type Bytes struct{ Value []byte }

func (v *Bytes) Inspect() string {
	if v == nil {
		return `bytes("")`
	}
	if printableUTF8(v.Value) {
		return fmt.Sprintf("bytes(%q)", string(v.Value))
	}
	return "bytes(0x" + hex.EncodeToString(v.Value) + ")"
}
func (v *Bytes) GetType() Type { return TypeBytes }
func (v *Bytes) isValue()      {}

func printableUTF8(data []byte) bool {
	if !utf8.Valid(data) {
		return false
	}
	for len(data) > 0 {
		r, size := utf8.DecodeRune(data)
		if r == utf8.RuneError && size == 1 {
			return false
		}
		if r != ' ' && !unicode.IsPrint(r) {
			return false
		}
		data = data[size:]
	}
	return true
}

// Null is the Boq null value.
type Null struct{}

func (v *Null) Inspect() string { return "null" }
func (v *Null) GetType() Type   { return TypeNull }
func (v *Null) isValue()        {}

// Array is a Boq array.
type Array struct{ Elements []Value }

func (v *Array) Inspect() string {
	parts := make([]string, len(v.Elements))
	for i, el := range v.Elements {
		if el == nil {
			parts[i] = "null"
			continue
		}
		parts[i] = el.Inspect()
	}
	return "[" + strings.Join(parts, ", ") + "]"
}
func (v *Array) GetType() Type { return TypeArray }
func (v *Array) isValue()      {}

// HashPair is one key/value entry in a public Hash.
type HashPair struct {
	Key   Value
	Value Value
}

// Hash is a Boq hash.
type Hash struct{ Pairs []HashPair }

func (v *Hash) Inspect() string {
	parts := make([]string, len(v.Pairs))
	for i, pair := range v.Pairs {
		key := "null"
		val := "null"
		if pair.Key != nil {
			key = pair.Key.Inspect()
		}
		if pair.Value != nil {
			val = pair.Value.Inspect()
		}
		parts[i] = key + ": " + val
	}
	return "{" + strings.Join(parts, ", ") + "}"
}
func (v *Hash) GetType() Type { return TypeHash }
func (v *Hash) isValue()      {}

// Env is a Boq named scope with exported members.
type Env struct {
	members map[string]Value
}

func (v *Env) Inspect() string {
	if v == nil {
		return "env{}"
	}
	names := v.Names()
	parts := make([]string, 0, len(names))
	for _, name := range names {
		val := v.members[name]
		text := "null"
		if val != nil {
			text = val.Inspect()
		}
		parts = append(parts, name+": "+text)
	}
	return "env{" + strings.Join(parts, ", ") + "}"
}
func (v *Env) GetType() Type { return TypeEnv }
func (v *Env) isValue()      {}

// Get returns an exported member.
func (v *Env) Get(name string) (Value, bool) {
	if v == nil || v.members == nil {
		return nil, false
	}
	val, ok := v.members[name]
	return val, ok
}

// Names returns exported member names in sorted order.
func (v *Env) Names() []string {
	if v == nil {
		return nil
	}
	names := make([]string, 0, len(v.members))
	for name := range v.members {
		names = append(names, name)
	}
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[j] < names[i] {
				names[i], names[j] = names[j], names[i]
			}
		}
	}
	return names
}

// HostObject is an opaque host resource or record with published members.
type HostObject struct {
	kind    string
	label   string
	members map[string]Value
}

func (v *HostObject) Inspect() string {
	if v == nil {
		return "<host>"
	}
	if v.label != "" {
		return "<" + v.kind + " " + v.label + ">"
	}
	if v.kind != "" {
		return "<" + v.kind + ">"
	}
	return "<host>"
}
func (v *HostObject) GetType() Type { return TypeHostObject }
func (v *HostObject) isValue()      {}

// Kind returns the host-object kind.
func (v *HostObject) Kind() string {
	if v == nil {
		return ""
	}
	return v.kind
}

// Get returns a published member.
func (v *HostObject) Get(name string) (Value, bool) {
	if v == nil || v.members == nil {
		return nil, false
	}
	val, ok := v.members[name]
	return val, ok
}

// Callable is a host or Boq function.
type Callable struct {
	inspect string
	call    func(args ...Value) Value
}

func (v *Callable) Inspect() string {
	if v == nil || v.inspect == "" {
		return "callable"
	}
	return v.inspect
}
func (v *Callable) GetType() Type { return TypeCallable }
func (v *Callable) isValue()      {}

// Call invokes the callable with public Boq values.
func (v *Callable) Call(args ...Value) Value {
	if v == nil || v.call == nil {
		return Errorf("callable is not invokable")
	}
	return v.call(args...)
}

// HostError is an error value returned from a host function.
type HostError struct{ Message string }

func (v *HostError) Inspect() string { return "Error: " + v.Message }
func (v *HostError) GetType() Type   { return TypeHostError }
func (v *HostError) isValue()        {}

// NewInt returns a Boq integer.
func NewInt(v int64) *Integer { return &Integer{Value: v} }

// NewFloat returns a Boq float.
func NewFloat(v float64) *Float { return &Float{Value: v} }

// NewBool returns a Boq boolean.
func NewBool(v bool) *Boolean { return &Boolean{Value: v} }

// NewString returns a Boq string.
func NewString(v string) *String { return &String{Value: v} }

// NewBytes returns a Boq byte payload.
func NewBytes(v []byte) *Bytes {
	out := make([]byte, len(v))
	copy(out, v)
	return &Bytes{Value: out}
}

// NullValue returns the Boq null value.
func NullValue() *Null { return &Null{} }

// NewArray returns a Boq array.
func NewArray(elements []Value) *Array {
	if elements == nil {
		elements = []Value{}
	}
	return &Array{Elements: elements}
}

// NewHash returns a Boq hash.
func NewHash(pairs []HashPair) *Hash {
	if pairs == nil {
		pairs = []HashPair{}
	}
	return &Hash{Pairs: pairs}
}

// Errorf returns a host error value.
func Errorf(format string, args ...any) *HostError {
	return &HostError{Message: fmt.Sprintf(format, args...)}
}
