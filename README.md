<p align="center">
  <img src="tools/syntax/icons/boq-readme.png" alt="Boq" width="128">
</p>
<br>

# Boq

Boq is a small programming language with a Go implementation. Source files use the `.boq` extension. The `boqc` driver compiles a program and runs it on a bytecode VM.

This tree started from the MIT-licensed [monkey implementation by Bradford Hamilton](https://github.com/bradford-hamilton/monkey-lang). Implementation docs live in [docs/readme.md](docs/readme.md).

## Requirements

- Go 1.23 or later

## Build and run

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

`make run` starts the REPL. `make test` runs the test suite. `make cover` reports cross-package coverage.

### CLI

Flags may appear before or after the path. `-o` implies compile, even without `-c`. A compile-only run prints the bytecode or artifact path on stdout. Directory `-c` prints `Artifact()` and writes a second copy only when `-o` is set.

| Command | What it does |
|---------|----------------|
| `boqc` | Start the REPL |
| `boqc file.boq` | Compile and run a source file |
| `boqc -c file.boq` | Compile source to `file.boqc` and print that path |
| `boqc -o out.boqc file.boq` | Compile source to a chosen bytecode path and print that path |
| `boqc -c -o out.boqc file.boq` | Compile source to a chosen bytecode path and print that path |
| `boqc file.boqc` | Load and run a bytecode file |
| `boqc libdir` | Build a library directory (`lib.boq`) and run its tests |
| `boqc appdir` | Build an app directory (`app.boq`) and run it |
| `boqc -c libdir` | Build a library and print the `build/` artifact path |
| `boqc -c appdir` | Build an app and print the `build/` artifact path |
| `boqc -c -o out.boqc appdir` | Build an app, also save bytecode to `out.boqc`, and print that path |
| `boqc -l libdir appdir` | Give the build a library directory for `import("name")` |
| `boqc -l libdir file.boq` | Run a source file that imports a library by name |
| `boqc -v ...` | Print build, parse, compile, and library-lookup stages on stderr |

The REPL keeps globals across lines and prints the last value of each line. Running a file prints only what the program writes with `print`.

### Embed in Go

Other Go programs import `github.com/bosley/boq` and use the same builder as `boqc`:

```go
prog, err := boq.New().File("examples/program.boq").Build()
if err != nil {
    return err
}
if err := prog.Run(); err != nil {
    return err
}
```

A host can inject functions and values. The script declares those names with `extern`. Host functions use ordinary Go signatures; Boq converts arguments and returns. Supported parameter and result kinds include integers, floats, booleans, strings, slices, maps, `*Env`, and `Value`. The full table is in [docs/boq.md](docs/boq.md#supported-go-types). Native modules are registered with `Stdlib()` or `Module(name, members)` and loaded in the script with `use`.

```go
prog, err := boq.New().
    File("examples/interop/script.boq").
    Extern("greet", greet).
    Extern("add", add).
    Extern("appName", "interop").
    Extern("retries", 3).
    Build()
```

Details live in [docs/boq.md](docs/boq.md) and [examples/interop](examples/interop).

## Language

```boq
let greeting = "hello";
const n = 3;

let add = func(a, b) {
  return a + b;
};

print(add(1, 2));
print(greeting);
```

### Bindings

- `let` declares a mutable name
- `const` declares a name that cannot be reassigned
- `name = value` assigns to an existing `let` binding
- `let` and `const` inside `if` and `for` blocks stay in those blocks
- `export` publishes a name from a file or `env` body; `export const` publishes a constant
- `extern` declares a host-injected name; the binding is constant
- `use("fs")` binds a native module `env` named `fs`; the binding is constant

### Values

- integers, such as `42`
- floats, such as `3.14`, `0.5`, and `.5`
- booleans `true` and `false`
- strings in double quotes
- bytes, built with `bytes("hello")`, `bytes([104, 105])`, or `bytes()`
- arrays, such as `[1, 2, 3]`
- hashes, such as `{"name": "boq", "n": 1}`
- `null`

Hash keys are integers, booleans, and strings. Mixed integer and float arithmetic promotes to float. Integer `/` stays integer division, so `5 / 2` is `2` and `5 / 2.0` is `2.5`. Bytes concatenate with `+`. `==` and `!=` compare byte contents.

Identifiers may use letters, `_`, and `?`, for example `has_attribute?`.

### Operators

- arithmetic: `+`, `-`, `*`, `/`, `%`
- comparison: `==`, `!=`, `<`, `>`, `<=`, `>=`
- logical: `&&`, `||`, `!` (`&&` and `||` bind looser than `==` and short-circuit)
- prefix: `-x`, `!x`
- postfix: `++`, `--` (these produce a value, so `print(x++)` works)
- index: `array[0]`, `hash["name"]`, `payload[0]`. A bytes index returns that byte as an integer. Strings are not indexable
- member: `obj.name`, including host objects such as an open file
- member assignment: `obj.name = value` writes an exported `env` member. Host objects reject member assignment
- call: `add(1, 2)`

### Control flow

```boq
if (n > 0) {
  print("positive");
} else {
  print("other");
}

for (let i = 0; i < 3; i++) {
  if (i == 1) {
    continue;
  }
  print(i);
}
```

`break` and `continue` apply to the innermost `for` loop. `continue` still runs the loop's post clause.

`if` and `for` treat only `false` and `null` as false, so `if (0)` takes the true branch. `&&` and `||` also treat `0`, `0.0`, `""`, and empty arrays, hashes, and bytes as false.

### Comments

```boq
// single-line comment

/*
  multi-line comment
*/
```

### Builtins

| Name | Use |
|------|-----|
| `print` | Print one or more values |
| `len` | Length of an array, string, or bytes |
| `first` | First array element |
| `last` | Last array element |
| `rest` | Array without the first element |
| `push` | New array with a value appended |
| `pop` | New array without the last element |
| `split` | Split a string on a separator |
| `join` | Join an array of strings |
| `bytes` | Build a byte payload from a string, bytes, or array of integers 0-255 |
| `string` | Convert bytes or a string to a string |

### Named scopes

`env({...})` builds an inline namespace. Names declared with `let` or `const` stay private. `export` publishes a member. The body can read outer names.

```boq
let prefix = "hi";

let myObject = env({
  let name = "secret";
  export setName = func(n) { name = n; };
  export getName = func() { return name; };
  export greet = func() { return prefix; };
});

myObject.setName("josh");
print(myObject.getName());
myObject.greet = func() { return prefix; };
```

`import("file.boq")` runs a file and lifts that file's exports into the current scope. `import("a.boq", "b.boq")` loads more than one path in one statement. Imported files are isolated: they see builtins, their own names, and names they import. Paths are string literals and resolve relative to the importing file. A path that ends in `.boq` is a source import. Any other `import` path is a library name. `import("math")` loads a library by name. A library outside the current app directory is given to the build with `-l` or `Library(path)`. An app also registers each immediate child directory that contains `lib.boq`, so `examples/demo` can `import("person")` with no `-l`. A library may import another library by name when that second directory is also given. `import` is a statement, so `let x = import("file.boq")` is a parse error.

`use("fs")` binds a native module as a const `env` named `fs`. `use("fs", "demo")` binds more than one module in one statement. After that, `fs.read(...)` is ordinary member access and a call. `boqc` and the REPL provide the standard modules. An embedding host opts in with `Stdlib()` or `Module(...)`. Imported files stay isolated, so a library or imported `.boq` file that needs `fs` writes `use("fs")` itself. `use` is a statement, so `let x = use("fs")` is a parse error. When `fs` is a native module, `import("fs")` is a compile error that asks for `use("fs")`.

```boq
use("fs");

print(fs.exists("notes.txt"));
print(string(fs.read("notes.txt")));
fs.write("notes.txt", "hello");

let file = fs.open("notes.txt");
file.seek(0, fs.SEEK_SET);
print(string(file.read(5)));
file.close();
```

The `fs` module follows Go's `os` filesystem calls. Path helpers and open handles are both available. A failed call, such as opening a missing file, stops the program.

| Member | Result |
|--------|--------|
| `fs.read(path)` | whole file as bytes |
| `fs.write(path, data)` | writes bytes or a string and returns `null` |
| `fs.exists(path)` | boolean |
| `fs.list(path)` | array of entry names |
| `fs.readDir(path)` | array of dir entries with `name` and `isDir` |
| `fs.stat(path)` / `fs.lstat(path)` | file info with `name`, `size`, `mode`, `modTime` (Unix seconds), `isDir` |
| `fs.mkdir(path)` / `fs.mkdir(path, perm)` | create one directory, default perm `0755` |
| `fs.mkdirAll(path)` / `fs.mkdirAll(path, perm)` | create a whole path |
| `fs.remove(path)` / `fs.removeAll(path)` | delete a file or tree |
| `fs.rename(old, new)` | rename a path |
| `fs.chmod(path, mode)` | change mode bits |
| `fs.open(path)` | open for reading |
| `fs.create(path)` | create or truncate for reading and writing |
| `fs.openFile(path, flags, perm)` | open with integer flags or an array of flags |
| `fs.getwd()` / `fs.chdir(path)` | working directory |
| `fs.tempDir()` | temp directory path |
| `fs.createTemp(dir, pattern)` | open a new temp file |
| `fs.mkdirTemp(dir, pattern)` | create a temp directory and return its path |

An open file supports `read(n)`, `write(data)`, `seek(offset, whence)`, `readAt(n, offset)`, `writeAt(data, offset)`, `close()`, `stat()`, `sync()`, `truncate(size)`, and `name()`. `read` and `readAt` return bytes. A short read or EOF returns the bytes that were available. `write` and `writeAt` return the number of bytes written. `seek` returns the new offset.

Flag and seek constants live on the module: `O_RDONLY`, `O_WRONLY`, `O_RDWR`, `O_APPEND`, `O_CREATE`, `O_EXCL`, `O_SYNC`, `O_TRUNC`, `SEEK_SET`, `SEEK_CUR`, `SEEK_END`. Boq has no bitwise OR, so integer flags can be combined with `+` or passed as an array.

Relative paths resolve against the process working directory.

A library directory has `lib.boq` with `library`, `version`, and `author`, then re-exports. An app directory has `app.boq` with `app`, `version`, and `author`. Directory builds write `build/` artifacts and reuse them when hashes match. Building a library registers that library for its own `lib.boq` and tests. An app build discovers child libraries, writes each linked library into the app `build/`, and recompiles that library only when its sources change. Libraries outside the app directory still need `-l` or `Library(path)`. `boqc -v` prints those stages, including each library path checked for `lib.boq`.

```sh
go run ./cmd/boqc -l examples/libs/math examples/app
```

```boq
import("some_file.boq");
myObject.setName("josh");
```

## Editor support

VS Code and Cursor highlighting lives in [`tools/syntax`](tools/syntax). Install it with:

```sh
./tools/syntax/install.sh --cursor
./tools/syntax/install.sh --vscode
```

Restart the editor after installing.

## Examples

- [examples/program.boq](examples/program.boq) walks through the current language features
- [examples/fibonacci.boq](examples/fibonacci.boq) defines recursive Fibonacci; the file itself does not call `print`
- [examples/bug-1.boq](examples/bug-1.boq) shows closures and a call-arity error
- [examples/env.boq](examples/env.boq) builds an inline `env` and uses exported members
- [examples/some_file.boq](examples/some_file.boq) exports a namespace for importers
- [examples/some_other_file.boq](examples/some_other_file.boq) imports that file and calls a lifted export
- [examples/fs](examples/fs) loads the native `fs` module with `use("fs")`
- [examples/interop](examples/interop) embeds Boq, injects host functions and values, imports a Boq library, and loads `fs` plus a custom module
- [examples/libs/math](examples/libs/math) is a library with `lib.boq` and tests
- [examples/app](examples/app) is an app that imports `math`
- [examples/demo](examples/demo) is an app that imports the nested `person` library with no `-l`
- [examples/errors/](examples/errors/) holds small programs that fail with numbered lex, parse, and compile diagnostics

## License

MIT. See [LICENSE](LICENSE).
