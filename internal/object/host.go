package object

// HostFunction is a Go function injected by the host and called from Boq.
type HostFunction struct {
	Name string
	Fn   func(args ...Object) Object
}

// Type returns HostFunction's ObjectType.
func (h *HostFunction) Type() ObjectType { return HostFunctionObj }

// Inspect returns a host-function label.
func (h *HostFunction) Inspect() string { return "host function" }

// Extern is a declared host name that the evaluator resolves on lookup.
type Extern struct {
	Name string
}

// Type returns Extern's ObjectType.
func (e *Extern) Type() ObjectType { return ExternObj }

// Inspect returns the declared extern name.
func (e *Extern) Inspect() string { return "extern " + e.Name }
