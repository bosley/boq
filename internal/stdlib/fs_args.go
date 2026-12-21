package stdlib

import (
	"fmt"

	"github.com/bosley/boq/internal/object"
)

func argc(fn string, args []object.Object, min, max int) *object.Error {
	if len(args) < min || len(args) > max {
		if min == max {
			return &object.Error{Message: fmt.Sprintf("%s: expected %d arguments, got %d", fn, min, len(args))}
		}
		return &object.Error{Message: fmt.Sprintf("%s: expected %d to %d arguments, got %d", fn, min, max, len(args))}
	}
	return nil
}

func stringArgAt(fn string, args []object.Object, index int) (string, *object.Error) {
	str, ok := args[index].(*object.String)
	if !ok {
		return "", &object.Error{Message: fmt.Sprintf("%s: argument %d must be a String. Got: %s", fn, index+1, args[index].Type())}
	}
	return str.Value, nil
}

func intArgAt(fn string, args []object.Object, index int) (int64, *object.Error) {
	n, ok := args[index].(*object.Integer)
	if !ok {
		return 0, &object.Error{Message: fmt.Sprintf("%s: argument %d must be an Integer. Got: %s", fn, index+1, args[index].Type())}
	}
	return n.Value, nil
}

func payloadArgAt(fn string, args []object.Object, index int) ([]byte, *object.Error) {
	switch v := args[index].(type) {
	case *object.Bytes:
		out := make([]byte, len(v.Value))
		copy(out, v.Value)
		return out, nil
	case *object.String:
		return []byte(v.Value), nil
	default:
		return nil, &object.Error{Message: fmt.Sprintf("%s: argument %d must be Bytes or a String. Got: %s", fn, index+1, args[index].Type())}
	}
}

func flagsArgAt(fn string, args []object.Object, index int) (int, *object.Error) {
	switch v := args[index].(type) {
	case *object.Integer:
		return int(v.Value), nil
	case *object.Array:
		flags := 0
		for i, el := range v.Elements {
			n, ok := el.(*object.Integer)
			if !ok {
				return 0, &object.Error{Message: fmt.Sprintf("%s: flag %d must be an Integer. Got: %s", fn, i, el.Type())}
			}
			flags |= int(n.Value)
		}
		return flags, nil
	default:
		return 0, &object.Error{Message: fmt.Sprintf("%s: argument %d must be an Integer or Array of Integers. Got: %s", fn, index+1, args[index].Type())}
	}
}

func permArg(fn string, args []object.Object, index int, fallback int64) (int64, *object.Error) {
	if len(args) <= index {
		return fallback, nil
	}
	return intArgAt(fn, args, index)
}

func hostFn(name string, fn func(args ...object.Object) object.Object) *object.HostFunction {
	return &object.HostFunction{Name: name, Fn: fn}
}

func hostError(err error) *object.Error {
	return &object.Error{Message: err.Error()}
}
