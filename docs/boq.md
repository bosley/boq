# Boq package

The `boq` package is the public entry point for compiling and running Boq. [`boqc`](../cmd/boqc/main.go), the [benchmark](../cmd/benchmark/main.go) VM engine, and other Go programs configure a builder, then compile, save, or run through [`boq.Program`](../program.go). Compiler, bytecode, and VM packages stay internal.

Related pages: [compiler and bytecode](compiler+bytecode.md), [virtual machine](virtual-machine.md), [errors](errors.md), and the [docs index](readme.md).

## Contents

- [Role in the pipeline](#role-in-the-pipeline)
- [Builder](#builder)
- [Host symbols](#host-symbols)
- [Native modules](#native-modules)
- [Libraries and apps](#libraries-and-apps)
- [Compile, save, load, and run](#compile-save-load-and-run)
- [Results](#results)
- [Errors](#errors)
- [Callers](#callers)
- [Tests](#tests)
- [Source map](#source-map)
- [Planned](#planned)

## Role in the pipeline

A host picks one input: a `.boq` file, in-memory source, a `.boqc` file, or an app or library directory. The program compiles or loads bytecode, then runs it on the VM. Saved `.boqc` files re-enter at load.

```mermaid
flowchart LR
  host["boqc / benchmark / Go host"] --> builder["boq.Builder"]
  builder --> prog["Program"]
  prog --> origin["origin.FromFileWithLibrariesTraceModules"]
  prog --> source["in-memory parse and compile"]
  prog --> dir["directory build"]
  prog --> load["Bytecode.Load"]
  origin --> bc["Bytecode"]
  source --> bc
  dir --> bc
  load --> bc
  bc --> save["Bytecode.Save"]
  bc --> vm["VM.Run"]
  vm --> result["print output / Result"]
```

| Input | How the program obtains bytecode | Next step |
|-------|----------------------------------|-----------|
| `File("program.boq")` | [`origin.FromFileWithLibrariesTraceModules`](../internal/origin/file_originator.go) | `Compile`, `Save`, or `Run` |
| `Source(name, text)` | [`parser.ParseFile`](../parser/parser.go) and [`compiler.New`](../internal/compiler/compiler.go) | `Compile`, `Save`, or `Run` |
| `BytecodeFile("program.boqc")` or `File` with a `.boqc` suffix | [`Bytecode.Load`](../internal/compiler/bytecode.go) | `Run` |
| `Dir("appdir")` or `Dir("libdir")` | [`build.BuildDir`](../internal/build/build.go) | `Compile`, `Save`, or `Run` |

The REPL still compiles each line through [`origin.FromLine`](../internal/origin/line_originator.go) and [`compiler.NewWithState`](../internal/compiler/compiler.go) so globals persist across lines.

## Builder

[`boq.New`](../builder.go) returns an empty builder. Each setter records one input. [`Build`](../builder.go) requires exactly one of `File`, `Source`, `BytecodeFile`, or `Dir`.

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
| `Dir(path)` | App or library directory containing `app.boq` or `lib.boq` |
| `Library(path)` | Library directory used to resolve `import("name")`. Repeat for each dependency |
| `Extern(name, value)` | Inject a host function or value. The script must declare `name` with `extern` |
| `Stdlib()` | Register the built-in native modules. This slice registers `fs` with path helpers and file handles |
| `Module(name, members)` | Register a custom native module. Members use the same conversion as `Extern` |
| `Verbose(w)` | Write compile and build stages to `w`. `boqc -v` uses stderr |
| `Build()` | Validate the builder and return a `*Program` |

## Host symbols

A Go program injects functions and values that Boq can name. Boq source declares those names with `extern`. Host functions use ordinary Go signatures. Boq converts arguments to the parameter types and converts the result back to a Boq value. One signature is used per extern. A wrong kind or arity becomes a conversion error and the host function is not entered.

Public values implement [`Value`](../value.go). Hosts inspect a value with `GetType()`, which returns a hard [`Type`](../value.go) enum such as `TypeString` or `TypeInteger`. There is no string type tag.

```go
func greet(name string) string {
    return "hello, " + name
}

func add(a, b int64) int64 {
    return a + b
}

prog, err := boq.New().
    File("examples/interop/script.boq").
    Extern("greet", greet).
    Extern("add", add).
    Extern("appName", "interop").
    Extern("retries", 3).
    Build()
```

```boq
extern greet;
extern add;
extern appName;
extern retries;

print(greet("josh"));
print(add(2, 3));
print(appName);
print(retries);
```

### Supported Go types

Boq converts each host argument to the Go parameter type, then converts the Go result back to a Boq value. Conversion is by kind. A string parameter does not accept an integer.

| Boq value | Go parameter or result types |
|-----------|------------------------------|
| integer | `int`, `int8`, `int16`, `int32`, `int64`, `uint`, `uint8`, `uint16`, `uint32`, `uint64`, `uintptr` |
| float | `float32`, `float64`. An integer argument is also accepted for a float parameter |
| boolean | `bool` |
| string | `string` |
| bytes | `[]byte`. A string argument is also accepted for a `[]byte` parameter |
| array | slices and Go arrays, such as `[]int64`, `[]string`, `[]Value` |
| hash | maps whose keys convert to hash keys, such as `map[string]int64` |
| `env` | `*Env`, `Env` |
| callable | `*Callable` |
| any public value | `Value`, `any`, `*Integer`, `*Float`, `*Boolean`, `*String`, `*Bytes`, `*Null`, `*Array`, `*Hash`, `*HostObject`, `*HostError` |
| `null` | `nil` for pointers, slices, maps, interfaces, and functions |

Injected non-function values use the same conversion. `Extern("retries", 3)` becomes a Boq integer. `Extern("names", []string{"a", "b"})` becomes a Boq array.

Host functions may return:

| Return | Boq result |
|--------|------------|
| no values | `null` |
| one supported value | that value |
| `error` | `null` when nil, otherwise a host error that stops `Run` |
| `(T, error)` | `T` when the error is nil, otherwise a host error that stops `Run` |

Integer parameters reject overflow, such as `1000` for `int8` or `-1` for `uint8`. Variadic functions such as `func(xs ...int64) int64` accept the matching trailing arguments.

Unsupported parameter types, including channels and arbitrary structs, fail conversion. The host function is not entered.

Compile allows unresolved `extern` names, including `boqc -c`. `Run` fails with `unresolved extern <name>` when a declared name is looked up and the host did not provide it. Using a name without `extern` is compile diagnostic `E0301`. Assigning to an extern is `E0302`. Imported files declare their own `extern`s; host names do not leak through `import`.

See [`examples/interop`](../examples/interop). That example also writes `import("math")` and passes `Library("examples/interop/math")`. Host `extern` names stay separate from library exports.

## Native modules

`Stdlib()` registers the built-in modules. `Module(name, members)` registers a custom module. `Build()` leaves stdlib off unless the host called `Stdlib()`. Duplicate module names are a config error. A Boq library whose name matches a registered native module is also a config error.

Scripts bind a module with `use("fs")`. Compile sees module names. Run sees module environments. Unknown `use("foo")` fails at compile when the catalog is known (`E0323`). A loaded `.boqc` file whose host omitted a required module fails at run with `unresolved module <name>`.

```go
prog, err := boq.New().
    File("examples/interop/modules.boq").
    Stdlib().
    Module("demo", map[string]any{
        "greet": greet,
    }).
    Build()
```

```boq
use("fs", "demo");
print(demo.greet("josh"));
print(fs.exists("."));
```

`boqc` and the REPL call `Stdlib()`. Embedding examples stay explicit. See [`examples/fs`](../examples/fs) and [`examples/interop`](../examples/interop).

## Libraries and apps

A library is a directory with `lib.boq`. An app is a directory with `app.boq`. `import("math")` is the dependency. The build is given each outside library directory with `-l` or `Library(path)`. An app build also registers each immediate child directory that contains `lib.boq`. The compiler reads `library "math"` from that `lib.boq`, builds or reuses the artifact, links the unit, and lifts its exports.

```boq
library "math";
version "0.1.0";
author "Boq";

import("add.boq");
export add = add;
```

```boq
app "demo";
version "0.1.0";
author "Boq";

import("math");
print(add(2, 3));
```

`import("math")` succeeds when `math` is a library directory given to the build, or when an app build discovered `math` as a child directory with `lib.boq`. A missing library is compile diagnostic `E0319`. A library cycle is `E0321`. A path that ends in `.boq` is a relative source import. Any other import path is a library name. A library may `import` another library by name; every needed directory still has to be given with `-l` or `Library(path)`.

Directory builds write artifacts under that unit's `build/`. An app build compiles each given library into the app `build/` as `<name>.boqc`, reuses that file while the library hash matches, and links it into the app artifact. A library change rebuilds the local library binary and then the app. An app-only change reuses the local library binary and rebuilds the app. `boqc <libdir>` compiles the library and runs `tests/*.boq`. The build registers that library for its own `lib.boq` and tests, so those tests may `import` the library being built. Directory lookup and cycle failures use `E0319` and `E0321`. `E0010` remains the fallback for other build failures. `boqc -l examples/libs/math examples/app` builds and runs the app. `boqc -v` writes those stages, including each `-l` path and `lib.boq` check, to stderr.

```go
prog, err := boq.New().
    Dir("examples/app").
    Library("examples/libs/math").
    Build()
```

In-memory source:

```go
prog, err := boq.New().
    Source("app.boq", `print("hello");`).
    Build()
```

## Compile, save, load, and run

| Method | What it does |
|--------|----------------|
| `Compile()` | Parse and compile source into bytecode. A directory input builds the app or library into `build/`. A bytecode input returns a config error |
| `Save(path)` | Write `.boqc`. Source inputs compile first when needed |
| `Run()` | Compile or load if needed, then `vm.NewWithHost` and `Run`. A library directory runs `tests/*.boq` with the same module table |
| `Result()` | Inspected last VM value after a successful `Run` |

`Run` compiles or loads on demand, so a host can `Build` and then `Run`. Compile-only drivers call `Compile` and `Save`.

File compile in [`program.go`](../program.go):

```go
originator := origin.FromFileWithLibrariesTraceModules(p.file, p.libraries, p.moduleNames, p.trace)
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
| `KindRuntime` | VM failure, including a builtin or host `Error` | `Message`; `Error()` prefixes `vm error:` |

`Diagnostic` and `Span` copy the public fields of [`diag.Diagnostic`](../internal/diag/diag.go). `Render` writes rustc-style snippets for compile diagnostics and a single line for load or runtime errors. `ColorEnabled` follows the same TTY and `NO_COLOR` rules as the CLI renderer.

[`boqc`](../cmd/boqc/main.go) renders compile diagnostics with `Abort` from the error. Driver flag errors `E0002`–`E0004` stay in the CLI.

## Callers

| Caller | Package use |
|--------|-------------|
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | `Stdlib()`, then `File(path)` or `Dir(path)`. `-l` adds `Library(path)`. `-v` calls `Verbose(os.Stderr)`. File `-c` calls `Compile` and `Save`. Directory `-c` prints `Artifact()` and `Save`s only with `-o`. A run calls `Run` |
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
| [`program_test.go`](../program_test.go) | Source and file run, compile/save/load, parse and compile diagnostics, runtime errors, missing files, builder input checks, directory builds, and verbose stages |
| [`extern_test.go`](../extern_test.go) | Host `Extern` injection, typed conversion across integers, floats, slices, maps, and env, unresolved names, const assignment, and eval/VM agreement |
| [`module_test.go`](../module_test.go) | `Stdlib`, custom `Module`, compile without stdlib, loaded bytecode missing modules, library `use("fs")`, and library name conflict |
| [`value_test.go`](../value_test.go) | Public `GetType()` enum values |
| [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go) | CLI run, compile and load, default `.boqc` path, caret display, runtime errors, library and app directories, and `-v` stages |

## Source map

| Path | Role |
|------|------|
| [`builder.go`](../builder.go) | `Builder`, input setters, `Dir`, `Library`, `Extern`, `Stdlib`, `Module`, `Verbose`, `Build` |
| [`internal/stdlib/`](../internal/stdlib/fs.go) | Built-in native module environments, including `fs` path helpers and file handles |
| [`program.go`](../program.go) | `Compile`, `Save`, `Run`, `Result`, `Artifact` |
| [`value.go`](../value.go) | Public `Value` types and hard `Type` enum |
| [`convert.go`](../convert.go) | Convert between host Go values, public `Value`s, and internal objects |
| [`error.go`](../error.go) | Public `Error`, `Diagnostic`, `Render`, `ColorEnabled` |
| [`internal/origin/`](../internal/origin/origin.go) | File parse and compile used by `File` |
| [`internal/compiler/bytecode.go`](../internal/compiler/bytecode.go) | `.boqc` save and load |
| [`internal/vm/vm.go`](../internal/vm/vm.go) | Bytecode execution |

## Planned

Later work extends the builder. Callers keep using `File`, `Source`, `BytecodeFile`, `Dir`, `Library`, `Extern`, `Verbose`, `Compile`, `Save`, and `Run`.

### Host surface still to grow

- `print` currently writes to process stdout. A host may later supply its own output writer.
- `Result` currently returns the inspected last VM value as a string. Host functions already receive public `Value` arguments.
