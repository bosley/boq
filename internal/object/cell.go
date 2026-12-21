package object

// Cell is a heap box for a binding. Closures capture the cell so assignment is
// visible to every scope that shares the binding.
type Cell struct {
	Value Object
}

// Type returns the boxed value's ObjectType. A nil Value reports Null.
func (c *Cell) Type() ObjectType {
	if c.Value == nil {
		return NullObj
	}
	return c.Value.Type()
}

// Inspect returns the boxed value's Inspect string.
func (c *Cell) Inspect() string {
	if c.Value == nil {
		return "null"
	}
	return c.Value.Inspect()
}
