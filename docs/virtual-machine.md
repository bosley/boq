# Virtual Machine

The Boq virtual machine executes compiled bytecode. It is a stack machine with call frames, a globals array, and closures. Source for this page lives in [`internal/vm/vm.go`](../internal/vm/vm.go) and [`internal/vm/frame.go`](../internal/vm/frame.go).

## Contents

- [Role in the pipeline](#role-in-the-pipeline)
- [How to run a program](#how-to-run-a-program)
- [Runtime objects](#runtime-objects)
- [VM state](#vm-state)
- [Stack machine](#stack-machine)
- [Frames and the instruction pointer](#frames-and-the-instruction-pointer)
- [Fetch, decode, execute](#fetch-decode-execute)
- [Opcode stack effects](#opcode-stack-effects)
- [Worked stack traces](#worked-stack-traces)
- [Arithmetic, comparison, and logic](#arithmetic-comparison-and-logic)
- [Jumps, conditionals, and loops](#jumps-conditionals-and-loops)
- [Globals, locals, and cells](#globals-locals-and-cells)
- [Calls and closures](#calls-and-closures)
- [Builtins](#builtins)
- [Errors and halting](#errors-and-halting)
- [Source map](#source-map)

## Role in the pipeline

Boq turns source into a result in four stages. Lexing and parsing produce an AST ([lexing+parsing.md](lexing+parsing.md), [grammar.md](grammar.md)). The compiler walks that AST and emits bytecode plus a constant pool ([compiler+bytecode.md](compiler+bytecode.md)). The VM then runs those instructions.

A tree-walking evaluator also exists ([evauator.md](evauator.md)). The `boqc` driver and the REPL run programs on the VM.

```mermaid
flowchart LR
  src[".boq source"] --> parse["Lexer + parser"]
  parse --> ast["AST"]
  ast --> compiler["Compiler"]
  compiler --> bc["Bytecode<br/>instructions, constants, NumLocals"]
  bc --> vm["VM.Run"]
  vm --> out["print output / last stack value"]
  file[".boqc file"] --> load["Bytecode.Load"]
  load --> bc
```

The VM receives a [`compiler.Bytecode`](../internal/compiler/bytecode.go) value:

| Field | Role at runtime |
|-------|-----------------|
| `Instructions` | Byte stream for the main program |
| `Constants` | Integers, floats, strings, and `CompiledFunction` objects |
| `NumLocals` | Stack slots reserved for main-frame locals, such as `let` bindings inside a top-level `if` or `for` |
| `Pages` | Compiled imported files or linked libraries, each with instructions, locals, exports, and an optional private constant pool |
| `Modules` | Native module names required by `use` |
| `Exports` | Root names published by a library or app unit |

## How to run a program

Build and CLI details are in the project [README](../README.md) and [docs/readme.md](readme.md).

| Command | VM entry |
|---------|----------|
| `go run ./cmd/boqc` | REPL: compile each line, `vm.NewWithGlobalsState`, print `LastPoppedStackElement` |
| `go run ./cmd/boqc file.boq` | [`boq.Program.Run`](../program.go) compiles, then `vm.NewWithHost` and `Run`. Prints program `print` output |
| `go run ./cmd/boqc file.boqc` | `boq.Program.Run` loads bytecode, then the same `vm.NewWithHost` / `Run` path |
| `go run ./cmd/boqc -c file.boq` | `boq.Program.Compile` and `Save`. The VM stays idle |
| `go run ./cmd/boqc libdir` | Build the library, then run `tests/*.boq` on the VM |
| `go run ./cmd/boqc -l libdir appdir` | Build the app with the given library, then `vm.NewWithHost` and `Run` |
| `go run ./cmd/boqc -v file.boq` | Same file run, with parse/compile/run stages on stderr |
| `go run ./cmd/benchmark -engine=vm` | Time `boq.Program.Run` on a Fibonacci program and print `Result` |

File execution in [`cmd/boqc/main.go`](../cmd/boqc/main.go):

```go
prog := buildProgram(path)
if err := prog.Run(); err != nil {
    failProgram(err)
}
```

The REPL in [`internal/repl/repl.go`](../internal/repl/repl.go) keeps one globals slice of length `GlobalsSize` across lines and constructs the machine with `NewWithGlobalsState`. Tests in [`internal/vm/vm_test.go`](../internal/vm/vm_test.go) compile snippets, call `Run`, and inspect `LastPoppedStackElement`. [`internal/langtest`](../internal/langtest/corpus_test.go) runs complete programs, the example files, and a `.boqc` round trip. [`internal/repl/repl_test.go`](../internal/repl/repl_test.go) feeds a scripted session that persists a `let` across lines and recovers from a parse error.

Imported pages run with their own globals slice. Closures created while a page runs keep that slice and that page's constant pool, so exported functions still see the page's private globals and constants after the importer resumes. A linked library page also switches the VM onto that library's nested pages while the library initializes.

## Runtime objects

Every stack, global, constant, and free-variable slot holds an [`object.Object`](../internal/object/object.go).

```mermaid
flowchart TB
  VM["VM"] --> Stack["stack []Object"]
  VM --> Globals["globals []Object"]
  VM --> Consts["constants []Object"]
  VM --> Frames["frames []*Frame"]
  Frames --> Frame["Frame"]
  Frame --> Closure["Closure"]
  Closure --> Fn["CompiledFunction<br/>Instructions, NumLocals, NumParameters"]
  Closure --> Free["Free []Object"]
  Stack --> Obj["Integer, Float, Boolean, Null,<br/>String, Bytes, Array, Hash, Builtin,<br/>Closure, Cell, Env, HostObject, Error"]
  Globals --> Obj
  Consts --> Obj
  Free --> Obj
```

| Type | File | VM use |
|------|------|--------|
| `Integer`, `Float` | [`integer.go`](../internal/object/integer.go), [`float.go`](../internal/object/float.go) | Arithmetic, comparison, postfix `++` / `--` |
| `Boolean`, `Null` | [`boolean.go`](../internal/object/boolean.go), [`null.go`](../internal/object/null.go) | Singletons `vm.True`, `vm.False`, `vm.Null` |
| `String`, `Array`, `Hash` | [`string.go`](../internal/object/string.go), [`array.go`](../internal/object/array.go), [`hash.go`](../internal/object/hash.go) | Literals, indexing, builtins |
| `CompiledFunction` | [`compiled_function.go`](../internal/object/compiled_function.go) | Constant-pool function body |
| `Closure` | [`closure.go`](../internal/object/closure.go) | Callable value: function plus free variables |
| `Cell` | [`cell.go`](../internal/object/cell.go) | Heap box so assignment is visible to closures |
| `Builtin` | [`builtin.go`](../internal/object/builtin.go) | Go functions such as `len` and `print` |
| `Error` | [`error.go`](../internal/object/error.go) | Builtin failure returned as a stack value |

`OpConstant` copies `Integer` and `Float` constants onto the stack. Postfix mutation then updates the stack copy and leaves the constant pool intact. Other constant types are pushed by pointer.

## VM state

[`VM`](../internal/vm/vm.go) holds the live machine.

| Field | Meaning |
|-------|---------|
| `constants` | Main constant pool copied from bytecode. The current closure may carry a page or library pool instead |
| `stack` | Fixed array of `StackSize` (2048) object slots |
| `sp` | Index of the next free stack slot. Top of stack is `stack[sp-1]` |
| `globals` | Array of `GlobalsSize` (65536) slots, indexed by `OpGetGlobal` / `OpSetGlobal` |
| `frames` | Array of `MaxFrames` (1024) frame pointers |
| `framesIndex` | Number of active frames. Current frame is `frames[framesIndex-1]` |
| `maxFramesUsed` | High-water mark used when recycling frame objects |
| `host` | Host values for declared `extern` names |
| `modules` | Native module environments resolved by `OpGetModule` |

| Constant / singleton | Value |
|----------------------|-------|
| `StackSize` | 2048 |
| `MaxFrames` | 1024 |
| `GlobalsSize` | 65536 |
| `True`, `False`, `Null` | Shared immutable objects |

`New` wraps the main instructions in a `CompiledFunction` and a `Closure`, installs that as frame 0 with `basePointer` 0, and sets `sp` to `bytecode.NumLocals` so main locals occupy the bottom of the stack.

`NewWithGlobalsState` calls `New`, then replaces `globals` with the slice the REPL already owns.

`LastPoppedStackElement` returns `stack[sp]`. `pop` decrements `sp` and leaves the object in that slot, so the last expression-statement value remains readable after `OpPop`.

## Stack machine

Operands are pushed, operators pop their inputs and push a result, and expression statements emit `OpPop`. Locals live in the same array, below the operand area of the current frame.

```mermaid
flowchart TB
  subgraph stack["stack array, size 2048"]
    direction TB
    free["sp → next free slot"]
    ops["operand area of current frame"]
    locals["locals of current frame<br/>basePointer .. basePointer+NumLocals-1"]
    older["older frames' locals and saved operands"]
  end
```

`push` writes `stack[sp]` and increments `sp`. When `sp >= StackSize` it returns `stack overflow`.

Main-frame start for a program whose `NumLocals` is 1, such as `if (true) { let x = 1; x }`:

```mermaid
flowchart LR
  subgraph init["After vm.New"]
    direction TB
    s1["sp = 1"]
    s0["stack[0] reserved for local 0"]
  end
```

## Frames and the instruction pointer

A [`Frame`](../internal/vm/frame.go) is one activation record.

| Field | Meaning |
|-------|---------|
| `closure` | Closure being executed. Instructions come from `closure.Fn.Instructions` |
| `ip` | Instruction pointer. Starts at `-1` |
| `basePointer` | Stack index of local 0 for this call |

```mermaid
flowchart TB
  subgraph frames["frames"]
    f0["frames[0] main<br/>ip, basePointer=0"]
    f1["frames[1] callee"]
    f2["frames[2] nested callee"]
  end
  idx["framesIndex = 3"] --> f2
  f2 --> cl2["Closure"]
  f1 --> cl1["Closure"]
  f0 --> cl0["main Closure"]
```

`currentFrame` returns `frames[framesIndex-1]`. `pushFrame` stores a frame and increments `framesIndex` and `maxFramesUsed`. `popFrame` decrements `framesIndex` and returns the frame that just finished.

`callClosure` reuses `frames[framesIndex]` when `framesIndex < maxFramesUsed`, resetting `closure`, `basePointer`, and `ip` to `-1`. Otherwise it allocates a new `Frame` and calls `pushFrame`.

## Fetch, decode, execute

`Run` continues while `currentFrame.ip < len(Instructions)-1`. Each iteration increments `ip`, reads the opcode, then dispatches. A single-byte opcode in the last slot runs, because the check happens before the increment.

```mermaid
flowchart TD
  start["Run"] --> cond{"currentFrame.ip < len(Instructions)-1 ?"}
  cond -->|no| done["return nil"]
  cond -->|yes| inc["ip++"]
  inc --> fetch["op = Instructions[ip]"]
  fetch --> decode["switch op<br/>read operands, advance ip"]
  decode --> exec["mutate stack, globals, frames"]
  exec --> err{"error?"}
  err -->|yes| halt["return error"]
  err -->|no| cond
```

Jump opcodes store an absolute byte offset. The VM writes `ip = pos - 1` so the next loop increment lands on `pos`. Operand-bearing opcodes add the operand width to `ip` after the fetch increment.

The dispatch `switch` lists every opcode in [`internal/code/code.go`](../internal/code/code.go). An unrecognized byte falls through the `switch` and the loop continues at the next byte.

## Opcode stack effects

Encoding widths and the full instruction catalog are in [compiler+bytecode.md](compiler+bytecode.md#opcodes). The table below is the VM's runtime effect. `TOS` is the top of the stack.

| Opcode | Operands | Stack effect | Other effect |
|--------|----------|--------------|--------------|
| `OpConstant` | `uint16` index | push constant | copy integers and floats |
| `OpPop` | | pop TOS | |
| `OpAdd` `OpSub` `OpMul` `OpDiv` `OpMod` | | pop right, pop left, push result | see [arithmetic](#arithmetic-comparison-and-logic) |
| `OpTrue` `OpFalse` `OpNull` | | push singleton | |
| `OpEqualEqual` `OpNotEqual` `OpGreater` `OpGreaterEqual` | | pop right, pop left, push boolean | |
| `OpAnd` `OpOr` | | pop right, pop left, push boolean | coerce both sides |
| `OpBang` | | pop, push boolean | |
| `OpMinus` | | pop, push negated number | |
| `OpPlusPlus` `OpMinusMinus` | | pop number, push old value | write new value back to the binding |
| `OpJump` | `uint16` pos | | `ip = pos - 1` |
| `OpJumpNotTruthy` | `uint16` pos | pop condition | jump when [`isTruthy`](../internal/vm/vm.go) is false |
| `OpJumpNotTruthyCoerce` | `uint16` pos | pop condition | jump when [`coerceObjToNativeBool`](../internal/vm/vm.go) is false |
| `OpJumpTruthyCoerce` | `uint16` pos | pop condition | jump when coerce is true |
| `OpSetGlobal` | `uint16` index | pop value | store in `globals[index]` as a cell |
| `OpGetGlobal` | `uint16` index | push unwrapped global | |
| `OpGetGlobalCell` | `uint16` index | push the global cell | create the cell if needed |
| `OpSetLocal` | `uint8` index | pop value | store at `basePointer+index` as a cell |
| `OpGetLocal` | `uint8` index | push unwrapped local | |
| `OpGetLocalCell` | `uint8` index | push the local cell | |
| `OpSetFree` | `uint8` index | pop value | store in `closure.Free[index]` as a cell |
| `OpGetFree` | `uint8` index | push unwrapped free value | |
| `OpGetFreeCell` | `uint8` index | push the free cell | |
| `OpGetBuiltin` | `uint8` index | push `object.Builtins[index]` | |
| `OpArray` | `uint16` n | pop n elements, push array | |
| `OpHash` | `uint16` n | pop n key/value slots, push hash | n is twice the pair count |
| `OpIndex` | | pop index, pop left, push element or `Null` | |
| `OpClosure` | `uint16` const, `uint8` nfree | pop nfree cells, push closure | |
| `OpCurrentClosure` | | push current frame's closure | named recursion |
| `OpCall` | `uint8` nargs | call TOS callee with nargs values under it | see [calls](#calls-and-closures) |
| `OpReturnValue` | | pop result, restore caller stack, push result | pop frame |
| `OpReturn` | | restore caller stack, push `Null` | pop frame |
| `OpMakeEnv` | `uint16` n | pop n name/cell/const triples, push `Env` | |
| `OpMember` | | pop name, pop object, push member | `env` or host object; error if an `env` name is private |
| `OpSetMember` | | pop value, name, env, push value | assignment is for `env` values; error on private or const members, or on a host object |
| `OpImport` | `uint16` page | | run the page with a fresh globals slice and that page's constant pool |
| `OpGetExport` | `uint16` name | push exported value | uses the last import |
| `OpGetExtern` | `uint16` index | push host value | `unresolved extern <name>` if the host did not provide it |
| `OpGetModule` | `uint16` name | push module env | `unresolved module <name>` if the host omitted it |

`<` and `<=` are compiled as swapped operands plus `OpGreater` / `OpGreaterEqual`. `&&` and `||` are compiled as coerce-jumps. The VM implements `OpAnd` and `OpOr` when those bytes appear.

## Worked stack traces

### `1 + 2`

Bytecode: `OpConstant 0`, `OpConstant 1`, `OpAdd`, `OpPop`. Constants: `1`, `2`.

```mermaid
flowchart LR
  subgraph a["start"]
    direction TB
    a0["sp=0 empty"]
  end
  subgraph b["OpConstant 0"]
    direction TB
    b1["1"]
  end
  subgraph c["OpConstant 1"]
    direction TB
    c2["2"]
    c1["1"]
  end
  subgraph d["OpAdd"]
    direction TB
    d1["3"]
  end
  subgraph e["OpPop"]
    direction TB
    e0["empty, last popped = 3"]
  end
  a --> b --> c --> d --> e
```

### `OpArray 3` for `[1, 2, 3]`

```mermaid
flowchart LR
  subgraph before["before"]
    direction TB
    b3["3"]
    b2["2"]
    b1["1"]
  end
  subgraph after["after"]
    direction TB
    a1["[1, 2, 3]"]
  end
  before --> after
```

### `OpHash 4` for `{1: 2, 3: 4}`

The compiler emits keys in sorted order. The VM reads pairs from the stack slice `[start, end)`.

```mermaid
flowchart LR
  subgraph before["before"]
    direction TB
    b4["4"]
    b3["3"]
    b2["2"]
    b1["1"]
  end
  subgraph after["after"]
    direction TB
    a1["{1: 2, 3: 4}"]
  end
  before --> after
```

### `OpIndex`

```mermaid
flowchart LR
  subgraph before["before"]
    direction TB
    b2["index 1"]
    b1["[1, 2, 3]"]
  end
  subgraph after["after"]
    direction TB
    a1["2"]
  end
  before --> after
```

An array or bytes index below 0 or past the last element pushes `Null`. A bytes index returns the byte as an integer. A missing hash key also pushes `Null`.

### `OpClosure` with one free variable

The outer function loads the captured local as a cell, then builds the inner closure.

```mermaid
flowchart LR
  subgraph before["before OpClosure"]
    direction TB
    b1["Cell for n"]
  end
  subgraph after["after"]
    direction TB
    a1["Closure Free=[Cell for n]"]
  end
  before --> after
```

## Arithmetic, comparison, and logic

`executeBinaryOperation` pops right, then left.

| Left and right | `+` | `-` `*` `/` `%` |
|----------------|-----|-----------------|
| integer, integer | integer result | integer result. `/` truncates. `/` or `%` by 0 returns an error |
| any mix of integer and float | float result | float result. `/` or `%` by `0` or `0.0` returns an error. `%` uses `math.Mod` |
| string, string | concatenation | error: `unknown String operator` |
| other pairs | error: `unsupported types for binary operation` | same |

Unary minus accepts integers and floats. Any other type returns `unsupported type for negation`.

Comparisons pop right, then left. Integer pairs compare as integers. Mixed numbers compare as floats. `==` and `!=` on two strings compare `Inspect()` text. Other `==` / `!=` pairs, such as booleans and `null`, use Go pointer equality, so the `True`, `False`, and `Null` singletons compare by identity. `>` and `>=` on strings and other objects return `unknown operator`.

`OpBang` pushes `False` for `True`, `True` for `False` and `Null`, and `False` for every other value. `!0` is therefore `false`, and `!!5` is `true`.

Postfix `++` / `--` pops an integer or float, mutates that object, writes the new value back to the binding that the preceding get instruction loaded, and pushes the old value. The write-back looks at the bytes immediately before the postfix opcode:

| Preceding instruction | Binding updated |
|-----------------------|-----------------|
| `OpGetGlobal` | global slot |
| `OpGetLocal` | local slot |
| `OpGetFree` | free slot |

Any other predecessor returns `invalid left-hand side expression in postfix operation`. A string, boolean, or other object operand returns `invalid left-hand side expression in postfix operation: TYPE`.

## Jumps, conditionals, and loops

`if` uses `OpJumpNotTruthy`. `&&` / `||` use the coerce jumps so `0`, `0.0`, `""`, `[]`, and `{}` count as false.

| Predicate | False values | True values | Used by |
|-----------|--------------|-------------|---------|
| `isTruthy` | `false`, `null` | every other object, including `0`, `""`, `[]` | `OpJumpNotTruthy` (`if`, `for` conditions) |
| `coerceObjToNativeBool` | `false`, `null`, `0`, `0.0`, `""`, empty array, empty hash | everything else | `&&`, `||`, `OpAnd`, `OpOr` |

`coerceObjToNativeBool` unwraps a `ReturnValue` before the type switch. Functions, builtins, and closures are truthy under coerce.

`if (true) { 10 }` leaves `10` on the stack. An `if` whose condition is false and whose `else` branch is absent leaves `Null`.

`for`, `break`, and `continue` compile to jump opcodes. `continue` targets the post clause. `break` targets the instruction after the loop. The compiler rejects `break` and `continue` outside a loop, including inside a nested function.

```mermaid
flowchart TD
  init["init: OpSetLocal / assignment"] --> cond["condition"]
  cond --> jnt["OpJumpNotTruthy afterLoop"]
  jnt -->|truthy| body["body"]
  jnt -->|falsey| after["after loop"]
  body --> cont["continue target: post clause"]
  cont --> back["OpJump condition"]
  back --> cond
  body -->|break| after
```

## Globals, locals, and cells

Top-level `let` and `const` compile to `OpSetGlobal` / `OpGetGlobal`. Function parameters, function `let` bindings, and block `let` bindings inside `if` / `for` compile to local opcodes. `const` is enforced by the compiler; the VM stores const values with the same set opcodes as `let`.

Bindings that closures can share are stored in [`Cell`](../internal/object/cell.go) boxes.

```mermaid
flowchart LR
  get["OpGetGlobal / OpGetLocal / OpGetFree"] --> unwrap["unwrapCell"]
  unwrap --> value["plain value on the stack"]
  set["OpSetGlobal / OpSetLocal / OpSetFree"] --> box["setCellValue"]
  box --> cell["Cell.Value updated in place"]
  capture["OpGetLocalCell / OpGetGlobalCell / OpGetFreeCell"] --> cell2["Cell pointer on the stack"]
  cell2 --> closure["OpClosure stores the cell in Free"]
```

| Helper | Behavior |
|--------|----------|
| `unwrapCell` | If the slot holds a `Cell`, return `Cell.Value`; otherwise return the object |
| `wrapCell` | Return an existing cell, or allocate `Cell{Value: obj}` |
| `setCellValue` | Write through an existing cell, or replace the slot with a new cell |
| `ensureCell` | Guarantee the slot holds a cell and return that cell |

`OpCall` wraps each argument in a cell before the callee runs, so a nested function can capture a parameter and later assignment remains visible.

Main-frame locals occupy `stack[0 .. NumLocals)`. A top-level `for (let x = 1; ...)` therefore starts with `sp = 1`.

## Calls and closures

`OpCall n` reads the callee from `stack[sp-1-n]`. Arguments sit above the callee.

```mermaid
sequenceDiagram
  participant Caller as Caller frame
  participant VM as VM
  participant Stack as Stack
  participant Callee as Callee frame

  Caller->>VM: OpCall n
  VM->>Stack: callee = stack[sp-1-n]
  alt Closure
    VM->>VM: check NumParameters == n
    VM->>Callee: install frame, basePointer = sp-n
    VM->>Stack: wrap args as cells, sp = basePointer+NumLocals
    Callee->>VM: OpReturnValue or OpReturn
    VM->>Stack: sp = basePointer-1, push result
    VM->>Caller: resume caller ip
  else Builtin
    VM->>VM: builtin.Fn(args)
    VM->>Stack: pop args and callee, push result or Null
  else other
    VM-->>Caller: error calling non-function and non-builtin
  end
```

Closure call layout for `sum(1, 2)` where `sum` has two parameters and one extra local `c`:

```mermaid
flowchart TB
  subgraph before["Before OpCall 2"]
    direction TB
    b3["2"]
    b2["1"]
    b1["Closure sum"]
    b0["... caller operands ..."]
  end
  subgraph during["During sum"]
    direction TB
    d3["local 2: c"]
    d2["local 1: Cell 2"]
    d1["local 0: Cell 1"]
    d0["... caller operands ..."]
  end
  subgraph after["After OpReturnValue"]
    direction TB
    a1["result"]
    a0["... caller operands ..."]
  end
  before --> during --> after
```

`basePointer` for the callee is the index of argument 0, which overwrites the callee slot. After return, `sp` becomes `basePointer - 1`, then the result is pushed, so the caller sees the return value where the callee used to sit.

A wrong argument count returns `wrong number of arguments. Expected: N. Got: M`.

A named function such as `let countDown = func(x) { countDown(x - 1); }` compiles the recursive name as `OpCurrentClosure`, which pushes the running closure.

Free variables are captured when `OpClosure` runs. Nested functions capture cells, so this counter works:

```boq
let makeCounter = func() {
  let n = 0;
  return func() { n = n + 1; n; };
};
```

The inner assignment is `OpSetFree`. The outer `n` and the inner free slot share one cell.

Builtin calls run in the current frame. `callBuiltin` slices the arguments, invokes the Go function, pops the arguments and the builtin, and pushes the result. A Go `nil` result becomes `Null`. `print` returns `nil`, so `print(...)` evaluates to `null`.

Host functions loaded with `OpGetExtern` are called the same way. The public `boq` package converts arguments to the Go signature before the host function runs. A missing host symbol fails `Run` with `unresolved extern <name>`.

`OpGetModule` looks up the name in the VM module table and pushes that `env`. `fs.read(...)` is then ordinary member access and a host-function call. A loaded `.boqc` file whose host omitted a required module fails `Run` with `unresolved module <name>`. Imported pages keep their own globals, so they bind `fs` only when that page itself runs `use("fs")`.

## Builtins

`OpGetBuiltin` indexes [`object.Builtins`](../internal/object/builtin.go). Builtin and host-function errors are `*object.Error` values. The VM stops `Run` with that message, matching the evaluator.

| Index | Name | Arguments | Result |
|-------|------|-----------|--------|
| 0 | `len` | array, string, or bytes | integer length, or `Error` |
| 1 | `print` | any number of values | prints each `Inspect()` line; VM pushes `Null` |
| 2 | `first` | array | first element, `Null` if empty, or `Error` |
| 3 | `last` | array | last element, `Null` if empty, or `Error` |
| 4 | `rest` | array | new array without the first element, `Null` if empty, or `Error` |
| 5 | `push` | array, value | new array with the value appended, or `Error` |
| 6 | `pop` | array | new array without the last element, `Null` if empty, or `Error` |
| 7 | `split` | string, string | array of strings, or `Error` |
| 8 | `join` | array of strings, string | joined string, or `Error` |
| 9 | `bytes` | none, string, bytes, or array of integers | `Bytes`, or `Error` |
| 10 | `string` | bytes or string | `String`, or `Error` |

`push` and `pop` allocate a new array. The original array stays unchanged.

## Errors and halting

`Run` returns a Go `error` for VM failures. [`cmd/boqc`](../cmd/boqc/main.go) prints `vm error: ...` and exits 1. The REPL prints `Executing bytecode failed:` and continues.

Successful `Run` returns `nil` when the current frame's instruction stream is exhausted. Expression statements have already executed `OpPop`, so `LastPoppedStackElement` holds the last discarded value.

| Condition | `Run` result |
|-----------|----------------|
| `sp >= StackSize` on `push` | `stack overflow` |
| integer or float `/` by zero | `division by zero` |
| integer or float `%` by zero | `modulo by zero` |
| mixed or unsupported binary types | `unsupported types for binary operation: LEFT RIGHT` |
| string operator besides `+` | `unknown String operator N` |
| `>` or `>=` on strings and other objects | `unknown operator: N (LEFT RIGHT)` |
| unary minus on a string, boolean, or other object | `unsupported type for negation: TYPE` |
| postfix on a string, boolean, or other object | `invalid left-hand side expression in postfix operation: TYPE` |
| postfix after an instruction besides `OpGetGlobal`, `OpGetLocal`, or `OpGetFree` | `invalid left-hand side expression in postfix operation` |
| hash key outside integer, boolean, and string | `unusable as a hash key: TYPE` |
| index on a value besides array+integer, bytes+integer, or hash | `index operator not supported: TYPE` |
| `OpCall` of a callee besides a closure, builtin, or host function | `calling non-function and non-builtin` |
| builtin or host function returns `Error` | that error message |
| closure arity mismatch | `wrong number of arguments. Expected: N. Got: M` |
| `OpClosure` constant of another type | `not a function: ...` |

Array, bytes, and hash misses push `Null` and continue. Builtin and host-function `Error` values stop `Run`.

Some paths panic on the host. A top-level `return 1;` compiles to `OpReturnValue`, pops the main frame, sets `sp` to `-1`, and panics on the following push. `pop` on an empty stack, a constant index past the pool, and a frame index past `MaxFrames` also panic. Compiler output for ordinary programs stays inside those bounds.

## Source map

| Topic | Location |
|-------|----------|
| VM struct, `New`, `Run`, opcode handlers | [`internal/vm/vm.go`](../internal/vm/vm.go) |
| Frame, `ip`, `basePointer` | [`internal/vm/frame.go`](../internal/vm/frame.go) |
| VM behavior tests | [`internal/vm/vm_test.go`](../internal/vm/vm_test.go), [`internal/vm/modules_test.go`](../internal/vm/modules_test.go) |
| Language corpus and example runs | [`internal/langtest/`](../internal/langtest/corpus_test.go) |
| CLI subprocess tests | [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go) |
| Scripted REPL session | [`internal/repl/repl_test.go`](../internal/repl/repl_test.go) |
| Opcode numbers and operand widths | [`internal/code/code.go`](../internal/code/code.go), [compiler+bytecode.md](compiler+bytecode.md#opcodes) |
| Bytecode container, save/load | [`internal/compiler/bytecode.go`](../internal/compiler/bytecode.go) |
| Instruction emission | [`internal/compiler/compiler.go`](../internal/compiler/compiler.go) |
| Object types | [`internal/object/`](../internal/object/) |
| File and bytecode driver | [`cmd/boqc/main.go`](../cmd/boqc/main.go) |
| REPL globals and last-value print | [`internal/repl/repl.go`](../internal/repl/repl.go) |
| Compile pipeline used by the driver | [`internal/origin/`](../internal/origin/) |
| Sibling docs | [compiler+bytecode.md](compiler+bytecode.md), [lexing+parsing.md](lexing+parsing.md), [grammar.md](grammar.md), [evauator.md](evauator.md), [readme.md](readme.md) |
