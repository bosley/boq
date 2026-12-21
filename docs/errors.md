# Errors

Boq reports numbered diagnostics from lexing, parsing, and compilation. The cutoff is bytecode generation: once a `.boqc` file is loaded, or the VM is running, errors stay as plain runtime messages. Mapping those failures back to source is out of scope.

Related pages: [lexing and parsing](lexing+parsing.md), [compiler and bytecode](compiler+bytecode.md), [virtual machine](virtual-machine.md), and the [docs index](readme.md).

## Contents

- [Display](#display)
- [Cutoff](#cutoff)
- [Catalog](#catalog)
- [Pipeline](#pipeline)
- [Tests](#tests)

## Display

[`internal/diag`](../internal/diag/render.go) prints rustc-style reports. Color is used when stderr is a terminal and `NO_COLOR` is unset.

```text
error[E0302]: cannot assign to const `x`
  --> program.boq:2:1
   |
 1 | const x = 1;
 2 | x = 2;
   | ^ `x` is constant

aborting due to 1 previous error
```

Each diagnostic has a stable code, a message, and usually a source span: file, 1-based line, 1-based column, and rune length. Driver errors such as a missing file print a single header line with no caret.

The REPL uses the same renderer. REPL lines are tagged `<repl>`.

## Cutoff

| Stage | Numbered source diagnostics |
|-------|-----------------------------|
| Driver / source load | Yes, `E0001`–`E0010` |
| Lex | Yes, `E0101`–`E0103` |
| Parse | Yes, `E0201`–`E0213` |
| Compile to bytecode | Yes, `E0301`–`E0325` |
| `.boqc` load | No |
| VM runtime | No |

The parser collects every lex and parse diagnostic. The compiler stops at the first compile error in a file. If an imported `.boq` file fails, Boq prints the imported file’s diagnostics and an `E0315` note on the `import` statement. A library import reports `E0319`, `E0320`, `E0321`, or `E0322` on the `import` itself.

## Catalog

### Driver

| Code | Meaning |
|------|---------|
| `E0001` | Source file not found |
| `E0002` | Compile requires a source file |
| `E0003` | Expected a single source or bytecode file |
| `E0004` | Cannot compile a bytecode file |
| `E0005` | Failed to read source file |
| `E0006` | Failed to write bytecode |
| `E0007` | Directory has no `app.boq` or `lib.boq` |
| `E0008` | Directory has both `app.boq` and `lib.boq` |
| `E0009` | Library test failed |
| `E0010` | Directory build failed for a reason other than library lookup, cycle, or name mismatch |

### Lex

| Code | Meaning |
|------|---------|
| `E0101` | Unexpected character |
| `E0102` | Unterminated string |
| `E0103` | Unterminated block comment |

### Parse

| Code | Meaning |
|------|---------|
| `E0201` | Expected a different token |
| `E0202` | Expected expression |
| `E0203` | Invalid integer literal |
| `E0204` | Invalid float literal |
| `E0205` | Invalid `for` initializer |
| `E0206` | Invalid assignment target |
| `E0207` | `import` needs at least one string path |
| `E0208` | Unclosed delimiter |
| `E0209` | Unexpected token |
| `E0210` | `import` used as an expression |
| `E0211` | Postfix `++` / `--` requires an identifier |
| `E0212` | Malformed `library` / `app` / `version` / `author` directive |
| `E0213` | Malformed `use`, including `use` as an expression and `use` with no string names |

### Compile

| Code | Meaning |
|------|---------|
| `E0301` | Undefined variable |
| `E0302` | Cannot assign to const |
| `E0303` | Cannot assign to builtin |
| `E0304` | Cannot assign to function name |
| `E0305` | Cannot assign to this binding |
| `E0306` | Unknown operator |
| `E0307` | `return` inside `env` |
| `E0308` | `break` outside loop |
| `E0309` | `continue` outside loop |
| `E0310` | `export` not at file or `env` top level |
| `E0311` | Name already defined in this scope |
| `E0312` | Import name collision |
| `E0313` | Circular import |
| `E0314` | Cannot read imported file |
| `E0315` | Imported `.boq` source file failed to compile |
| `E0316` | Directive outside an entry file, or a duplicate `library` / `app` / `version` / `author` |
| `E0317` | Missing required library or app metadata |
| `E0318` | Library has no exports |
| `E0319` | Unknown library import; the build was not given that library |
| `E0320` | Library name mismatch |
| `E0321` | Library cycle |
| `E0322` | Library failed to compile |
| `E0323` | Unknown module; the compile catalog has no such name |
| `E0324` | `use` name collision |
| `E0325` | `import("fs")` when `fs` is a native module |

## Pipeline

```mermaid
flowchart LR
  src[".boq source"] --> lex["Lexer spans and lex codes"]
  lex --> parse["Parser diagnostics"]
  parse --> compile["Compiler diagnostics"]
  compile --> bc["Bytecode"]
  bc --> vm["VM plain errors"]
  parse --> render["diag renderer"]
  compile --> render
```

Tokens carry `Line`, `Column`, and `Length`. AST nodes keep the token that started them, so compile diagnostics can point at the offending name or keyword.

[`parser.ParseFile`](../parser/parser.go) tags diagnostics with a filename. [`origin.Originator`](../internal/origin/origin.go) keeps the source text used by the renderer.

## Tests

| File | What it covers |
|------|----------------|
| [`internal/diag/render_test.go`](../internal/diag/render_test.go) | Colorless rustc layout and driver headers |
| [`lexer/lexer_test.go`](../lexer/lexer_test.go) | Columns, `E0101`, `E0102`, `E0103` |
| [`parser/parser_test.go`](../parser/parser_test.go) | Parse and lex codes, including unclosed blocks |
| [`internal/compiler/compiler_test.go`](../internal/compiler/compiler_test.go) | Compile codes and spans |
| [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go) | CLI caret display |
| [`internal/repl/repl_test.go`](../internal/repl/repl_test.go) | REPL diagnostic header |
