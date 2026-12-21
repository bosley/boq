package object

import (
	"strconv"
	"strings"
)

// Float type holds the value of the float as a float64.
type Float struct {
	Value float64
}

// Type returns our Float's ObjectType.
func (f *Float) Type() ObjectType { return FloatObj }

// Inspect returns a string representation of the Float's Value.
// Whole numbers keep a decimal point so 3.0 stays distinct from integer 3.
func (f *Float) Inspect() string {
	s := strconv.FormatFloat(f.Value, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}
