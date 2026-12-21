package boq

import (
	"fmt"
	"math"
	"reflect"
	"sort"

	"github.com/bosley/boq/internal/object"
)

var (
	valueType = reflect.TypeOf((*Value)(nil)).Elem()
	errorType = reflect.TypeOf((*error)(nil)).Elem()
)

func objectToValue(obj object.Object) Value {
	if obj == nil {
		return NullValue()
	}
	if cell, ok := obj.(*object.Cell); ok {
		return objectToValue(cell.Value)
	}

	switch o := obj.(type) {
	case *object.Integer:
		return NewInt(o.Value)
	case *object.Float:
		return NewFloat(o.Value)
	case *object.Boolean:
		return NewBool(o.Value)
	case *object.String:
		return NewString(o.Value)
	case *object.Bytes:
		return NewBytes(o.Value)
	case *object.Null:
		return NullValue()
	case *object.Array:
		elements := make([]Value, len(o.Elements))
		for i, el := range o.Elements {
			elements[i] = objectToValue(el)
		}
		return NewArray(elements)
	case *object.Hash:
		pairs := make([]HashPair, 0, len(o.Pairs))
		for _, pair := range o.Pairs {
			pairs = append(pairs, HashPair{
				Key:   objectToValue(pair.Key),
				Value: objectToValue(pair.Value),
			})
		}
		sort.Slice(pairs, func(i, j int) bool {
			return pairs[i].Key.Inspect() < pairs[j].Key.Inspect()
		})
		return NewHash(pairs)
	case *object.Env:
		members := make(map[string]Value)
		for _, name := range envExportNames(o) {
			val, err := o.GetMember(name)
			if err != nil {
				continue
			}
			members[name] = objectToValue(val)
		}
		return &Env{members: members}
	case *object.HostObject:
		members := make(map[string]Value, len(o.Members))
		for name, val := range o.Members {
			members[name] = objectToValue(val)
		}
		return &HostObject{kind: o.Kind, label: o.Label, members: members}
	case *object.Error:
		return Errorf("%s", o.Message)
	case *object.Builtin, *object.HostFunction, *object.Closure, *object.Function:
		return callableFromObject(o)
	default:
		return NewString(o.Inspect())
	}
}

func envExportNames(env *object.Env) []string {
	seen := map[string]struct{}{}
	for name := range env.Cells {
		seen[name] = struct{}{}
	}
	for name := range env.EvalExports {
		seen[name] = struct{}{}
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func callableFromObject(obj object.Object) *Callable {
	return &Callable{
		inspect: obj.Inspect(),
		call: func(args ...Value) Value {
			converted := make([]object.Object, len(args))
			for i, arg := range args {
				converted[i] = valueToObject(arg)
			}
			switch fn := obj.(type) {
			case *object.Builtin:
				result := fn.Fn(converted...)
				if result == nil {
					return NullValue()
				}
				return objectToValue(result)
			case *object.HostFunction:
				result := fn.Fn(converted...)
				if result == nil {
					return NullValue()
				}
				return objectToValue(result)
			default:
				return Errorf("calling Boq functions from the host is not supported")
			}
		},
	}
}

func valueToObject(v Value) object.Object {
	if v == nil {
		return &object.Null{}
	}
	switch val := v.(type) {
	case *Integer:
		return &object.Integer{Value: val.Value}
	case *Float:
		return &object.Float{Value: val.Value}
	case *Boolean:
		return &object.Boolean{Value: val.Value}
	case *String:
		return &object.String{Value: val.Value}
	case *Bytes:
		return object.NewBytesCopy(val.Value)
	case *Null:
		return &object.Null{}
	case *Array:
		elements := make([]object.Object, len(val.Elements))
		for i, el := range val.Elements {
			elements[i] = valueToObject(el)
		}
		return &object.Array{Elements: elements}
	case *Hash:
		pairs := make(map[object.HashKey]object.HashPair, len(val.Pairs))
		for _, pair := range val.Pairs {
			keyObj := valueToObject(pair.Key)
			hashable, ok := keyObj.(object.Hashable)
			if !ok {
				continue
			}
			pairs[hashable.HashKey()] = object.HashPair{
				Key:   keyObj,
				Value: valueToObject(pair.Value),
			}
		}
		return &object.Hash{Pairs: pairs}
	case *Env:
		cells := make(map[string]*object.Cell, len(val.members))
		for name, member := range val.members {
			cells[name] = &object.Cell{Value: valueToObject(member)}
		}
		return object.NewEnvFromCells(cells, nil)
	case *HostObject:
		members := make(map[string]object.Object, len(val.members))
		for name, member := range val.members {
			members[name] = valueToObject(member)
		}
		return object.NewHostObject(val.kind, val.label, nil, members)
	case *HostError:
		return &object.Error{Message: val.Message}
	case *Callable:
		return &object.HostFunction{
			Name: "callable",
			Fn: func(args ...object.Object) object.Object {
				values := make([]Value, len(args))
				for i, arg := range args {
					values[i] = objectToValue(arg)
				}
				return valueToObject(val.Call(values...))
			},
		}
	default:
		return &object.Error{Message: "unsupported host value"}
	}
}

func bindExtern(name string, raw any) (object.Object, error) {
	if raw == nil {
		return &object.Null{}, nil
	}
	if v, ok := raw.(Value); ok {
		return valueToObject(v), nil
	}

	rv := reflect.ValueOf(raw)
	if rv.Kind() == reflect.Func {
		fn, err := wrapHostFunc(name, rv)
		if err != nil {
			return nil, err
		}
		return fn, nil
	}

	obj, err := goToObject(raw)
	if err != nil {
		return nil, fmt.Errorf("extern %s: %s", name, err.Error())
	}
	return obj, nil
}

func wrapHostFunc(name string, fn reflect.Value) (*object.HostFunction, error) {
	t := fn.Type()
	if t.NumOut() > 2 {
		return nil, fmt.Errorf("extern %s: host function returns too many values", name)
	}
	if t.NumOut() == 2 && !t.Out(1).Implements(errorType) {
		return nil, fmt.Errorf("extern %s: second return value must be error", name)
	}
	return &object.HostFunction{
		Name: name,
		Fn: func(args ...object.Object) object.Object {
			return callHostFunc(name, fn, args)
		},
	}, nil
}

func callHostFunc(name string, fn reflect.Value, args []object.Object) object.Object {
	t := fn.Type()
	variadic := t.IsVariadic()
	fixed := t.NumIn()
	if variadic {
		fixed--
	}

	if !variadic && len(args) != t.NumIn() {
		return &object.Error{Message: fmt.Sprintf("extern %s: expected %d arguments, got %d", name, t.NumIn(), len(args))}
	}
	if variadic && len(args) < fixed {
		return &object.Error{Message: fmt.Sprintf("extern %s: expected at least %d arguments, got %d", name, fixed, len(args))}
	}

	in := make([]reflect.Value, 0, len(args))
	for i := 0; i < fixed; i++ {
		converted, err := objectToGo(args[i], t.In(i))
		if err != nil {
			return &object.Error{Message: fmt.Sprintf("extern %s: argument %d: %s", name, i+1, err.Error())}
		}
		in = append(in, converted)
	}
	if variadic {
		elem := t.In(t.NumIn() - 1).Elem()
		for i := fixed; i < len(args); i++ {
			converted, err := objectToGo(args[i], elem)
			if err != nil {
				return &object.Error{Message: fmt.Sprintf("extern %s: argument %d: %s", name, i+1, err.Error())}
			}
			in = append(in, converted)
		}
	}

	out := fn.Call(in)
	return hostResultsToObject(name, t, out)
}

func hostResultsToObject(name string, t reflect.Type, out []reflect.Value) object.Object {
	switch len(out) {
	case 0:
		return &object.Null{}
	case 1:
		if t.Out(0).Implements(errorType) && !isValueType(t.Out(0)) {
			if out[0].IsNil() {
				return &object.Null{}
			}
			return &object.Error{Message: out[0].Interface().(error).Error()}
		}
		obj, err := goValueToObject(out[0])
		if err != nil {
			return &object.Error{Message: fmt.Sprintf("extern %s: return: %s", name, err.Error())}
		}
		return obj
	case 2:
		if !out[1].IsNil() {
			return &object.Error{Message: out[1].Interface().(error).Error()}
		}
		obj, err := goValueToObject(out[0])
		if err != nil {
			return &object.Error{Message: fmt.Sprintf("extern %s: return: %s", name, err.Error())}
		}
		return obj
	default:
		return &object.Error{Message: fmt.Sprintf("extern %s: host function returns too many values", name)}
	}
}

func objectToGo(obj object.Object, target reflect.Type) (reflect.Value, error) {
	obj = unwrapObject(obj)

	if target == valueType {
		return reflect.ValueOf(objectToValue(obj)), nil
	}
	if target.Kind() == reflect.Interface && target.NumMethod() == 0 {
		return reflect.ValueOf(objectToValue(obj)), nil
	}

	if obj == nil || obj.Type() == object.NullObj {
		switch target.Kind() {
		case reflect.Interface, reflect.Pointer, reflect.Map, reflect.Slice, reflect.Func:
			return reflect.Zero(target), nil
		default:
			return reflect.Value{}, fmt.Errorf("expected %s, got null", goTypeName(target))
		}
	}

	switch target.Kind() {
	case reflect.Bool:
		b, ok := obj.(*object.Boolean)
		if !ok {
			return reflect.Value{}, kindError(target, obj)
		}
		return reflect.ValueOf(b.Value).Convert(target), nil
	case reflect.String:
		s, ok := obj.(*object.String)
		if !ok {
			return reflect.Value{}, kindError(target, obj)
		}
		return reflect.ValueOf(s.Value).Convert(target), nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := objectAsInt64(obj)
		if err != nil {
			return reflect.Value{}, kindError(target, obj)
		}
		v := reflect.New(target).Elem()
		if v.OverflowInt(n) {
			return reflect.Value{}, fmt.Errorf("integer %d overflows %s", n, goTypeName(target))
		}
		v.SetInt(n)
		return v, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		n, err := objectAsInt64(obj)
		if err != nil {
			return reflect.Value{}, kindError(target, obj)
		}
		if n < 0 {
			return reflect.Value{}, fmt.Errorf("integer %d overflows %s", n, goTypeName(target))
		}
		v := reflect.New(target).Elem()
		if v.OverflowUint(uint64(n)) {
			return reflect.Value{}, fmt.Errorf("integer %d overflows %s", n, goTypeName(target))
		}
		v.SetUint(uint64(n))
		return v, nil
	case reflect.Float32, reflect.Float64:
		f, err := objectAsFloat64(obj)
		if err != nil {
			return reflect.Value{}, kindError(target, obj)
		}
		v := reflect.New(target).Elem()
		if target.Kind() == reflect.Float32 && (f > math.MaxFloat32 || f < -math.MaxFloat32) {
			return reflect.Value{}, fmt.Errorf("float %g overflows float32", f)
		}
		v.SetFloat(f)
		return v, nil
	case reflect.Slice:
		if target.Elem().Kind() == reflect.Uint8 {
			payload, err := objectAsBytes(obj)
			if err != nil {
				return reflect.Value{}, kindError(target, obj)
			}
			return reflect.ValueOf(payload).Convert(target), nil
		}
		arr, ok := obj.(*object.Array)
		if !ok {
			return reflect.Value{}, kindError(target, obj)
		}
		slice := reflect.MakeSlice(target, len(arr.Elements), len(arr.Elements))
		for i, el := range arr.Elements {
			converted, err := objectToGo(el, target.Elem())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("index %d: %s", i, err.Error())
			}
			slice.Index(i).Set(converted)
		}
		return slice, nil
	case reflect.Map:
		hash, ok := obj.(*object.Hash)
		if !ok {
			return reflect.Value{}, kindError(target, obj)
		}
		m := reflect.MakeMap(target)
		for _, pair := range hash.Pairs {
			key, err := objectToGo(pair.Key, target.Key())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("hash key: %s", err.Error())
			}
			val, err := objectToGo(pair.Value, target.Elem())
			if err != nil {
				return reflect.Value{}, fmt.Errorf("hash value: %s", err.Error())
			}
			m.SetMapIndex(key, val)
		}
		return m, nil
	case reflect.Pointer:
		pub := objectToValue(obj)
		pv := reflect.ValueOf(pub)
		if pv.IsValid() && pv.Type().AssignableTo(target) {
			return pv, nil
		}
		if target.Elem().Kind() == reflect.Struct {
			converted, err := objectToGo(obj, target.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			ptr := reflect.New(target.Elem())
			ptr.Elem().Set(converted)
			return ptr, nil
		}
	case reflect.Struct:
		pub := objectToValue(obj)
		pv := reflect.ValueOf(pub)
		if pv.IsValid() && pv.Kind() == reflect.Pointer && pv.Elem().Type() == target {
			return pv.Elem(), nil
		}
	}

	if target.Kind() == reflect.Interface && target.Implements(valueType) {
		return reflect.ValueOf(objectToValue(obj)), nil
	}

	if v, ok := obj.(Value); ok && reflect.TypeOf(v).AssignableTo(target) {
		return reflect.ValueOf(v), nil
	}

	// Public concrete types passed through as *Integer, *String, ...
	pub := objectToValue(obj)
	pv := reflect.ValueOf(pub)
	if pv.IsValid() && pv.Type().AssignableTo(target) {
		return pv, nil
	}

	return reflect.Value{}, kindError(target, obj)
}

func goToObject(raw any) (object.Object, error) {
	if raw == nil {
		return &object.Null{}, nil
	}
	return goValueToObject(reflect.ValueOf(raw))
}

func goValueToObject(v reflect.Value) (object.Object, error) {
	if !v.IsValid() {
		return &object.Null{}, nil
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return &object.Null{}, nil
		}
	}
	if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.Type().Implements(valueType) || (v.Kind() == reflect.Pointer && v.Elem().IsValid()) {
			if val, ok := v.Interface().(Value); ok {
				return valueToObject(val), nil
			}
		}
	}
	if v.CanInterface() {
		if val, ok := v.Interface().(Value); ok {
			return valueToObject(val), nil
		}
		if err, ok := v.Interface().(error); ok && !isValueType(v.Type()) {
			if v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
				if v.IsNil() {
					return &object.Null{}, nil
				}
			}
			return &object.Error{Message: err.Error()}, nil
		}
		if obj, ok := v.Interface().(object.Object); ok {
			return obj, nil
		}
	}

	switch v.Kind() {
	case reflect.Bool:
		return &object.Boolean{Value: v.Bool()}, nil
	case reflect.String:
		return &object.String{Value: v.String()}, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return &object.Integer{Value: v.Int()}, nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		u := v.Uint()
		if u > math.MaxInt64 {
			return nil, fmt.Errorf("unsigned integer %d overflows integer", u)
		}
		return &object.Integer{Value: int64(u)}, nil
	case reflect.Float32, reflect.Float64:
		return &object.Float{Value: v.Float()}, nil
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
			if v.IsNil() {
				return &object.Bytes{Value: []byte{}}, nil
			}
			return object.NewBytesCopy(v.Bytes()), nil
		}
		elements := make([]object.Object, v.Len())
		for i := 0; i < v.Len(); i++ {
			el, err := goValueToObject(v.Index(i))
			if err != nil {
				return nil, err
			}
			elements[i] = el
		}
		return &object.Array{Elements: elements}, nil
	case reflect.Map:
		pairs := make(map[object.HashKey]object.HashPair, v.Len())
		for _, key := range v.MapKeys() {
			keyObj, err := goValueToObject(key)
			if err != nil {
				return nil, err
			}
			hashable, ok := keyObj.(object.Hashable)
			if !ok {
				return nil, fmt.Errorf("unusable as a hash key")
			}
			valObj, err := goValueToObject(v.MapIndex(key))
			if err != nil {
				return nil, err
			}
			pairs[hashable.HashKey()] = object.HashPair{Key: keyObj, Value: valObj}
		}
		return &object.Hash{Pairs: pairs}, nil
	case reflect.Func:
		return wrapHostFunc("callable", v)
	case reflect.Pointer:
		return goValueToObject(v.Elem())
	default:
		return nil, fmt.Errorf("unsupported Go type %s", v.Type())
	}
}

func unwrapObject(obj object.Object) object.Object {
	if cell, ok := obj.(*object.Cell); ok {
		return unwrapObject(cell.Value)
	}
	return obj
}

func objectAsBytes(obj object.Object) ([]byte, error) {
	switch v := obj.(type) {
	case *object.Bytes:
		out := make([]byte, len(v.Value))
		copy(out, v.Value)
		return out, nil
	case *object.String:
		return []byte(v.Value), nil
	default:
		return nil, fmt.Errorf("not bytes")
	}
}

func objectAsInt64(obj object.Object) (int64, error) {
	n, ok := obj.(*object.Integer)
	if !ok {
		return 0, fmt.Errorf("not an integer")
	}
	return n.Value, nil
}

func objectAsFloat64(obj object.Object) (float64, error) {
	switch n := obj.(type) {
	case *object.Float:
		return n.Value, nil
	case *object.Integer:
		return float64(n.Value), nil
	default:
		return 0, fmt.Errorf("not a float")
	}
}

func kindError(target reflect.Type, obj object.Object) error {
	return fmt.Errorf("expected %s, got %s", goTypeName(target), objectKindName(obj))
}

func goTypeName(t reflect.Type) string {
	if t == valueType {
		return "value"
	}
	switch t.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "float"
	case reflect.Slice, reflect.Array:
		if t.Kind() == reflect.Slice && t.Elem().Kind() == reflect.Uint8 {
			return "bytes"
		}
		return "array"
	case reflect.Map:
		return "hash"
	default:
		return t.String()
	}
}

func objectKindName(obj object.Object) string {
	if obj == nil {
		return "null"
	}
	switch obj.(type) {
	case *object.Integer:
		return "integer"
	case *object.Float:
		return "float"
	case *object.Boolean:
		return "boolean"
	case *object.String:
		return "string"
	case *object.Bytes:
		return "bytes"
	case *object.Null:
		return "null"
	case *object.Array:
		return "array"
	case *object.Hash:
		return "hash"
	case *object.Env:
		return "env"
	case *object.HostObject:
		return "host object"
	case *object.Builtin, *object.HostFunction, *object.Closure, *object.Function:
		return "callable"
	case *object.Error:
		return "host error"
	default:
		return "value"
	}
}

func isValueType(t reflect.Type) bool {
	return t.Implements(valueType)
}
