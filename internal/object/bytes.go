package object

import (
	"encoding/hex"
	"fmt"
	"unicode"
	"unicode/utf8"
)

// Bytes holds a raw byte payload.
type Bytes struct {
	Value []byte
}

// Type returns Bytes' ObjectType (BytesObj).
func (b *Bytes) Type() ObjectType { return BytesObj }

// Inspect returns a debug representation of the payload.
func (b *Bytes) Inspect() string {
	if b == nil {
		return `bytes("")`
	}
	if printableUTF8(b.Value) {
		return fmt.Sprintf("bytes(%q)", string(b.Value))
	}
	return "bytes(0x" + hex.EncodeToString(b.Value) + ")"
}

// Clone returns a Bytes value with a copied payload.
func (b *Bytes) Clone() *Bytes {
	if b == nil {
		return &Bytes{Value: []byte{}}
	}
	return NewBytesCopy(b.Value)
}

// NewBytesCopy returns a Bytes value with a copied payload.
func NewBytesCopy(v []byte) *Bytes {
	out := make([]byte, len(v))
	copy(out, v)
	return &Bytes{Value: out}
}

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
