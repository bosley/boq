package object

// Break is a loop-control signal that exits the innermost for loop.
type Break struct{}

// Type returns Break's ObjectType (BreakObj)
func (b *Break) Type() ObjectType { return BreakObj }

// Inspect returns a string representation of Break ("break")
func (b *Break) Inspect() string { return "break" }
