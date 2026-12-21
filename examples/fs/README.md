# fs

This example loads the native `fs` module with `use("fs")` and uses the path-based helpers.

From the repository root:

```sh
go run ./cmd/boqc examples/fs/main.boq
```

`boqc` registers the standard modules. An embedding host opts in with `Stdlib()` or `Module(...)`.
