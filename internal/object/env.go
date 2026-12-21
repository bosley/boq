package object

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// Env is a named scope whose published members are live bindings.
// VM instances keep exported cells. Evaluator instances keep the module
// environment and the set of exported names.
type Env struct {
	Cells       map[string]*Cell
	Constants   map[string]bool
	EvalEnv     *Environment
	EvalExports map[string]bool
}

// Type returns Env's ObjectType (EnvObj).
func (e *Env) Type() ObjectType { return EnvObj }

// Inspect returns a string representation of the exported members.
func (e *Env) Inspect() string {
	names := e.exportedNames()
	pairs := make([]string, 0, len(names))
	for _, name := range names {
		val, err := e.GetMember(name)
		if err != nil {
			pairs = append(pairs, fmt.Sprintf("%s: <error>", name))
			continue
		}
		pairs = append(pairs, fmt.Sprintf("%s: %s", name, val.Inspect()))
	}

	var out bytes.Buffer
	out.WriteString("env{")
	out.WriteString(strings.Join(pairs, ", "))
	out.WriteString("}")
	return out.String()
}

func (e *Env) exportedNames() []string {
	seen := map[string]struct{}{}
	for name := range e.Cells {
		seen[name] = struct{}{}
	}
	for name := range e.EvalExports {
		seen[name] = struct{}{}
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GetMember returns a published member. Private or missing names error.
func (e *Env) GetMember(name string) (Object, error) {
	if e.EvalEnv != nil {
		if !e.EvalExports[name] {
			return nil, fmt.Errorf("member %s is not exported", name)
		}
		val, ok := e.EvalEnv.Get(name)
		if !ok {
			return nil, fmt.Errorf("member %s is not exported", name)
		}
		return val, nil
	}

	cell, ok := e.Cells[name]
	if !ok {
		return nil, fmt.Errorf("member %s is not exported", name)
	}
	if cell == nil || cell.Value == nil {
		return &Null{}, nil
	}
	return cell.Value, nil
}

// SetMember writes a published mutable member.
func (e *Env) SetMember(name string, val Object) error {
	if e.Constants[name] || (e.EvalEnv != nil && e.EvalEnv.IsConst(name) && e.EvalExports[name]) {
		return fmt.Errorf("cannot assign to const member %s", name)
	}

	if e.EvalEnv != nil {
		if !e.EvalExports[name] {
			return fmt.Errorf("member %s is not exported", name)
		}
		if _, ok := e.EvalEnv.Update(name, val); !ok {
			return fmt.Errorf("member %s is not exported", name)
		}
		return nil
	}

	cell, ok := e.Cells[name]
	if !ok {
		return fmt.Errorf("member %s is not exported", name)
	}
	cell.Value = val
	return nil
}

// NewEnvFromCells builds a VM namespace from exported cells.
func NewEnvFromCells(cells map[string]*Cell, constants map[string]bool) *Env {
	if cells == nil {
		cells = map[string]*Cell{}
	}
	if constants == nil {
		constants = map[string]bool{}
	}
	return &Env{Cells: cells, Constants: constants}
}

// NewEnvFromEval builds an evaluator namespace over a module environment.
func NewEnvFromEval(env *Environment, exports map[string]bool, constants map[string]bool) *Env {
	if exports == nil {
		exports = map[string]bool{}
	}
	if constants == nil {
		constants = map[string]bool{}
	}
	return &Env{
		Constants:   constants,
		EvalEnv:     env,
		EvalExports: exports,
	}
}
