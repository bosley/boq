package object

import "fmt"

// Integer type holds the value of the integer as an int64
type Real struct {
	Value float64
}

func (i *Real) Type() ObjectType { return RealObj }

func (i *Real) Inspect() string { return fmt.Sprintf("%f", i.Value) }

func (i *Real) AsNativeTruthy() bool { return i.Value > 0 }
