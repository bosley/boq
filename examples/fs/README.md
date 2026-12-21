# fs

This example loads the native `fs` module with `use("fs")` and uses path helpers plus an open file handle.

From the repository root:

```sh
go run ./cmd/boqc examples/fs/main.boq
```

The script creates `examples/fs/work`, writes a file, seeks and reads byte ranges, prints `stat` fields, then removes the work directory.

`boqc` registers the standard modules. An embedding host opts in with `Stdlib()` or `Module(...)`.
