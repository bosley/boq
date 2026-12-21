# demo

An app directory with a nested library. `app.boq` writes `import("main.boq")`. `main.boq` writes `import("person")`. The `person/` child directory contains `lib.boq`, so the app build discovers that library with no `-l`.

From the repository root:

```sh
go run ./cmd/boqc examples/demo
```

The program prints `Hello, Ada!`.
