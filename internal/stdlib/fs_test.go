package stdlib

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bosley/boq/internal/object"
)

func TestFSReadWriteExistsList(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	fs := FS()

	write, err := fs.GetMember("write")
	if err != nil {
		t.Fatal(err)
	}
	read, err := fs.GetMember("read")
	if err != nil {
		t.Fatal(err)
	}
	exists, err := fs.GetMember("exists")
	if err != nil {
		t.Fatal(err)
	}
	list, err := fs.GetMember("list")
	if err != nil {
		t.Fatal(err)
	}

	got := write.(*object.HostFunction).Fn(&object.String{Value: path}, &object.String{Value: "hello"})
	if _, ok := got.(*object.Null); !ok {
		t.Fatalf("write = %v", got)
	}

	got = exists.(*object.HostFunction).Fn(&object.String{Value: path})
	flag, ok := got.(*object.Boolean)
	if !ok || !flag.Value {
		t.Fatalf("exists = %v", got)
	}

	got = read.(*object.HostFunction).Fn(&object.String{Value: path})
	payload, ok := got.(*object.Bytes)
	if !ok || string(payload.Value) != "hello" {
		t.Fatalf("read = %v", got)
	}

	got = list.(*object.HostFunction).Fn(&object.String{Value: dir})
	arr, ok := got.(*object.Array)
	if !ok || len(arr.Elements) != 1 {
		t.Fatalf("list = %v", got)
	}

	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
}
