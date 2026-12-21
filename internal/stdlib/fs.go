package stdlib

import (
	"io"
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

// FS returns the filesystem module.
func FS() *object.Env {
	members := map[string]object.Object{
		"read":       hostFn("fs.read", fsRead),
		"write":      hostFn("fs.write", fsWrite),
		"exists":     hostFn("fs.exists", fsExists),
		"list":       hostFn("fs.list", fsList),
		"readDir":    hostFn("fs.readDir", fsReadDir),
		"stat":       hostFn("fs.stat", fsStat),
		"lstat":      hostFn("fs.lstat", fsLstat),
		"mkdir":      hostFn("fs.mkdir", fsMkdir),
		"mkdirAll":   hostFn("fs.mkdirAll", fsMkdirAll),
		"remove":     hostFn("fs.remove", fsRemove),
		"removeAll":  hostFn("fs.removeAll", fsRemoveAll),
		"rename":     hostFn("fs.rename", fsRename),
		"chmod":      hostFn("fs.chmod", fsChmod),
		"open":       hostFn("fs.open", fsOpen),
		"create":     hostFn("fs.create", fsCreate),
		"openFile":   hostFn("fs.openFile", fsOpenFile),
		"getwd":      hostFn("fs.getwd", fsGetwd),
		"chdir":      hostFn("fs.chdir", fsChdir),
		"tempDir":    hostFn("fs.tempDir", fsTempDir),
		"createTemp": hostFn("fs.createTemp", fsCreateTemp),
		"mkdirTemp":  hostFn("fs.mkdirTemp", fsMkdirTemp),
		"O_RDONLY":   &object.Integer{Value: int64(os.O_RDONLY)},
		"O_WRONLY":   &object.Integer{Value: int64(os.O_WRONLY)},
		"O_RDWR":     &object.Integer{Value: int64(os.O_RDWR)},
		"O_APPEND":   &object.Integer{Value: int64(os.O_APPEND)},
		"O_CREATE":   &object.Integer{Value: int64(os.O_CREATE)},
		"O_EXCL":     &object.Integer{Value: int64(os.O_EXCL)},
		"O_SYNC":     &object.Integer{Value: int64(os.O_SYNC)},
		"O_TRUNC":    &object.Integer{Value: int64(os.O_TRUNC)},
		"SEEK_SET":   &object.Integer{Value: int64(io.SeekStart)},
		"SEEK_CUR":   &object.Integer{Value: int64(io.SeekCurrent)},
		"SEEK_END":   &object.Integer{Value: int64(io.SeekEnd)},
	}
	cells := make(map[string]*object.Cell, len(members))
	constants := make(map[string]bool, len(members))
	for name, value := range members {
		cells[name] = &object.Cell{Value: value}
		constants[name] = true
	}
	return object.NewEnvFromCells(cells, constants)
}

func fsRead(args ...object.Object) object.Object {
	if errObj := argc("fs.read", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.read", args, 0)
	if errObj != nil {
		return errObj
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return hostError(err)
	}
	return object.NewBytesCopy(data)
}

func fsWrite(args ...object.Object) object.Object {
	if errObj := argc("fs.write", args, 2, 2); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.write", args, 0)
	if errObj != nil {
		return errObj
	}
	contents, errObj := payloadArgAt("fs.write", args, 1)
	if errObj != nil {
		return errObj
	}
	if err := os.WriteFile(path, contents, 0644); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fsExists(args ...object.Object) object.Object {
	if errObj := argc("fs.exists", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.exists", args, 0)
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
	return hostError(err)
}

func fsList(args ...object.Object) object.Object {
	if errObj := argc("fs.list", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.list", args, 0)
	if errObj != nil {
		return errObj
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return hostError(err)
	}
	elements := make([]object.Object, 0, len(entries))
	for _, entry := range entries {
		elements = append(elements, &object.String{Value: entry.Name()})
	}
	return &object.Array{Elements: elements}
}

func fsReadDir(args ...object.Object) object.Object {
	if errObj := argc("fs.readDir", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.readDir", args, 0)
	if errObj != nil {
		return errObj
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return hostError(err)
	}
	elements := make([]object.Object, 0, len(entries))
	for _, entry := range entries {
		elements = append(elements, wrapDirEntry(entry))
	}
	return &object.Array{Elements: elements}
}

func fsStat(args ...object.Object) object.Object {
	return statPath("fs.stat", args, os.Stat)
}

func fsLstat(args ...object.Object) object.Object {
	return statPath("fs.lstat", args, os.Lstat)
}

func statPath(fn string, args []object.Object, stat func(string) (os.FileInfo, error)) object.Object {
	if errObj := argc(fn, args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt(fn, args, 0)
	if errObj != nil {
		return errObj
	}
	info, err := stat(path)
	if err != nil {
		return hostError(err)
	}
	return wrapFileInfo(info)
}

func fsMkdir(args ...object.Object) object.Object {
	return mkdirPath("fs.mkdir", args, os.Mkdir)
}

func fsMkdirAll(args ...object.Object) object.Object {
	return mkdirPath("fs.mkdirAll", args, os.MkdirAll)
}

func mkdirPath(fn string, args []object.Object, mkdir func(string, os.FileMode) error) object.Object {
	if errObj := argc(fn, args, 1, 2); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt(fn, args, 0)
	if errObj != nil {
		return errObj
	}
	perm, errObj := permArg(fn, args, 1, 0755)
	if errObj != nil {
		return errObj
	}
	if err := mkdir(path, os.FileMode(perm)); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fsRemove(args ...object.Object) object.Object {
	return pathOp("fs.remove", args, os.Remove)
}

func fsRemoveAll(args ...object.Object) object.Object {
	return pathOp("fs.removeAll", args, os.RemoveAll)
}

func fsChdir(args ...object.Object) object.Object {
	return pathOp("fs.chdir", args, os.Chdir)
}

func pathOp(fn string, args []object.Object, op func(string) error) object.Object {
	if errObj := argc(fn, args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt(fn, args, 0)
	if errObj != nil {
		return errObj
	}
	if err := op(path); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fsRename(args ...object.Object) object.Object {
	if errObj := argc("fs.rename", args, 2, 2); errObj != nil {
		return errObj
	}
	oldPath, errObj := stringArgAt("fs.rename", args, 0)
	if errObj != nil {
		return errObj
	}
	newPath, errObj := stringArgAt("fs.rename", args, 1)
	if errObj != nil {
		return errObj
	}
	if err := os.Rename(oldPath, newPath); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fsChmod(args ...object.Object) object.Object {
	if errObj := argc("fs.chmod", args, 2, 2); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.chmod", args, 0)
	if errObj != nil {
		return errObj
	}
	mode, errObj := intArgAt("fs.chmod", args, 1)
	if errObj != nil {
		return errObj
	}
	if err := os.Chmod(path, os.FileMode(mode)); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fsOpen(args ...object.Object) object.Object {
	if errObj := argc("fs.open", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.open", args, 0)
	if errObj != nil {
		return errObj
	}
	return openHandle(path, os.O_RDONLY, 0)
}

func fsCreate(args ...object.Object) object.Object {
	if errObj := argc("fs.create", args, 1, 1); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.create", args, 0)
	if errObj != nil {
		return errObj
	}
	return openHandle(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0644)
}

func fsOpenFile(args ...object.Object) object.Object {
	if errObj := argc("fs.openFile", args, 3, 3); errObj != nil {
		return errObj
	}
	path, errObj := stringArgAt("fs.openFile", args, 0)
	if errObj != nil {
		return errObj
	}
	flags, errObj := flagsArgAt("fs.openFile", args, 1)
	if errObj != nil {
		return errObj
	}
	perm, errObj := intArgAt("fs.openFile", args, 2)
	if errObj != nil {
		return errObj
	}
	return openHandle(path, flags, perm)
}

func fsGetwd(args ...object.Object) object.Object {
	if errObj := argc("fs.getwd", args, 0, 0); errObj != nil {
		return errObj
	}
	wd, err := os.Getwd()
	if err != nil {
		return hostError(err)
	}
	return &object.String{Value: wd}
}

func fsTempDir(args ...object.Object) object.Object {
	if errObj := argc("fs.tempDir", args, 0, 0); errObj != nil {
		return errObj
	}
	return &object.String{Value: os.TempDir()}
}

func fsCreateTemp(args ...object.Object) object.Object {
	if errObj := argc("fs.createTemp", args, 2, 2); errObj != nil {
		return errObj
	}
	dir, errObj := stringArgAt("fs.createTemp", args, 0)
	if errObj != nil {
		return errObj
	}
	pattern, errObj := stringArgAt("fs.createTemp", args, 1)
	if errObj != nil {
		return errObj
	}
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return hostError(err)
	}
	return wrapFile(f)
}

func fsMkdirTemp(args ...object.Object) object.Object {
	if errObj := argc("fs.mkdirTemp", args, 2, 2); errObj != nil {
		return errObj
	}
	dir, errObj := stringArgAt("fs.mkdirTemp", args, 0)
	if errObj != nil {
		return errObj
	}
	pattern, errObj := stringArgAt("fs.mkdirTemp", args, 1)
	if errObj != nil {
		return errObj
	}
	path, err := os.MkdirTemp(dir, pattern)
	if err != nil {
		return hostError(err)
	}
	return &object.String{Value: path}
}
