package object

// Continue is a loop-control signal that skips to the next for-loop iteration.
type Continue struct{}

// Type returns Continue's ObjectType (ContinueObj)
func (c *Continue) Type() ObjectType { return ContinueObj }

// Inspect returns a string representation of Continue ("continue")
func (c *Continue) Inspect() string { return "continue" }
