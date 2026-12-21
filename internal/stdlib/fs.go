package stdlib

import (
	"fmt"
	"os"

	"github.com/bosley/boq/internal/object"
)

// Names returns the built-in native module names.
func Names() []string {
	return []string{"fs"}
}

// Modules returns the built-in native module environments.
func Modules() map[string]object.Object {
	return map[string]object.Object{
		"fs": FS(),
	}
}

// FS returns the path-based filesystem module.
func FS() *object.Env {
	cells := map[string]*object.Cell{
		"read":   {Value: &object.HostFunction{Name: "fs.read", Fn: fsRead}},
		"write":  {Value: &object.HostFunction{Name: "fs.write", Fn: fsWrite}},
		"exists": {Value: &object.HostFunction{Name: "fs.exists", Fn: fsExists}},
		"list":   {Value: &object.HostFunction{Name: "fs.list", Fn: fsList}},
	}
	constants := map[string]bool{
		"read":   true,
		"write":  true,
		"exists": true,
		"list":   true,
	}
	return object.NewEnvFromCells(cells, constants)
}

func fsRead(args ...object.Object) object.Object {
	path, errObj := stringArg("fs.read", args, 1, 0)
	if errObj != nil {
		return errObj
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return &object.Error{Message: err.Error()}
	}
	return &object.String{Value: string(data)}
}

func fsWrite(args ...object.Object) object.Object {
	path, errObj := stringArg("fs.write", args, 2, 0)
	if errObj != nil {
		return errObj
	}
	contents, errObj := stringArg("fs.write", args, 2, 1)
	if errObj != nil {
		return errObj
	}
	if err := os.WriteFile(path, []byte(contents), 0644); err != nil {
		return &object.Error{Message: err.Error()}
	}
	return &object.Null{}
}

func fsExists(args ...object.Object) object.Object {
	path, errObj := stringArg("fs.exists", args, 1, 0)
	if errObj != nil {
		return errObj
	}
	_, err := os.Stat(path)
	if err == nil {
		return &object.Boolean{Value: true}
	}
	if os.IsNotExist(err) {
		return &object.Boolean{Value: false}
	}
	return &object.Error{Message: err.Error()}
}

func fsList(args ...object.Object) object.Object {
	path, errObj := stringArg("fs.list", args, 1, 0)
	if errObj != nil {
		return errObj
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return &object.Error{Message: err.Error()}
	}
	elements := make([]object.Object, 0, len(entries))
	for _, entry := range entries {
		elements = append(elements, &object.String{Value: entry.Name()})
	}
	return &object.Array{Elements: elements}
}

func stringArg(fn string, args []object.Object, want, index int) (string, *object.Error) {
	if len(args) != want {
		return "", &object.Error{Message: fmt.Sprintf("%s: expected %d arguments, got %d", fn, want, len(args))}
	}
	str, ok := args[index].(*object.String)
	if !ok {
		return "", &object.Error{Message: fmt.Sprintf("%s: argument %d must be a String. Got: %s", fn, index+1, args[index].Type())}
	}
	return str.Value, nil
}
