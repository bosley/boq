# Interop

This example embeds Boq in a Go program. The host injects functions and values. The script declares those names with `extern` and calls them. The script also writes `import("math")`. The host passes [`math`](math) with `Library("examples/interop/math")`, and the compiler lifts `libAdd`.

From the repository root:

```sh
go run ./examples/interop
```

`script.boq` uses a string function, an integer function, a hash lookup, injected string, integer, and array values, and `libAdd` from the Boq library. `modules.boq` loads the native `fs` module with `Stdlib()` and a custom `demo` module with `Module(...)`. A third host program then compiles `extern greet; greet = func(x) { x };` and shows that assigning to `greet` is rejected because extern bindings are constant.

Supported host Go types are listed in [docs/boq.md](../../docs/boq.md#supported-go-types). Library directories are described in [docs/boq.md](../../docs/boq.md#libraries-and-apps).
