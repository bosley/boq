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

`make run` starts the REPL. `make test` runs the test suite.

### CLI

Flags must come before the file path.

| Command | What it does |
|---------|----------------|
| `boqc` | Start the REPL |
| `boqc file.boq` | Compile and run a source file |
| `boqc -c file.boq` | Compile source to `file.boqc` |
| `boqc -c -o out.boqc file.boq` | Compile source to a chosen bytecode path |
| `boqc file.boqc` | Load and run a bytecode file |

The REPL keeps globals across lines and prints the last value of each line. Running a file prints only what the program writes with `print`.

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

### Values

- integers, such as `42`
- floats, such as `3.14`, `0.5`, and `.5`
- booleans `true` and `false`
- strings in double quotes
- arrays, such as `[1, 2, 3]`
- hashes, such as `{"name": "boq", "n": 1}`
- `null`

Mixed integer and float arithmetic promotes to float. Integer `/` stays integer division, so `5 / 2` is `2` and `5 / 2.0` is `2.5`.

Identifiers may use letters, `_`, and `?`, for example `has_attribute?`.

### Operators

- arithmetic: `+`, `-`, `*`, `/`, `%`
- comparison: `==`, `!=`, `<`, `>`, `<=`, `>=`
- logical: `&&`, `||`, `!` (`&&` and `||` bind looser than `==` and short-circuit)
- prefix: `-x`, `!x`
- postfix: `++`, `--` (these produce a value, so `print(x++)` works)
- index: `array[0]`, `hash["name"]`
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
| `len` | Length of an array or string |
| `first` | First array element |
| `last` | Last array element |
| `rest` | Array without the first element |
| `push` | New array with a value appended |
| `pop` | New array without the last element |
| `split` | Split a string on a separator |
| `join` | Join an array of strings |

## Examples

- [examples/program.boq](examples/program.boq) walks through the current language features
- [examples/fibonacci.boq](examples/fibonacci.boq) defines recursive Fibonacci; the file itself does not call `print`
- [examples/bug-1.boq](examples/bug-1.boq) shows closures and a call-arity error

## License

MIT. See [LICENSE](LICENSE).
