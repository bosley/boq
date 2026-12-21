package stdlib

import (
	"io"
	"os"
	"runtime"

	"github.com/bosley/boq/internal/object"
)

type fileHandle struct {
	file   *os.File
	closed bool
}

func wrapFile(f *os.File) *object.HostObject {
	h := &fileHandle{file: f}
	obj := object.NewHostObject("file", f.Name(), h, nil)
	obj.Members = map[string]object.Object{
		"read":     hostFn("file.read", func(args ...object.Object) object.Object { return fileRead(h, args...) }),
		"write":    hostFn("file.write", func(args ...object.Object) object.Object { return fileWrite(h, args...) }),
		"seek":     hostFn("file.seek", func(args ...object.Object) object.Object { return fileSeek(h, args...) }),
		"readAt":   hostFn("file.readAt", func(args ...object.Object) object.Object { return fileReadAt(h, args...) }),
		"writeAt":  hostFn("file.writeAt", func(args ...object.Object) object.Object { return fileWriteAt(h, args...) }),
		"close":    hostFn("file.close", func(args ...object.Object) object.Object { return fileClose(h, obj, args...) }),
		"stat":     hostFn("file.stat", func(args ...object.Object) object.Object { return fileStat(h, args...) }),
		"sync":     hostFn("file.sync", func(args ...object.Object) object.Object { return fileSync(h, args...) }),
		"truncate": hostFn("file.truncate", func(args ...object.Object) object.Object { return fileTruncate(h, args...) }),
		"name":     hostFn("file.name", func(args ...object.Object) object.Object { return fileName(h, args...) }),
	}
	runtime.SetFinalizer(obj, func(o *object.HostObject) {
		if handle, ok := o.Ptr.(*fileHandle); ok {
			_ = handle.close()
		}
	})
	return obj
}

func wrapFileInfo(info os.FileInfo) *object.HostObject {
	return object.NewHostObject("fileInfo", info.Name(), info, map[string]object.Object{
		"name":    &object.String{Value: info.Name()},
		"size":    &object.Integer{Value: info.Size()},
		"mode":    &object.Integer{Value: int64(info.Mode())},
		"modTime": &object.Integer{Value: info.ModTime().Unix()},
		"isDir":   &object.Boolean{Value: info.IsDir()},
	})
}

func wrapDirEntry(entry os.DirEntry) *object.HostObject {
	return object.NewHostObject("dirEntry", entry.Name(), entry, map[string]object.Object{
		"name":  &object.String{Value: entry.Name()},
		"isDir": &object.Boolean{Value: entry.IsDir()},
	})
}

func (h *fileHandle) close() error {
	if h == nil || h.file == nil || h.closed {
		if h != nil {
			h.closed = true
		}
		return nil
	}
	h.closed = true
	return h.file.Close()
}

func liveFile(fn string, h *fileHandle) *object.Error {
	if h == nil || h.file == nil || h.closed {
		return &object.Error{Message: fn + ": file is closed"}
	}
	return nil
}

func fileRead(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.read", args, 1, 1); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.read", h); errObj != nil {
		return errObj
	}
	n, errObj := intArgAt("file.read", args, 0)
	if errObj != nil {
		return errObj
	}
	if n < 0 {
		return &object.Error{Message: "file.read: length must be >= 0"}
	}
	if n == 0 {
		return &object.Bytes{Value: []byte{}}
	}
	buf := make([]byte, n)
	got, err := h.file.Read(buf)
	if err != nil && err != io.EOF {
		return hostError(err)
	}
	return object.NewBytesCopy(buf[:got])
}

func fileWrite(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.write", args, 1, 1); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.write", h); errObj != nil {
		return errObj
	}
	payload, errObj := payloadArgAt("file.write", args, 0)
	if errObj != nil {
		return errObj
	}
	n, err := h.file.Write(payload)
	if err != nil {
		return hostError(err)
	}
	return &object.Integer{Value: int64(n)}
}

func fileSeek(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.seek", args, 2, 2); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.seek", h); errObj != nil {
		return errObj
	}
	offset, errObj := intArgAt("file.seek", args, 0)
	if errObj != nil {
		return errObj
	}
	whence, errObj := intArgAt("file.seek", args, 1)
	if errObj != nil {
		return errObj
	}
	pos, err := h.file.Seek(offset, int(whence))
	if err != nil {
		return hostError(err)
	}
	return &object.Integer{Value: pos}
}

func fileReadAt(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.readAt", args, 2, 2); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.readAt", h); errObj != nil {
		return errObj
	}
	n, errObj := intArgAt("file.readAt", args, 0)
	if errObj != nil {
		return errObj
	}
	offset, errObj := intArgAt("file.readAt", args, 1)
	if errObj != nil {
		return errObj
	}
	if n < 0 {
		return &object.Error{Message: "file.readAt: length must be >= 0"}
	}
	if n == 0 {
		return &object.Bytes{Value: []byte{}}
	}
	buf := make([]byte, n)
	got, err := h.file.ReadAt(buf, offset)
	if err != nil && err != io.EOF {
		return hostError(err)
	}
	return object.NewBytesCopy(buf[:got])
}

func fileWriteAt(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.writeAt", args, 2, 2); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.writeAt", h); errObj != nil {
		return errObj
	}
	payload, errObj := payloadArgAt("file.writeAt", args, 0)
	if errObj != nil {
		return errObj
	}
	offset, errObj := intArgAt("file.writeAt", args, 1)
	if errObj != nil {
		return errObj
	}
	n, err := h.file.WriteAt(payload, offset)
	if err != nil {
		return hostError(err)
	}
	return &object.Integer{Value: int64(n)}
}

func fileClose(h *fileHandle, obj *object.HostObject, args ...object.Object) object.Object {
	if errObj := argc("file.close", args, 0, 0); errObj != nil {
		return errObj
	}
	if h == nil || h.closed {
		return &object.Error{Message: "file.close: file is closed"}
	}
	runtime.SetFinalizer(obj, nil)
	if err := h.close(); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fileStat(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.stat", args, 0, 0); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.stat", h); errObj != nil {
		return errObj
	}
	info, err := h.file.Stat()
	if err != nil {
		return hostError(err)
	}
	return wrapFileInfo(info)
}

func fileSync(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.sync", args, 0, 0); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.sync", h); errObj != nil {
		return errObj
	}
	if err := h.file.Sync(); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fileTruncate(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.truncate", args, 1, 1); errObj != nil {
		return errObj
	}
	if errObj := liveFile("file.truncate", h); errObj != nil {
		return errObj
	}
	size, errObj := intArgAt("file.truncate", args, 0)
	if errObj != nil {
		return errObj
	}
	if err := h.file.Truncate(size); err != nil {
		return hostError(err)
	}
	return &object.Null{}
}

func fileName(h *fileHandle, args ...object.Object) object.Object {
	if errObj := argc("file.name", args, 0, 0); errObj != nil {
		return errObj
	}
	if h == nil || h.file == nil {
		return &object.Error{Message: "file.name: file is closed"}
	}
	return &object.String{Value: h.file.Name()}
}

func openHandle(path string, flag int, perm int64) object.Object {
	f, err := os.OpenFile(path, flag, os.FileMode(perm))
	if err != nil {
		return hostError(err)
	}
	return wrapFile(f)
}
