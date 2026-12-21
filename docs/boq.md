# Boq package

The `boq` package is the public entry point for compiling and running Boq. [`boqc`](../cmd/boqc/main.go), the [benchmark](../cmd/benchmark/main.go) VM engine, and other Go programs configure a builder, then compile, save, or run through [`boq.Program`](../program.go). Compiler, bytecode, and VM packages stay internal.

Related pages: [compiler and bytecode](compiler+bytecode.md), [virtual machine](virtual-machine.md), [errors](errors.md), and the [docs index](readme.md).

## Contents

- [Role in the pipeline](#role-in-the-pipeline)
- [Builder](#builder)
- [Compile, save, load, and run](#compile-save-load-and-run)
- [Results](#results)
- [Errors](#errors)
- [Callers](#callers)
- [Tests](#tests)
- [Source map](#source-map)
- [Planned](#planned)

## Role in the pipeline

A host picks one input: a `.boq` file, in-memory source, or a `.boqc` file. The program compiles or loads bytecode, then runs it on the VM. Saved `.boqc` files re-enter at load.

```mermaid
flowchart LR
  host["boqc / benchmark / Go host"] --> builder["boq.Builder"]
  builder --> prog["Program"]
  prog --> origin["origin.FromFile"]
  prog --> source["in-memory parse and compile"]
  prog --> load["Bytecode.Load"]
  origin --> bc["Bytecode"]
  source --> bc
  load --> bc
  bc --> save["Bytecode.Save"]
  bc --> vm["VM.Run"]
  vm --> result["print output / Result"]
```

| Input | How the program obtains bytecode | Next step |
|-------|----------------------------------|-----------|
| `File("program.boq")` | [`origin.FromFile`](../internal/origin/file_originator.go) | `Compile`, `Save`, or `Run` |
| `Source(name, text)` | [`parser.ParseFile`](../parser/parser.go) and [`compiler.New`](../internal/compiler/compiler.go) | `Compile`, `Save`, or `Run` |
| `BytecodeFile("program.boqc")` or `File` with a `.boqc` suffix | [`Bytecode.Load`](../internal/compiler/bytecode.go) | `Run` |

The REPL still compiles each line through [`origin.FromLine`](../internal/origin/line_originator.go) and [`compiler.NewWithState`](../internal/compiler/compiler.go) so globals persist across lines.

## Builder

[`boq.New`](../builder.go) returns an empty builder. Each setter records one input. [`Build`](../builder.go) requires exactly one of `File`, `Source`, or `BytecodeFile`.

```go
prog, err := boq.New().
    File("examples/program.boq").
    Build()
if err != nil {
    return err
}
if err := prog.Run(); err != nil {
    return err
}
```

| Method | Role |
|--------|------|
| `File(path)` | Source file, or bytecode when `path` ends in `.boqc` |
| `Source(name, text)` | In-memory source tagged with `name` for diagnostics. An empty name becomes `<input>` |
| `BytecodeFile(path)` | Compiled `.boqc` file |
| `Build()` | Validate the builder and return a `*Program` |

In-memory source:

```go
prog, err := boq.New().
    Source("app.boq", `print("hello");`).
    Build()
```

## Compile, save, load, and run

| Method | What it does |
|--------|----------------|
| `Compile()` | Parse and compile source into bytecode. A bytecode input returns a config error |
| `Save(path)` | Write `.boqc`. Source inputs compile first when needed |
| `Run()` | Compile or load if needed, then `vm.New` and `Run` |
| `Result()` | Inspected last VM value after a successful `Run` |

`Run` compiles or loads on demand, so a host can `Build` and then `Run`. Compile-only drivers call `Compile` and `Save`.

File compile in [`program.go`](../program.go):

```go
originator := origin.FromFile(p.file)
originator.Reset()
bytecode := originator.Bytecode()
```

A missing source file is reported before compile as driver diagnostic `E0001`. Parse and compile diagnostics come from the originator, including imported-file sources used by the renderer.

Bytecode load checks that the path exists, then calls `Bytecode.Load`. A missing bytecode file returns `file not found: <path>`.

## Results

After a successful `Run`, `Result` returns `Inspect()` of [`LastPoppedStackElement`](../internal/vm/vm.go). A nil last value, or a `Result` call before a successful run, returns `"null"`.

`print` writes to process stdout through [`object.Output`](../internal/object/builtin.go). A file run prints what the program writes with `print`. The benchmark prints `Result` after timing `Run`.

## Errors

Boq failures are `*boq.Error` values. Hosts outside this module can inspect them without importing `internal/` packages.

| Kind | When | Typical payload |
|------|------|-----------------|
| `KindConfig` | Builder usage, such as no input or compiling a bytecode file | `Message` |
| `KindCompile` | Missing source, lex, parse, compile, or bytecode write | `Diagnostics`, `Sources`, `Abort` |
| `KindLoad` | Missing or unreadable `.boqc` file | `Message` |
| `KindRuntime` | VM failure | `Message`; `Error()` prefixes `vm error:` |

`Diagnostic` and `Span` copy the public fields of [`diag.Diagnostic`](../internal/diag/diag.go). `Render` writes rustc-style snippets for compile diagnostics and a single line for load or runtime errors. `ColorEnabled` follows the same TTY and `NO_COLOR` rules as the CLI renderer.

[`boqc`](../cmd/boqc/main.go) renders compile diagnostics with `Abort` from the error. Driver flag errors `E0002`–`E0004` stay in the CLI.

## Callers

| Caller | Package use |
|--------|-------------|
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | `File(path)`. `-c` calls `Compile` and `Save`. A run calls `Run` |
| [`cmd/benchmark/main.go`](../cmd/benchmark/main.go) | VM engine: `Source("bench.boq", input)`, `Compile`, time `Run`, print `Result` |
| Go host | Same builder. Import path `github.com/bosley/boq` |

`boqc` compile-only path:

```go
prog := buildProgram(path)
if err := prog.Compile(); err != nil {
    failProgram(err)
}
if err := prog.Save(outPath); err != nil {
    failProgram(err)
}
```

The benchmark times only `Run`, matching a VM measurement after compile.

## Tests

| File | What it covers |
|------|----------------|
| [`program_test.go`](../program_test.go) | Source and file run, compile/save/load, parse and compile diagnostics, runtime errors, missing files, builder input checks |
| [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go) | CLI run, compile and load, default `.boqc` path, caret display, runtime errors |

## Source map

| Path | Role |
|------|------|
| [`builder.go`](../builder.go) | `Builder`, input setters, `Build` |
| [`program.go`](../program.go) | `Compile`, `Save`, `Run`, `Result` |
| [`error.go`](../error.go) | Public `Error`, `Diagnostic`, `Render`, `ColorEnabled` |
| [`internal/origin/`](../internal/origin/origin.go) | File parse and compile used by `File` |
| [`internal/compiler/bytecode.go`](../internal/compiler/bytecode.go) | `.boqc` save and load |
| [`internal/vm/vm.go`](../internal/vm/vm.go) | Bytecode execution |

## Planned

Later work extends the builder. Callers keep using `File`, `Source`, `BytecodeFile`, `Compile`, `Save`, and `Run`.

### Host symbols

A Go program will inject functions and values that Boq can name. Boq source will declare those names with `extern`. At run time the VM will look up the injected symbol and call into the host.

```go
prog, err := boq.New().
    File("script.boq").
    // Extern("httpGet", httpGet)
    Build()
```

### Linked bytecode

Compiled `.boqc` units will declare `extern` names that another unit or the host provides. The builder will link those units so large programs can compile incrementally and assemble at load time.

```go
prog, err := boq.New().
    File("app.boq").
    // Link("lib/math.boqc")
    Build()
```

### Host surface still to grow

- `print` currently writes to process stdout. A host may later supply its own output writer.
- `Result` currently returns the inspected last VM value as a string. A host may later receive a public value type.
