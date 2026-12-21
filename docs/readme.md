# Boq implementation map

Boq is a small programming language with a Go implementation. Source files use the `.boq` extension. The [`boqc`](../cmd/boqc/main.go) driver compiles a program to bytecode and runs it on a stack VM. A tree-walking evaluator is also in the tree and is selected by the [benchmark](../cmd/benchmark/main.go).

This tree started from the MIT-licensed [monkey implementation by Bradford Hamilton](https://github.com/bradford-hamilton/monkey-lang). The language tour and CLI flags live in the [root README](../README.md). This page is the map of the implementation as it stands now.

## Contents

- [What Boq is](#what-boq-is)
- [Pipeline](#pipeline)
- [Packages and objects](#packages-and-objects)
- [Documentation index](#documentation-index)
- [Repo layout](#repo-layout)
- [Build and run](#build-and-run)
- [Entrypoints](#entrypoints)
- [Suggested reading order](#suggested-reading-order)

## What Boq is

Boq programs bind names with `let` and `const`, define functions with `func`, and run statements and expressions. Values include integers, floats, booleans, strings, bytes, arrays, hashes, `env` namespaces, host objects, and `null`. Control flow uses `if`/`else`, `for`, `break`, `continue`, and `return`. Builtins are `print`, `len`, `first`, `last`, `rest`, `push`, `pop`, `split`, `join`, `bytes`, and `string`. Named scopes use `env`, `export`, and `import`. `import("file.boq")` loads a source file. `import("math")` loads a library named by a `-l` or `Library(path)` directory, or by an app child directory that contains `lib.boq`. Host programs inject names that scripts declare with `extern`. Native modules are bound with `use("fs")`. Library and app directories use `lib.boq` and `app.boq`.

The default engine is the bytecode VM. The CLI compiles `.boq` source, can write `.boqc` bytecode files, and can load those files back into the VM. The REPL compiles each line and runs it on the VM, keeping globals and the compiler symbol table across lines.

```boq
let greeting = "hello";
const n = 3;

let add = func(a, b) {
  return a + b;
};

print(add(1, 2));
print(greeting);
```

## Pipeline

Source goes through the lexer, parser, AST, compiler, and bytecode, then the VM produces a result. The evaluator is a second path from the AST to a result. Saved `.boqc` files re-enter at bytecode.

```mermaid
flowchart LR
  source[".boq source"] --> lexer["lexer"]
  lexer --> tokens["tokens"]
  tokens --> parser["parser"]
  parser --> ast["AST"]
  ast --> compiler["compiler"]
  compiler --> bytecode["bytecode"]
  bytecode --> save[".boqc file"]
  save --> load["Load"]
  load --> vm["VM"]
  bytecode --> vm
  vm --> result["result"]
  ast --> evaluator["evaluator"]
  evaluator --> result
```

| Stage | Package | Input | Output |
|-------|---------|-------|--------|
| Lex | [`lexer`](../lexer/lexer.go), [`token`](../token/token.go) | source text | tokens with 1-based line and column |
| Parse | [`parser`](../parser/parser.go), [`ast`](../ast/ast.go) | tokens | [`ast.RootNode`](../ast/ast.go) |
| Compile | [`internal/compiler`](../internal/compiler/compiler.go), [`internal/code`](../internal/code/code.go) | AST | [`compiler.Bytecode`](../internal/compiler/bytecode.go) |
| Persist | [`Bytecode.Save` / `Load`](../internal/compiler/bytecode.go) | bytecode | `.boqc` file via `encoding/gob` |
| Run | [`internal/vm`](../internal/vm/vm.go) | bytecode | stack values; `print` writes to stdout |
| Eval | [`internal/evaluator`](../internal/evaluator/evaluator.go) | AST | [`object.Object`](../internal/object/object.go) |

[`boq`](../program.go) is the public compile-and-run API. File inputs go through [`origin.FromFileWithLibrariesTraceModules`](../internal/origin/file_originator.go). [`cmd/boqc`](../cmd/boqc/main.go) and the benchmark VM engine call `boq`. The [REPL](../internal/repl/repl.go) calls [`origin.FromLine`](../internal/origin/line_originator.go) `Ast()`, then compiles with [`compiler.NewWithState`](../internal/compiler/compiler.go) so names persist across lines.

A file run prints what the program writes with `print`. The REPL also prints the last VM value of each line.

## Packages and objects

The `boq` package, driver, originators, and REPL sit above the language packages. The compiler and both engines share the [`object`](../internal/object/object.go) runtime.

```mermaid
flowchart TB
  boqc["cmd/boqc"] --> boqpkg["boq"]
  boqc --> repl["internal/repl"]
  bench["cmd/benchmark"] --> boqpkg
  bench --> lexer
  bench --> parser
  bench --> evaluator["internal/evaluator"]

  boqpkg --> origin["internal/origin"]
  boqpkg --> compiler["internal/compiler"]
  boqpkg --> vm["internal/vm"]

  repl --> origin
  repl --> compiler
  repl --> vm

  origin --> parser["parser"]
  origin --> compiler

  parser --> lexer["lexer"]
  parser --> ast["ast"]
  lexer --> token["token"]

  compiler --> ast
  compiler --> code["internal/code"]
  compiler --> object["internal/object"]

  vm --> compiler
  vm --> code
  vm --> object

  evaluator --> ast
  evaluator --> object
```

| Object / type | Role |
|---------------|------|
| [`token.Token`](../token/token.go) | Lexeme type, literal, and line |
| [`ast.RootNode`](../ast/ast.go) | Program: a list of statements |
| [`compiler.SymbolTable`](../internal/compiler/symbol_table.go) | Global, local, builtin, extern, free, and block names |
| [`compiler.Bytecode`](../internal/compiler/bytecode.go) | Instructions, constants, `NumLocals`, imported pages, extern names, and required native modules |
| [`code.Instructions`](../internal/code/code.go) | Byte opcodes and operands |
| [`object.CompiledFunction`](../internal/object/compiled_function.go) | Function body as bytecode |
| [`object.Closure`](../internal/object/closure.go) | Compiled function plus captured free values |
| [`object.Cell`](../internal/object/cell.go) | Heap box so assignment is visible through a closure |
| [`object.Function`](../internal/object/function.go) | Evaluator function: parameters, body, environment |
| [`object.Environment`](../internal/object/environment.go) | Evaluator name store, including `const` |
| [`object.Env`](../internal/object/env.go) | Named scope with live exported members |
| [`vm.Frame`](../internal/vm/frame.go) | Call frame: closure, instruction pointer, stack base |
| [`object.Object`](../internal/object/object.go) | Runtime value interface: `Type()` and `Inspect()` |

## Documentation index

| File | What it explains | Jump in |
|------|------------------|---------|
| [This map](readme.md) | Pipeline, packages, layout, build, and reading order | [Pipeline](#pipeline), [Packages and objects](#packages-and-objects) |
| [Grammar](grammar.md) | Language rules the parser implements | [Operator precedence](grammar.md#operator-precedence), [Productions](grammar.md#productions), [AST node types](grammar.md#ast-node-types) |
| [Lexing and parsing](lexing+parsing.md) | Lexer, tokens, Pratt parser, and AST types | [Lexer state machine](lexing+parsing.md#lexer-state-machine), [Token table](lexing+parsing.md#token-table), [Parser algorithm](lexing+parsing.md#parser-algorithm) |
| [Errors](errors.md) | Numbered lex, parse, and compile diagnostics | [Display](errors.md#display), [Catalog](errors.md#catalog), [Cutoff](errors.md#cutoff) |
| [Boq package](boq.md) | Public builder API for compile, save, load, and run | [Builder](boq.md#builder), [Callers](boq.md#callers), [Planned](boq.md#planned) |
| [Compiler and bytecode](compiler+bytecode.md) | AST walk, symbol table, opcodes, and `.boqc` files | [Object model](compiler+bytecode.md#object-model), [Opcodes](compiler+bytecode.md#opcodes), [Functions and closures](compiler+bytecode.md#functions-and-closures) |
| [Virtual machine](virtual-machine.md) | Stack, frames, globals, closures, and the fetch-decode-execute loop | [Fetch, decode, execute](virtual-machine.md#fetch-decode-execute), [Opcode stack effects](virtual-machine.md#opcode-stack-effects), [Calls and closures](virtual-machine.md#calls-and-closures) |
| [Evaluator](evauator.md) | Tree-walking `Eval`, environments, and builtins | [Eval loop](evauator.md#eval-loop), [Object model](evauator.md#object-model), [Compiler and VM](evauator.md#compiler-and-vm) |

The [root README](../README.md) covers the language, examples, and CLI. The repo [todo](../todo.md) tracks implementation work.

## Repo layout

| Path | What it holds |
|------|----------------|
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | CLI: REPL, compile, run `.boq`, load `.boqc`, build library and app directories |
| [`cmd/benchmark/main.go`](../cmd/benchmark/main.go) | Fibonacci timing for `-engine vm` or `-engine eval` |
| [`program.go`](../program.go), [`builder.go`](../builder.go), [`value.go`](../value.go), [`error.go`](../error.go) | Public `boq` package: compile, save, load, run, and host values |
| [`internal/repl/repl.go`](../internal/repl/repl.go) | Line-by-line compile and VM run |
| [`internal/origin/`](../internal/origin/origin.go) | `Originator`: file and line sources, parse, compile, errors |
| [`lexer/lexer.go`](../lexer/lexer.go) | Source to tokens |
| [`token/token.go`](../token/token.go) | Token types and keywords |
| [`parser/parser.go`](../parser/parser.go) | Tokens to AST; [`parser.Parse`](../parser/parser.go) is the helper |
| [`ast/`](../ast/ast.go) | AST node types |
| [`internal/compiler/`](../internal/compiler/compiler.go) | AST to bytecode, symbol table, Save/Load, library units |
| [`internal/build/`](../internal/build/build.go) | Directory builds, hash manifests, and library tests |
| [`internal/trace/`](../internal/trace/trace.go) | Optional verbose compile and build logging |
| [`internal/project/`](../internal/project/project.go) | `lib.boq` / `app.boq` discovery and the library directories given to a build |
| [`internal/code/code.go`](../internal/code/code.go) | Opcode definitions and encoding |
| [`internal/vm/`](../internal/vm/vm.go) | Bytecode VM and call frames |
| [`internal/evaluator/`](../internal/evaluator/evaluator.go) | Tree-walking evaluator |
| [`internal/object/`](../internal/object/object.go) | Runtime values, environments, builtins |
| [`internal/stdlib/`](../internal/stdlib/fs.go) | Built-in native modules; `fs` provides path helpers, file handles, and directory operations |
| [`internal/diag/`](../internal/diag/diag.go) | Numbered diagnostics and rustc-style rendering |
| [`examples/`](../examples/program.boq) | Sample `.boq` programs, including [`examples/program.boq`](../examples/program.boq), [`examples/fibonacci.boq`](../examples/fibonacci.boq), [`examples/bug-1.boq`](../examples/bug-1.boq), [`examples/env.boq`](../examples/env.boq), [`examples/some_file.boq`](../examples/some_file.boq), [`examples/some_other_file.boq`](../examples/some_other_file.boq), [`examples/fs`](../examples/fs), [`examples/libs/math`](../examples/libs/math), [`examples/app`](../examples/app), [`examples/demo`](../examples/demo), [`examples/interop`](../examples/interop), and [`examples/errors`](../examples/errors) |
| [`internal/langtest/`](../internal/langtest/corpus_test.go) | Shared language corpus, example golden runs, bytecode round trip |
| [`tools/syntax/`](../tools/syntax/install.sh) | VS Code and Cursor syntax highlighting |
| [`Makefile`](../Makefile) | `run`, `build-mac`, `build-linux`, `test`, `cover` |
| [`README.md`](../README.md) | Language and CLI guide |
| [`docs/`](readme.md) | Implementation docs |
| [`go.mod`](../go.mod) | Module `github.com/bosley/boq`, Go 1.23.4 |
| [`LICENSE`](../LICENSE) | MIT |

## Build and run

Requires Go 1.23 or later.

Start the REPL:

```sh
go run ./cmd/boqc
```

Run a source file:

```sh
go run ./cmd/boqc examples/program.boq
```

Build a local binary:

```sh
make build-mac
./build/boqc examples/fibonacci.boq
```

`make run` starts the REPL. `make test` runs `go test -v -race ./...`. `make cover` writes a cross-package profile with `-coverpkg=./...` and prints function coverage. `make build-linux` builds a Linux `build/boqc`. The suite includes unit tests, a shared language corpus on both engines, golden runs of the examples, CLI subprocess checks, and a scripted REPL session.

Flags may appear before or after the path. `-o` implies compile, even without `-c`. A compile-only run prints the bytecode or artifact path on stdout. Directory `-c` prints `Artifact()` and writes a second copy only when `-o` is set.

| Command | What it does |
|---------|----------------|
| `boqc` | Start the REPL |
| `boqc file.boq` | Compile and run a source file on the VM |
| `boqc -c file.boq` | Compile source to `file.boqc` and print that path |
| `boqc -o out.boqc file.boq` | Compile source to a chosen bytecode path and print that path |
| `boqc -c -o out.boqc file.boq` | Compile source to a chosen bytecode path and print that path |
| `boqc file.boqc` | Load and run a bytecode file |
| `boqc libdir` | Build a `lib.boq` directory and run `tests/*.boq` |
| `boqc appdir` | Build an `app.boq` directory and run the app |
| `boqc -c libdir` | Build a library and print the artifact path |
| `boqc -c appdir` | Build an app and print the artifact path |
| `boqc -c -o out.boqc appdir` | Build an app, also save bytecode to `out.boqc`, and print that path |
| `boqc -l libdir appdir` | Give the build a library directory for `import("name")` |
| `boqc -l libdir file.boq` | Run a source file that imports a library by name |
| `boqc -v ...` | Print build, parse, compile, and library-lookup stages on stderr |

Time both engines:

```sh
go run ./cmd/benchmark -engine vm
go run ./cmd/benchmark -engine eval
```

## Entrypoints

| Entrypoint | Starts |
|------------|--------|
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | CLI and REPL. File and bytecode runs go through `boq`. |
| [`boq.Builder`](../builder.go) | Public compile, save, load, and run API for `boqc`, the VM benchmark, and Go hosts. |
| [`internal/repl.Start`](../internal/repl/repl.go) | Interactive loop. Each line uses `origin.FromLine`, then compile and `vm.NewWithGlobalsState`. |
| [`origin.Originator`](../internal/origin/origin.go) | Shared parse/compile API: `Ast()`, `Bytecode()`, `Errors()`, `Ready()`, `Reset()`. |
| [`parser.Parse`](../parser/parser.go) | Lex and parse a string to `*ast.RootNode` plus numbered diagnostics. |
| [`compiler.Compiler.Compile`](../internal/compiler/compiler.go) | Walk an AST and emit bytecode. |
| [`vm.VM.Run`](../internal/vm/vm.go) | Execute bytecode. |
| [`evaluator.Eval`](../internal/evaluator/evaluator.go) | Walk an AST in an `object.Environment`. |
| [`cmd/benchmark/main.go`](../cmd/benchmark/main.go) | Time the `boq` VM path or the evaluator. |

## Suggested reading order

1. This map, then the [root README](../README.md) for the language surface.
2. [Grammar](grammar.md) for the rules the parser accepts, starting at [program structure](grammar.md#program-structure).
3. [Lexing and parsing](lexing+parsing.md) for tokens and AST types, starting at [pipeline](lexing+parsing.md#pipeline).
4. [Errors](errors.md) for numbered diagnostics, starting at [display](errors.md#display).
5. [Compiler and bytecode](compiler+bytecode.md) for opcodes and `.boqc` files, starting at [where compilation sits](compiler+bytecode.md#where-compilation-sits).
6. [Virtual machine](virtual-machine.md) for how the default engine runs those instructions, starting at [stack machine](virtual-machine.md#stack-machine).
7. [Evaluator](evauator.md) for the tree-walking engine, starting at [role in the pipeline](evauator.md#role-in-the-pipeline).
8. [Boq package](boq.md) for the public builder used by `boqc` and Go hosts, starting at [builder](boq.md#builder).

To follow a file run in code: [`cmd/boqc/main.go`](../cmd/boqc/main.go) → [`boq.Program.Run`](../program.go) → [`internal/origin/file_originator.go`](../internal/origin/file_originator.go) → [`parser.Parse`](../parser/parser.go) → [`compiler.Compile`](../internal/compiler/compiler.go) → [`vm.Run`](../internal/vm/vm.go). To follow a directory build: [`cmd/boqc/main.go`](../cmd/boqc/main.go) → [`boq.Program.Run`](../program.go) → [`internal/build/build.go`](../internal/build/build.go) → [`compiler.Compile`](../internal/compiler/compiler.go) → [`vm.Run`](../internal/vm/vm.go).
