# Compiler and bytecode

The compiler turns a parsed Boq AST into stack bytecode. The [virtual machine](virtual-machine.md) then executes that bytecode. This page describes the compiler, the instruction encoding, and the `Bytecode` object as they exist in the tree today.

Related layers: [lexing and parsing](lexing+parsing.md) produce the AST, [grammar](grammar.md) defines the language, the [evaluator](evauator.md) is the tree-walking engine, and the [docs readme](readme.md) is the documentation index.

## Contents

- [Where compilation sits](#where-compilation-sits)
- [Object model](#object-model)
- [Compilation walk](#compilation-walk)
- [Expressions](#expressions)
- [Statements and bindings](#statements-and-bindings)
- [Scopes and symbols](#scopes-and-symbols)
- [Jumps, conditionals, and loops](#jumps-conditionals-and-loops)
- [Functions and closures](#functions-and-closures)
- [Bytecode representation](#bytecode-representation)
- [Opcodes](#opcodes)
- [Inspecting bytecode](#inspecting-bytecode)
- [Worked examples](#worked-examples)
- [Code map](#code-map)

## Where compilation sits

`boqc` is the default driver. A source file, bytecode file, or app/library directory is compiled or loaded, then run on the VM. The REPL also compiles each line and runs it on the VM. The tree-walking evaluator remains available to tests and the benchmark, and is documented in [evaluator](evauator.md).

```mermaid
flowchart LR
  src[".boq source"] --> lex["Lexer"]
  lex --> parse["Parser"]
  parse --> ast["AST RootNode"]
  ast --> comp["Compiler"]
  comp --> bc["Bytecode"]
  bc --> vm["VM"]
  ast --> eval["Evaluator"]
  bc --> file[".boqc gob file"]
  file --> vm
```

| Entry | How compilation starts | Next step |
|-------|------------------------|-----------|
| `boqc file.boq` | [`boq.Program`](../program.go) compiles through [`origin.FromFileWithLibrariesTraceModules`](../internal/origin/file_originator.go) | [`vm.NewWithHost`](../internal/vm/vm.go) runs the bytecode with host externs and native modules |
| `boqc -c file.boq` | Same compile path | [`Bytecode.Save`](../internal/compiler/bytecode.go) writes `.boqc` |
| `boqc libdir` / `boqc -l libdir appdir` | [`build.BuildDir`](../internal/build/build.go) compiles the entry and links libraries given by `-l` | VM runs library tests or the app |
| `boqc file.boqc` | [`boq.Program`](../program.go) loads with [`Bytecode.Load`](../internal/compiler/bytecode.go) | VM runs the loaded bytecode |
| REPL line | Parse via [`origin.FromLine`](../internal/origin/line_originator.go), then [`compiler.NewWithState`](../internal/compiler/compiler.go) | VM with persisted globals |
| Tests / benchmark | Tests use `compiler.New()` after parse. The VM benchmark uses [`boq.New().Source`](../builder.go) | VM or instruction assertions |

File and line originators always construct a fresh compiler. The REPL keeps one [`SymbolTable`](../internal/compiler/symbol_table.go) across lines so global indices stay stable.

```mermaid
sequenceDiagram
  participant CLI as boqc
  participant Prog as boq.Program
  participant Origin as origin.FromFileWithLibrariesTraceModules
  participant Parser as parser.Parse
  participant Comp as compiler.Compiler
  participant VM as vm.VM

  CLI->>Prog: Run()
  Prog->>Origin: Bytecode()
  Origin->>Parser: Parse(source)
  Parser-->>Origin: ast.RootNode
  Origin->>Comp: New then Compile(root)
  Comp-->>Origin: Bytecode with Instructions, Constants, NumLocals
  Origin-->>Prog: bytecode
  Prog->>VM: New and Run
```

## Object model

The compiler is a single-pass recursive walk over [`ast.Node`](../ast/ast.go). It collaborates with four nearby types: the AST from the parser, the [`code`](../internal/code/code.go) encoder, runtime [`object`](../internal/object/object.go) values for the constant pool, and the VM that later consumes [`Bytecode`](../internal/compiler/bytecode.go).

```mermaid
classDiagram
  class Compiler {
    constants []object.Object
    symbolTable *SymbolTable
    scopes []CompilationScope
    scopeIndex int
    loops []*loopContext
    savedLoops [][]*loopContext
    Compile(node) error
    Bytecode() *Bytecode
  }
  class CompilationScope {
    instructions Instructions
    lastInstruction EmittedInstruction
    previousInstruction EmittedInstruction
  }
  class SymbolTable {
    store map[string]Symbol
    numDefinitions int
    numLocals int
    Outer *SymbolTable
    FreeSymbols []Symbol
    isBlock bool
  }
  class Bytecode {
    Instructions Instructions
    Constants []object.Object
    NumLocals int
  }
  class CompiledFunction {
    Instructions Instructions
    NumLocals int
    NumParameters int
  }
  Compiler --> CompilationScope : current chunk
  Compiler --> SymbolTable : names to slots
  Compiler --> Bytecode : main chunk
  Compiler --> CompiledFunction : function constants
  Bytecode --> CompiledFunction : pool entries
```

| Piece | Role |
|-------|------|
| [`Compiler`](../internal/compiler/compiler.go) | Walks the AST, emits into the current scope, owns the shared constant pool |
| [`CompilationScope`](../internal/compiler/compiler.go) | Instruction buffer plus last/previous emitted opcodes, used to rewrite `OpPop` after expression statements inside `if` and function bodies |
| [`SymbolTable`](../internal/compiler/symbol_table.go) | Maps names to scope + index; nested tables implement functions, blocks, and free variables |
| [`loopContext`](../internal/compiler/compiler.go) | Collects forward `break` / `continue` jump sites for the innermost loop |
| [`Bytecode`](../internal/compiler/bytecode.go) | Main instruction stream, constant pool, main-frame local count, imported pages, declared extern names, required native modules, root exports, and unit metadata |
| [`object.CompiledFunction`](../internal/object/compiled_function.go) | Function body stored as a constant; `OpClosure` turns it into a runtime closure |

`compiler.New()` seeds the global symbol table with every name in [`object.Builtins`](../internal/object/builtin.go):

| Index | Name |
|------:|------|
| 0 | `len` |
| 1 | `print` |
| 2 | `first` |
| 3 | `last` |
| 4 | `rest` |
| 5 | `push` |
| 6 | `pop` |
| 7 | `split` |
| 8 | `join` |
| 9 | `bytes` |
| 10 | `string` |

`Bytecode()` snapshots the **current** (main) scope instructions, the shared constant pool, and `symbolTable.frameLocalCount()`. Function bodies live inside `CompiledFunction` constants. `Bytecode.Instructions` holds the main chunk. See [Functions and closures](#functions-and-closures).

## Compilation walk

`Compile` type-switches on the AST node. Each expression leaves one value on the VM stack. Each expression statement then emits `OpPop`. `let`, `const`, assignment, `return`, `break`, `continue`, and `for` are statements and manage the stack themselves.

```mermaid
flowchart TD
  node["Compile(node)"] --> kind{node type}
  kind -->|RootNode| stmts["Compile each statement"]
  kind -->|ExpressionStatement| expr["Compile expression"] --> pop["emit OpPop"]
  kind -->|literal / operator / call| emit["emit opcodes, leave a value"]
  kind -->|Let / Const / Assign| bind["compile value, emit Set*"]
  kind -->|If / For / logical| jump["emit jumps, back-patch"]
  kind -->|FunctionLiteral| scope["enterScope, compile body, OpClosure"]
```

Unknown node types fall through the switch and `Compile` returns `nil`. The full opcode list is in [Opcodes](#opcodes). Compiler failures are numbered diagnostics with a source span. The catalog lives in [errors](errors.md).

| Condition | Code |
|-----------|------|
| Unknown infix / prefix / postfix operator | `E0306` |
| Name missing from the symbol table | `E0301` |
| Assign or postfix on `const` | `E0302` |
| Assign to a builtin | `E0303` |
| Assign to a named function’s own name | `E0304` |
| `break` / `continue` with an empty loop stack | `E0308` / `E0309` |

Entering a function pushes a new `CompilationScope` and a nested symbol table, and parks the current loop stack on `savedLoops`. That is why `break` inside a nested function is a compile error even when the function sits inside a loop.

## Expressions

### Literals and constants

Integers, floats, and strings become constant-pool objects and `OpConstant <index>`. Booleans emit `OpTrue` / `OpFalse`. There is no `null` literal in the AST; the compiler emits `OpNull` when an `if` branch produces no value.

```boq
1 + 2
```

| Offset | Instruction | Pool |
|-------:|-------------|------|
| 0000 | `OpConstant 0` | `Integer 1` |
| 0003 | `OpConstant 1` | `Integer 2` |
| 0006 | `OpAdd` | |
| 0007 | `OpPop` | from the expression statement |

Each literal appends a new pool entry. `1 + 1` stores `Integer 1` twice.

Arrays compile each element, then `OpArray <count>`. Hashes sort keys by `key.String()`, compile key then value for each pair, then `OpHash <2 * pairCount>`. Indexing compiles the left side, the index, then `OpIndex`. Member reads compile the object, the member name, then `OpMember`.

`env({...})` compiles as a nested zero-argument function so the body can capture outer locals. After the body runs, the compiler emits each exported name, its live cell, and a const flag, then `OpMakeEnv`. The VM calls that function immediately and leaves the namespace on the stack.

`import("file.boq")` compiles each source path to a [`Page`](../internal/compiler/bytecode.go) with its own instruction stream, constant pool, and export list. `import("math")` loads the library directory given for `math`, compiles or loads that unit, and stores it as a page with `Kind` `library`. The importer emits `OpImport` and then `OpGetExport` plus a store for each lifted name. An imported name may be re-exported from `lib.boq`.

`use("fs")` checks the compile catalog from [`SetModules`](../internal/compiler/compiler.go), defines a const named `fs`, emits `OpGetModule` with the module name, then stores that env. Required names are recorded on `Bytecode.Modules` and `Page.Modules`. The catalog survives imported-page snapshot and restore, matching libraries. Imported pages still start with a fresh symbol table, so they write `use("fs")` themselves. An unknown name is `E0323`. A name already defined in that scope is `E0324`. `import("fs")` when `fs` is in the catalog is `E0325`.

### Operators

Infix operators compile left, then right, then one opcode, except `<` / `<=` and `&&` / `||`.

| Source | Compile order | Opcode |
|--------|---------------|--------|
| `+` `-` `*` `/` `%` | left, right | `OpAdd` `OpSub` `OpMul` `OpDiv` `OpMod` |
| `>` `>=` `==` `!=` | left, right | `OpGreater` `OpGreaterEqual` `OpEqualEqual` `OpNotEqual` |
| `<` | right, left | `OpGreater` |
| `<=` | right, left | `OpGreaterEqual` |
| prefix `!` `-` | operand | `OpBang` `OpMinus` |
| postfix `++` `--` | load name | `OpPlusPlus` `OpMinusMinus` |

`<` and `<=` reuse the greater-than opcodes by swapping operands, so `1 < 2` becomes constants `2`, `1`, then `OpGreater`.

Postfix expressions in the AST carry only the identifier token. The compiler resolves that name, rejects `const`, loads the current value, and emits the postfix opcode. The VM uses the preceding `OpGetGlobal` / `OpGetLocal` / `OpGetFree` to write the updated number back; see [virtual machine](virtual-machine.md).

### Calls

A call compiles the callee, then each argument left to right, then `OpCall <argc>`. Builtins are loaded with `OpGetBuiltin`. User functions are closures produced by `OpClosure`.

```boq
len([]);
```

```
0000 OpGetBuiltin 0
0002 OpArray 0
0005 OpCall 1
0007 OpPop
```

## Statements and bindings

| AST node | What the compiler emits |
|----------|-------------------------|
| [`LetStatement`](../ast/let_statement.go) | `Define` the name, compile the value, `OpSetGlobal` or `OpSetLocal` |
| [`ConstStatement`](../ast/const_statement.go) | Same stores as `let`, with `DefineConst` so later writes fail |
| [`AssignStatement`](../ast/assign_statement.go) | Resolve the name, compile the value, `OpSetGlobal` / `OpSetLocal` / `OpSetFree` |
| [`ReturnStatement`](../ast/return_statement.go) | Compile the value, `OpReturnValue` |
| [`ExpressionStatement`](../ast/expression_statement.go) | Compile the expression, `OpPop` |
| [`BlockStatement`](../ast/block_statement.go) | Compile each inner statement in order |
| [`ForStatement`](../ast/for_statement.go) | See [loops](#loops) |
| [`BreakStatement`](../ast/break_statement.go) / [`ContinueStatement`](../ast/continue_statement.go) | Forward `OpJump` recorded on the current `loopContext` |
| [`ExportStatement`](../ast/export_statement.go) | Bind like `let` / `const` and record the name as a module export |
| [`ImportStatement`](../ast/import_statement.go) | Compile each source file or library to a page, `OpImport`, then lift exports into current slots |
| [`UseStatement`](../ast/use_statement.go) | Check the module catalog, define a const, `OpGetModule`, then store the env |
| [`LibraryStatement`](../ast/meta_statement.go) / [`AppStatement`](../ast/meta_statement.go) / version / author | Record unit metadata on `lib.boq` or `app.boq` |
| [`ExternStatement`](../ast/extern_statement.go) | Declare a const extern symbol and record the name on `Bytecode.Externs` |
| [`MemberAssignStatement`](../ast/member_assign_statement.go) | Compile object, name, and value, then `OpSetMember` |

Top-level `let x = 1; x = 2; x;` compiles to:

```
0000 OpConstant 0
0003 OpSetGlobal 0
0006 OpConstant 1
0009 OpSetGlobal 0
0012 OpGetGlobal 0
0015 OpPop
```

`const` uses the same store opcodes as `let`. The constant flag lives on the symbol; assignment and postfix consult that flag at compile time.

When a `let` or `const` binds a function literal, the parser copies the binding name onto [`FunctionLiteral.Name`](../ast/function_literal.go). The compiler then defines that name in `FunctionScope` so the body can recurse with `OpCurrentClosure`.

## Scopes and symbols

A [`Symbol`](../internal/compiler/symbol_table.go) is `{Name, Scope, Index, Constant}`.

| Scope | Meaning | Load | Store | Capture for a closure |
|-------|---------|------|-------|------------------------|
| `GLOBAL` | Top-level `let` / `const` | `OpGetGlobal` | `OpSetGlobal` | `OpGetGlobalCell` |
| `LOCAL` | Function parameter, function `let`/`const`, or block `let`/`const` | `OpGetLocal` | `OpSetLocal` | `OpGetLocalCell` |
| `BUILTIN` | Predeclared builtin | `OpGetBuiltin` | compile error | `loadSymbol` fallback |
| `EXTERN` | Host-injected name declared with `extern` | `OpGetExtern` | compile error `E0302` | `loadSymbol` fallback |
| `FREE` | Name from an enclosing function | `OpGetFree` | `OpSetFree` | `OpGetFreeCell` |
| `FUNCTION` | The current named function | `OpCurrentClosure` | compile error | `loadSymbol` fallback |

```mermaid
flowchart TD
  resolve["SymbolTable.Resolve(name)"] --> here{"in this table?"}
  here -->|yes| hit["return symbol"]
  here -->|no| outer{"Outer exists?"}
  outer -->|no| miss["undefined"]
  outer -->|yes| rec["Outer.Resolve"]
  rec --> block{"this table isBlock?"}
  block -->|yes| pass["return outer symbol as-is"]
  block -->|no| glob{"GLOBAL or BUILTIN?"}
  glob -->|yes| pass2["return outer symbol as-is"]
  glob -->|no| free["defineFree: FREE slot"]
```

Three table constructors matter:

| Constructor | When | Locals |
|-------------|------|--------|
| `NewSymbolTable` | Program / REPL globals | Top-level names are `GLOBAL`. `numLocals` tracks block slots on the main frame |
| `NewEnclosedSymbolTable` | Function body | Names are `LOCAL`, indices start at 0. Parameters are defined first |
| `NewBlockSymbolTable` | `if` branch or `for` | Names are `LOCAL`. Indices continue from the enclosing frame and stay unique inside that frame |

`if` and `for` call `enterBlockScope` / `leaveBlockScope`. Leaving a block copies the block’s high-water local count onto the outer table. `Bytecode.NumLocals` is that count for the main frame; a `CompiledFunction.NumLocals` is the count for that function. The VM uses the count to reserve stack slots. Details of the stack layout belong in [virtual machine](virtual-machine.md).

Block locals at the top level still use local opcodes. `if (true) { let x = 1; x }` compiles with `NumLocals = 1`:

```
0000 OpTrue
0001 OpJumpNotTruthy 14
0004 OpConstant 0
0007 OpSetLocal 0
0009 OpGetLocal 0
0011 OpJump 15
0014 OpNull
0015 OpPop
```

A block resolves outer names without turning them into free variables, so a nested `if` inside a function still uses `OpGetLocal` for the function’s own bindings.

## Jumps, conditionals, and loops

Jump operands are absolute byte offsets into the current instruction stream. The compiler is one pass, so it emits a placeholder operand `9999`, compiles the skipped region, then back-patches with `changeOperand`.

```mermaid
sequenceDiagram
  participant C as Compiler
  participant Ins as instructions

  C->>Ins: emit OpJumpNotTruthy 9999
  Note over C: remember position P
  C->>Ins: compile consequence
  C->>Ins: maybe rewrite trailing OpPop
  C->>Ins: emit OpJump 9999
  Note over C: remember position Q
  C->>Ins: patch P with current length
  C->>Ins: compile alternative or OpNull
  C->>Ins: patch Q with current length
```

### If expressions

After the condition, `OpJumpNotTruthy` skips the consequence when the VM’s `if` truthiness reports false. That check treats `false` and `null` as falsey and every other value as truthy. After a consequence or alternative block:

- if the last opcode is `OpPop`, that pop is removed so the block’s last expression stays as the `if` value
- otherwise the compiler emits `OpNull`

A missing `else` also emits `OpNull`. Then `OpJump` skips the alternative, and the first jump is patched to the alternative start.

`if (true) { 10 }; 3333;`:

```
0000 OpTrue
0001 OpJumpNotTruthy 10
0004 OpConstant 0
0007 OpJump 11
0010 OpNull
0011 OpPop
0012 OpConstant 1
0015 OpPop
```

`if (true) { let x = 1; }` ends the consequence with `OpSetLocal`, so the compiler inserts `OpNull` as the `if` value.

### Short-circuit `&&` and `||`

`&&` and `||` compile to coerce-jumps. Those jumps pop the tested value and use the VM’s broader truthiness (`0`, `""`, empty arrays, and empty hashes count as false). `OpAnd` and `OpOr` stay in the opcode table and in the VM switch.

`true && false`:

```
0000 OpTrue
0001 OpJumpNotTruthyCoerce 12
0004 OpFalse
0005 OpJumpNotTruthyCoerce 12
0008 OpTrue
0009 OpJump 13
0012 OpFalse
0013 OpPop
```

`true || false` mirrors that with `OpJumpTruthyCoerce`, then `OpFalse` / `OpJump` / `OpTrue`.

### Loops

A `for` is a statement. The compiler opens a block for the whole loop (so `for (let x = …)` stays inside the loop), compiles init, records `loopStart`, compiles the condition, emits `OpJumpNotTruthy`, opens a nested block for the body, back-patches `continue` jumps to the post clause, compiles post, emits `OpJump loopStart`, then back-patches the condition jump and every `break` to the instruction after the loop.

```mermaid
flowchart TD
  init["compile Init"] --> start["loopStart"]
  start --> cond["compile Condition"]
  cond --> jnt["OpJumpNotTruthy afterLoop"]
  jnt --> body["compile Body in nested block"]
  body --> cont["continue target = here"]
  cont --> post["compile Post"]
  post --> back["OpJump loopStart"]
  back --> after["afterLoop: patch break and condition"]
```

`for (let x = 1; x < 3; x = x + 1) { x }` with `NumLocals = 1`:

```
0000 OpConstant 0     // 1
0003 OpSetLocal 0
0005 OpConstant 1     // 3, right side of <
0008 OpGetLocal 0
0010 OpGreater
0011 OpJumpNotTruthy 28
0014 OpGetLocal 0
0016 OpPop            // body expression statement
0017 OpGetLocal 0     // post: x = x + 1
0019 OpConstant 2
0022 OpAdd
0023 OpSetLocal 0
0025 OpJump 5
```

`continue` jumps to the post clause. `break` jumps past the loop. Nested loops push another `loopContext`; `break` / `continue` always target the innermost loop. Entering a function clears the loop stack, so `break` inside a nested function is rejected.

## Functions and closures

A function literal:

1. `enterScope()` — new instruction buffer, enclosed symbol table, saved loop stack
2. If `node.Name` is set, `DefineFunctionName`
3. Define each parameter as a local
4. Compile the body block
5. If the body ended with `OpPop`, rewrite that pop as `OpReturnValue` so the last expression is the return value
6. If `lastInstructionIs(OpReturnValue)` is false, emit `OpReturn` (implicit `null`)
7. For each free symbol, `loadSymbolCell` in the **enclosing** scope
8. `leaveScope()`, store a `CompiledFunction` constant, emit `OpClosure <constIndex> <freeCount>`

```mermaid
sequenceDiagram
  participant Outer as enclosing scope
  participant Inner as function scope
  participant Pool as constants

  Outer->>Inner: enterScope
  Inner->>Inner: define params, compile body
  Inner->>Inner: ensure OpReturnValue or OpReturn
  Inner-->>Outer: instructions, free symbols, NumLocals
  Outer->>Outer: loadSymbolCell for each free
  Outer->>Pool: CompiledFunction
  Outer->>Outer: OpClosure index freeCount
```

Empty body `func() { }` stores a function whose instructions are just `OpReturn`. `func() { 5 + 10 }` rewrites the trailing pop into `OpReturnValue`.

Closures capture **cells**, so later assignment is visible to every scope that shares the binding. Creating the closure pushes one cell per free variable; `OpClosure` moves those cells onto the new closure. Reads inside the nested function use `OpGetFree`, which unwraps the cell. Writes use `OpSetFree`.

```boq
func(a) {
  func(b) {
    a + b
  }
}
```

Inner function (constant 0): `OpGetFree 0`, `OpGetLocal 0`, `OpAdd`, `OpReturnValue`.  
Outer function (constant 1): `OpGetLocalCell 0`, `OpClosure 0 1`, `OpReturnValue`.  
Main: `OpClosure 1 0`, `OpPop`.

A named binding such as `let countDown = func(x) { countDown(x - 1); }` compiles the recursive call as `OpCurrentClosure`, which pushes the running closure.

## Bytecode representation

### Instruction encoding

[`code.Instructions`](../internal/code/code.go) is `[]byte`. Each instruction is one opcode byte followed by zero or more operands. Two-byte operands are big-endian `uint16`. One-byte operands are raw bytes.

| Layout | Bytes | Example |
|--------|------:|---------|
| opcode | 1 | `OpAdd` → `01` |
| opcode + `uint8` | 2 | `OpGetLocal 1` → `1e 01` |
| opcode + `uint16` | 3 | `OpConstant 2` → `00 00 02` |
| opcode + `uint16` + `uint8` | 4 | `OpClosure 65534 255` → `21 ff fe ff` |

```mermaid
flowchart LR
  subgraph inst["one instruction"]
    op["opcode: 1 byte"] --> a["operand 0"]
    a --> b["operand 1 if present"]
  end
```

| Operand width | Go encoding | Used for | Limit in the encoder |
|--------------:|-------------|----------|----------------------|
| 1 | `byte(o)` | locals, frees, builtins, call argc, closure free count | 255 |
| 2 | `binary.BigEndian.PutUint16` | constant index, global index, jump target, array/hash count | 65535 |

`Make` looks up the opcode definition, allocates `1 + sum(widths)` bytes, writes the opcode, then writes each operand. `ReadOperands` is the inverse and is what the VM and the disassembler use. Jump targets are absolute offsets; the VM sets `ip = pos - 1` because the fetch loop increments `ip` before decoding.

There is no bounds check in the compiler for the 255 / 65535 limits, and jump placeholders use the constant `9999`.

### Constant pool

The pool is `[]object.Object` shared by the main chunk and every nested function. Pool indices are compilation-wide. Typical compile-time entries:

| Object | Produced by |
|--------|-------------|
| `*object.Integer` | integer literal |
| `*object.Float` | float literal |
| `*object.String` | string literal |
| `*object.CompiledFunction` | function literal |

`CompiledFunction` holds the function’s instructions, local count, and parameter count. The VM creates closures and cells at runtime from those compile-time function constants.

### Line info

Emitted bytecode stores opcodes and operands. Instruction dumps label each instruction with its byte offset (`0000`, `0003`, …). Source spans live on lexer tokens. Compile diagnostics use those spans; bytecode itself does not store a source map.

### `Bytecode` and `.boqc` files

```go
type Bytecode struct {
	Instructions code.Instructions
	Constants    []object.Object
	NumLocals    int
	Pages        []Page
	Externs      []string
	Modules      []string
	Exports      []Export
	Kind         string
	Name         string
	Version      string
	Author       string
}
```

`Save` writes gob values in order: instructions, constants, `NumLocals`, imported `Pages`, `Externs`, root `Exports`, unit metadata, and `Modules`. `Load` reads the same values. If an older file ends after constants, `Load` treats a trailing EOF as `NumLocals = 0` and no pages. A missing trailing `Modules` field loads as empty, matching older `.boqc` files. A page with no `Constants` uses the parent pool, which keeps older `.boqc` files runnable. Each newly compiled page and library unit carries its own constant pool. Object types that gob must see are registered in [`object.init`](../internal/object/object.go). Directory builds cache with format `boq-unit-4`.

The CLI writes `.boqc` next to the source unless `-o` is set. See the project [README](../README.md) for the driver flags.

## Opcodes

Opcode numbers are `iota` values from [`internal/code/code.go`](../internal/code/code.go). “Emitted” means the current compiler walk can produce the opcode.

| Byte | Hex | Name | Operands | Emitted | Role |
|-----:|-----|------|----------|:-------:|------|
| 0 | `0x00` | `OpConstant` | `uint16` pool index | yes | Push `constants[index]` |
| 1 | `0x01` | `OpAdd` | — | yes | Pop right, pop left, push sum / concat |
| 2 | `0x02` | `OpPop` | — | yes | Discard top of stack |
| 3 | `0x03` | `OpSub` | — | yes | Subtract |
| 4 | `0x04` | `OpMul` | — | yes | Multiply |
| 5 | `0x05` | `OpDiv` | — | yes | Divide |
| 6 | `0x06` | `OpMod` | — | yes | Remainder |
| 7 | `0x07` | `OpTrue` | — | yes | Push true |
| 8 | `0x08` | `OpFalse` | — | yes | Push false |
| 9 | `0x09` | `OpEqualEqual` | — | yes | Equality |
| 10 | `0x0a` | `OpNotEqual` | — | yes | Inequality |
| 11 | `0x0b` | `OpGreater` | — | yes | `>`; also used for `<` after swapping operands |
| 12 | `0x0c` | `OpGreaterEqual` | — | yes | `>=`; also used for `<=` after swapping operands |
| 13 | `0x0d` | `OpAnd` | — | defined | VM pops two values and pushes coerced boolean `&&` |
| 14 | `0x0e` | `OpOr` | — | defined | VM pops two values and pushes coerced boolean `\|\|` |
| 15 | `0x0f` | `OpMinus` | — | yes | Unary negation |
| 16 | `0x10` | `OpBang` | — | yes | Unary `!` with VM bang truthiness |
| 17 | `0x11` | `OpPlusPlus` | — | yes | Postfix `++`; VM writes back through the preceding get |
| 18 | `0x12` | `OpMinusMinus` | — | yes | Postfix `--` |
| 19 | `0x13` | `OpJumpNotTruthy` | `uint16` target | yes | Pop; jump if `if`/`for` considers the value falsey |
| 20 | `0x14` | `OpJump` | `uint16` target | yes | Unconditional jump |
| 21 | `0x15` | `OpNull` | — | yes | Push null |
| 22 | `0x16` | `OpGetGlobal` | `uint16` index | yes | Push unwrapped global |
| 23 | `0x17` | `OpSetGlobal` | `uint16` index | yes | Pop into global cell |
| 24 | `0x18` | `OpArray` | `uint16` count | yes | Pop `count` values into an array |
| 25 | `0x19` | `OpHash` | `uint16` count | yes | Pop `count` key/value stack slots into a hash |
| 26 | `0x1a` | `OpIndex` | — | yes | Pop index, pop left, push element |
| 27 | `0x1b` | `OpCall` | `uint8` argc | yes | Call closure or builtin under `argc` arguments |
| 28 | `0x1c` | `OpReturnValue` | — | yes | Return top of stack from the current frame |
| 29 | `0x1d` | `OpReturn` | — | yes | Return null from the current frame |
| 30 | `0x1e` | `OpGetLocal` | `uint8` index | yes | Push unwrapped local |
| 31 | `0x1f` | `OpSetLocal` | `uint8` index | yes | Pop into local cell |
| 32 | `0x20` | `OpGetBuiltin` | `uint8` index | yes | Push builtin function |
| 33 | `0x21` | `OpClosure` | `uint16` pool index, `uint8` free count | yes | Build a closure from a compiled function and free cells |
| 34 | `0x22` | `OpGetFree` | `uint8` index | yes | Push unwrapped free variable |
| 35 | `0x23` | `OpCurrentClosure` | — | yes | Push the running closure |
| 36 | `0x24` | `OpJumpNotTruthyCoerce` | `uint16` target | yes | Pop; jump if coerced value is false; used by `&&` |
| 37 | `0x25` | `OpJumpTruthyCoerce` | `uint16` target | yes | Pop; jump if coerced value is true; used by `\|\|` |
| 38 | `0x26` | `OpSetFree` | `uint8` index | yes | Pop into free cell |
| 39 | `0x27` | `OpGetGlobalCell` | `uint16` index | yes | Push the global cell for closure capture |
| 40 | `0x28` | `OpGetLocalCell` | `uint8` index | yes | Push the local cell for closure capture |
| 41 | `0x29` | `OpGetFreeCell` | `uint8` index | yes | Push the free cell for nested capture |
| 42 | `0x2a` | `OpMakeEnv` | `uint16` export count | yes | Pop name/cell/const triples into an `Env` |
| 43 | `0x2b` | `OpMember` | — | yes | Pop member name, pop env, push member |
| 44 | `0x2c` | `OpSetMember` | — | yes | Pop value, name, and env; write member |
| 45 | `0x2d` | `OpImport` | `uint16` page index | yes | Run an imported page and keep its exports |
| 46 | `0x2e` | `OpGetExport` | `uint16` name constant | yes | Push a value from the last import |
| 47 | `0x2f` | `OpGetExtern` | `uint16` extern index | yes | Push a host value for a declared extern |
| 48 | `0x30` | `OpGetModule` | `uint16` name constant | yes | Push a native module env |

`&&` and `||` currently compile to the coerce-jump sequences above. The VM still executes `OpAnd` and `OpOr` if those bytes appear in a chunk.

Operand meanings at a glance:

| Opcode group | Operand | Meaning |
|--------------|---------|---------|
| `OpConstant`, `OpClosure` | first operand | Index into the shared constant pool |
| `OpClosure` | second operand | Number of free cells already pushed |
| `OpGetGlobal`, `OpSetGlobal`, `OpGetGlobalCell` | index | Slot in the VM globals array |
| `OpGetLocal`, `OpSetLocal`, `OpGetLocalCell` | index | Slot in the current frame, parameters first |
| `OpGetFree`, `OpSetFree`, `OpGetFreeCell` | index | Slot in `closure.Free` |
| `OpMakeEnv` | count | Number of exported name/cell/const triples |
| `OpImport` | page index | Slot in `Bytecode.Pages` |
| `OpGetExport` | name constant | Export name from the last `OpImport` |
| `OpGetBuiltin` | index | Slot in `object.Builtins` |
| `OpGetExtern` | index | Slot in `Bytecode.Externs` |
| `OpGetModule` | name constant | Module name string in the constant pool |
| `OpArray` | count | Elements already on the stack |
| `OpHash` | count | Stack slots, two per pair |
| `OpCall` | argc | Arguments already on the stack above the callee |
| jump opcodes | target | Absolute byte offset in the current instruction stream |

## Inspecting bytecode

The repo has no `boqc` flag that prints bytecode. The built-in listing is [`Instructions.String`](../internal/code/code.go), covered by [`code_test.go`](../internal/code/code_test.go):

```
0000 OpAdd
0001 OpGetLocal 1
0003 OpConstant 2
0006 OpConstant 65535
0009 OpClosure 65534 255
```

Compiler tests in [`compiler_test.go`](../internal/compiler/compiler_test.go) compile source, then compare `compiler.Bytecode().Instructions` and the constant pool against `code.Make(...)` sequences. Function bodies are asserted as `[]code.Instructions` inside the pool. [`modules_test.go`](../internal/compiler/modules_test.go) covers `env`, member access, `import` and `use` opcodes, plus compile errors for illegal `export`, `return` inside `env`, missing or unparsable imports, unknown modules, `use` collisions, and `import` of a native module name.

To print a listing while working in the tree, compile a program and call `Instructions.String()` on the main chunk and on each `*object.CompiledFunction` in `Constants`. Nested function listings use offsets relative to that function’s own instruction slice.

`String()` walks by decoding each opcode. On an unknown opcode it writes `ERROR: …` and `continue`s without advancing the index.

## Worked examples

### Closure with assignment to a free name

```boq
func() {
  let n = 1;
  func() { n = 2; }
}
```

Main: `OpClosure 3 0`, `OpPop`. Pool: `1`, `2`, inner function, outer function.

Inner:

```
0000 OpConstant 1
0003 OpSetFree 0
0005 OpReturn
```

Outer:

```
0000 OpConstant 0
0003 OpSetLocal 0
0005 OpGetLocalCell 0
0007 OpClosure 2 1
0011 OpReturnValue
```

### Named recursion

```boq
let countDown = func(x) { countDown(x - 1); };
```

Function body:

```
0000 OpCurrentClosure
0001 OpGetLocal 0
0003 OpConstant 0
0006 OpSub
0007 OpCall 1
0009 OpReturnValue
```

### Hash key order

```boq
{"b": 2, "a": 1}
```

Keys compile in `String()` order, so the pool is `"a"`, `1`, `"b"`, `2`, then `OpHash 4`.

## Code map

| Path | What to read |
|------|----------------|
| [`internal/compiler/compiler.go`](../internal/compiler/compiler.go) | AST walk, emit, scopes, jumps, closures |
| [`internal/compiler/symbol_table.go`](../internal/compiler/symbol_table.go) | Define / resolve, blocks, free variables, const flag |
| [`internal/compiler/bytecode.go`](../internal/compiler/bytecode.go) | `Bytecode` struct, gob `Save` / `Load` |
| [`internal/code/code.go`](../internal/code/code.go) | Opcodes, `Make`, `ReadOperands`, disassembly |
| [`internal/object/compiled_function.go`](../internal/object/compiled_function.go) | Function constant layout |
| [`internal/object/closure.go`](../internal/object/closure.go) | Runtime closure the VM builds from `OpClosure` |
| [`internal/object/cell.go`](../internal/object/cell.go) | Heap box used when a binding is captured or assigned |
| [`internal/origin/file_originator.go`](../internal/origin/file_originator.go) | File parse + compile |
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | CLI compile, save, load, run |
| [`internal/compiler/compiler_test.go`](../internal/compiler/compiler_test.go) | Expected instruction sequences |
| [`internal/compiler/modules_test.go`](../internal/compiler/modules_test.go) | `OpMakeEnv`, member opcodes, `OpImport` / `OpGetExport`, `OpGetModule`, module compile errors, `NewWithState` |
| [`internal/compiler/symbol_table_test.go`](../internal/compiler/symbol_table_test.go) | Define / resolve, const flags, `Has` |
| [`internal/compiler/bytecode_test.go`](../internal/compiler/bytecode_test.go) | Save/load round trip and legacy `.boqc` files |
| [`internal/compiler/library_test.go`](../internal/compiler/library_test.go) | Library metadata, root exports, and `import("math")` |
| [`internal/build/build_test.go`](../internal/build/build_test.go) | Directory builds, cache reuse, and library tests |
| [`internal/code/code_test.go`](../internal/code/code_test.go) | Encoding and `Instructions.String` |
| [`internal/langtest/`](../internal/langtest/examples_test.go) | Example programs and `.boqc` round trip of a multi-file import |
| [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go) | CLI compile, `-c` / `-o`, load `.boqc`, missing file, parse error |
| [`docs/errors.md`](errors.md) | Numbered compile diagnostics |

Execution of these opcodes, stack frames, cells, and truthiness rules is documented in [virtual machine](virtual-machine.md).
