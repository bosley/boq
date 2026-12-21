# Interop

This example embeds Boq in a Go program. The host injects functions and values. The script declares those names with `extern` and calls them.

From the repository root:

```sh
go run ./examples/interop
```

`script.boq` uses a string function, an integer function, a hash lookup, and injected string, integer, and array values. The demo then shows that assigning to `greet` is rejected because extern bindings are constant.

Supported host Go types are listed in [docs/boq.md](../../docs/boq.md#supported-go-types).
