package object

// Environment holds a store of key value pairs and a pointer to an "outer", enclosing environment
type Environment struct {
	store  map[string]Object
	consts map[string]bool
	outer  *Environment
}

// Get retrieves a key from an Environment's store by name. If it does not find it, it recursively looks
// for the key in the enclosing environment(s)
func (e *Environment) Get(name string) (Object, bool) {
	obj, ok := e.store[name]
	if !ok && e.outer != nil {
		obj, ok = e.outer.Get(name)
	}
	return obj, ok
}

// Set sets a key to an Environment's store by name
func (e *Environment) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}

// SetConst sets a constant binding in this environment.
func (e *Environment) SetConst(name string, val Object) Object {
	e.store[name] = val
	e.consts[name] = true
	return val
}

// IsConst reports whether name is bound as a constant in this environment or an enclosing one.
func (e *Environment) IsConst(name string) bool {
	if _, ok := e.store[name]; ok {
		return e.consts[name]
	}
	if e.outer != nil {
		return e.outer.IsConst(name)
	}
	return false
}

// Update writes val to an existing binding, walking enclosing environments.
// It reports whether the name was found.
func (e *Environment) Update(name string, val Object) (Object, bool) {
	if _, ok := e.store[name]; ok {
		e.store[name] = val
		return val, true
	}
	if e.outer != nil {
		return e.outer.Update(name, val)
	}
	return nil, false
}

// Has reports whether name is bound in this environment, ignoring enclosing ones.
func (e *Environment) Has(name string) bool {
	_, ok := e.store[name]
	return ok
}

// Names returns the bindings defined in this environment, ignoring enclosing ones.
func (e *Environment) Names() []string {
	names := make([]string, 0, len(e.store))
	for name := range e.store {
		names = append(names, name)
	}
	return names
}

// NewEnvironment creates and returns a pointer to an Environment
func NewEnvironment() *Environment {
	s := make(map[string]Object)
	return &Environment{store: s, consts: make(map[string]bool), outer: nil}
}

// NewEnclosedEnvironment creates a new Environment and attaches the outer environment
// that's passed in, to the new environment, as it's enclosing environment
func NewEnclosedEnvironment(outer *Environment) *Environment {
	env := NewEnvironment()
	env.outer = outer
	return env
}
