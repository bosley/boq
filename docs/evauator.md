# Evaluator

The tree-walking evaluator turns a Boq AST into runtime values. It lives in [`internal/evaluator`](../internal/evaluator/evaluator.go) and shares the object model in [`internal/object`](../internal/object/object.go).

`boqc` runs programs on the bytecode VM. The evaluator is a second, complete engine: tests call `evaluator.Eval`, and [`cmd/benchmark`](../cmd/benchmark/main.go) can select it with `-engine eval`. Import tests call `evaluator.EvalWithDir` so paths resolve next to the fixture files.

## Contents

- [Role in the pipeline](#role-in-the-pipeline)
- [Eval loop](#eval-loop)
- [Object model](#object-model)
- [Environments and bindings](#environments-and-bindings)
- [Statements](#statements)
- [Expressions](#expressions)
- [Functions and closures](#functions-and-closures)
- [Truthiness](#truthiness)
- [Operators](#operators)
- [Arrays, hashes, and indexing](#arrays-hashes-and-indexing)
- [Control signals and errors](#control-signals-and-errors)
- [Builtins](#builtins)
- [Compiler and VM](#compiler-and-vm)
- [Code map](#code-map)

## Role in the pipeline

Source becomes tokens, then an AST, then either evaluator objects or VM bytecode. Parsing is covered in [lexing+parsing.md](lexing+parsing.md) and [grammar.md](grammar.md). Bytecode generation is covered in [compiler+bytecode.md](compiler+bytecode.md). Stack execution is covered in [virtual-machine.md](virtual-machine.md). Language overview lives in [readme.md](readme.md).

```mermaid
flowchart LR
  src[".boq source"] --> lex["lexer"]
  lex --> parse["parser"]
  parse --> ast["AST RootNode"]
  ast --> eval["evaluator.Eval"]
  ast --> comp["compiler.Compile"]
  eval --> obj["object.Object"]
  comp --> bc["Bytecode"]
  bc --> vm["vm.Run"]
  vm --> obj
```

| Path | Entry | Who uses it now |
|------|--------|-----------------|
| Tree walk | [`evaluator.Eval`](../internal/evaluator/evaluator.go) | [`internal/evaluator/evaluator_test.go`](../internal/evaluator/evaluator_test.go), [`cmd/benchmark`](../cmd/benchmark/main.go) with `-engine eval` |
| Bytecode VM | [`compiler.Compile`](../internal/compiler/compiler.go) then [`vm.Run`](../internal/vm/vm.go) | [`cmd/boqc`](../cmd/boqc/main.go), REPL [`internal/repl/repl.go`](../internal/repl/repl.go) |

The REPL package still has an `evaluate` helper that calls `evaluator.Eval`. `Start` compiles each line and runs it on the VM.

Both engines produce values that implement [`object.Object`](../internal/object/object.go). The evaluator stores names in [`object.Environment`](../internal/object/environment.go). The VM stores names in globals, locals, and closure cells.

## Eval loop

`Eval` is a recursive type switch on `ast.Node`. Each case evaluates children, then builds or looks up an `object.Object`. Errors, returns, `break`, and `continue` travel back as objects.

```mermaid
flowchart TD
  start["Eval(node, env)"] --> sw{"node type"}
  sw --> stmt["statement handler"]
  sw --> expr["expression handler"]
  stmt --> child["Eval children"]
  expr --> child
  child --> err{"Error object?"}
  err -->|yes| bubble["return Error"]
  err -->|no| val["return Object"]
```

Callers start at the root:

```go
env := object.NewEnvironment()
result := evaluator.Eval(program, env)
```

[`evalRootNode`](../internal/evaluator/evaluator.go) walks `RootNode.Statements` in order and keeps the last result. A `ReturnValue` unwraps to its inner value. An `Error` stops the walk. `break` or `continue` at the root become errors.

[`evalBlockStmt`](../internal/evaluator/evaluator.go) does the same inside `{ ... }`, and also stops on `ReturnValue`, `Error`, `Break`, or `Continue` so those signals can leave nested `if` bodies.

Singletons in the evaluator package:

| Name | Object |
|------|--------|
| `True` | `&object.Boolean{Value: true}` |
| `False` | `&object.Boolean{Value: false}` |
| `Null` | `&object.Null{}` |
| `Break` | `&object.Break{}` |
| `Continue` | `&object.Continue{}` |

Boolean literals, comparisons, `&&`, `||`, and `!` reuse `True` and `False`. The VM keeps its own `True`, `False`, and `Null` pointers in [`internal/vm/vm.go`](../internal/vm/vm.go).

`Eval` returns Go `nil` for `let` and `const`, for an empty program, and for a node type outside the switch.

## Object model

Every runtime value implements:

```go
type Object interface {
    Type() ObjectType
    Inspect() string
}
```

`Type()` returns a string tag such as `"INTEGER"`. `Inspect()` returns the printable form used by `print` and the REPL.

```mermaid
flowchart TB
  astNode["AST node"] --> Eval
  Eval --> Object
  Object --> Integer
  Object --> Float
  Object --> Boolean
  Object --> Null
  Object --> String
  Object --> Bytes
  Object --> Array
  Object --> Hash
  Object --> Env
  Object --> HostObject
  Object --> Function
  Object --> Builtin
  Object --> Error
  Object --> ReturnValue
  Object --> Break
  Object --> Continue
  Object --> CompiledFunction
  Object --> Closure
  Object --> Cell
```

### Types the evaluator produces

| Type tag | Go type | Holds | `Inspect()` | Source |
|----------|---------|--------|-------------|--------|
| `INTEGER` | [`Integer`](../internal/object/integer.go) | `int64` | decimal digits | integer literal, integer math |
| `FLOAT` | [`Float`](../internal/object/float.go) | `float64` | decimal, with `.0` on whole numbers | float literal, mixed math |
| `BOOLEAN` | [`Boolean`](../internal/object/boolean.go) | `bool` | `true` / `false` | boolean literal, comparisons |
| `NULL` | [`Null`](../internal/object/null.go) | empty | `null` | missing `else`, empty index, finished `for` |
| `STRING` | [`String`](../internal/object/string.go) | Go string | raw text, no quotes | string literal, concat |
| `ARRAY` | [`Array`](../internal/object/array.go) | `[]Object` | `[1, 2, 3]` | array literal |
| `HASH` | [`Hash`](../internal/object/hash.go) | `map[HashKey]HashPair` | `{k: v, ...}` | hash literal |
| `FUNCTION` | [`Function`](../internal/object/function.go) | params, AST body, defining env | function text from params and body | `func` literal |
| `BUILTIN` | [`Builtin`](../internal/object/builtin.go) | Go function | `builtin function` | builtin name lookup |
| `ERROR` | [`Error`](../internal/object/error.go) | message | `Error: ...` | failed evaluation |
| `RETURN_VALUE` | [`ReturnValue`](../internal/object/return_value.go) | wrapped value | inner `Inspect()` | `return` |
| `BREAK` | [`Break`](../internal/object/break.go) | empty | `break` | `break` |
| `CONTINUE` | [`Continue`](../internal/object/continue.go) | empty | `continue` | `continue` |
| `ENV` | [`Env`](../internal/object/env.go) | exported members | `env{name: value, ...}` | `env({ ... })` |

### Types the VM produces

These types belong to the VM path. They live in the same package so constants and the VM stack can share `Object`.

| Type tag | Go type | Role on the VM path |
|----------|---------|---------------------|
| `COMPILED_FUNCTION_OBJ` | [`CompiledFunction`](../internal/object/compiled_function.go) | bytecode, local count, parameter count |
| `CLOSURE` | [`Closure`](../internal/object/closure.go) | compiled function plus free variables |
| `CELL` | [`Cell`](../internal/object/cell.go) | heap box so closures see later assignment |

`Cell.Type()` and `Cell.Inspect()` forward to the boxed value.

### Hash keys

[`Hashable`](../internal/object/hash.go) is implemented by `Integer`, `Boolean`, and `String`.

| Key type | `HashKey.Value` |
|----------|-----------------|
| `BOOLEAN` | `1` for true, `0` for false |
| `INTEGER` | `uint64` of the integer |
| `STRING` | 64-bit FNV-1a of the bytes |

`Float`, `Array`, `Hash`, `Function`, and `Null` are unusable as hash keys. The evaluator reports `Unusable as a hash key: TYPE`.

`Hash.Inspect()` walks a Go map, so pair order can change between prints. AST [`HashLiteral.String()`](../ast/hash_literal.go) sorts pairs.

`gob` registration in [`object.go`](../internal/object/object.go) covers the serialized types used when bytecode is saved. `Builtin` and `Cell` stay out of that list.

## Environments and bindings

An [`Environment`](../internal/object/environment.go) is a name map, a const-flag map, and an optional outer pointer.

```mermaid
flowchart BT
  body["if / for body env"] --> loopOrCaller["loop env or caller env"]
  loopOrCaller --> fn["function env"]
  fn --> def["defining env captured by Function.Env"]
  def --> global["global env"]
```

| Method | Behavior |
|--------|----------|
| `Get(name)` | Look in this store, then walk `outer` |
| `Set(name, val)` | Write in this store only |
| `SetConst(name, val)` | Write in this store and mark the name const |
| `IsConst(name)` | If the name lives here, return this store's flag; otherwise ask `outer` |
| `Update(name, val)` | Overwrite the first store that already has the name |
| `NewEnvironment()` | Empty global env |
| `NewEnclosedEnvironment(outer)` | Fresh store whose `outer` is the given env |

`let` and `const` always `Set` / `SetConst` in the current environment. A nested `let x` shadows an outer `x`. Assignment uses `Update`, so `x = 2` inside a block can change an outer `let x`.

Identifier lookup in [`evalIdentifier`](../internal/evaluator/evaluator.go):

```mermaid
flowchart TD
  id["Identifier"] --> get["env.Get(name)"]
  get -->|found| val["bound Object"]
  get -->|missing| bi["builtinFunctions map"]
  bi -->|found| builtin["object.Builtin"]
  bi -->|missing| err["Error: Identifier not found"]
  val -->|extern marker| host["host table lookup"]
```

A `let print = 1` binding wins over the builtin, because the environment is searched first.

### Where new environments appear

| Site | Outer env | What lives there |
|------|-----------|------------------|
| Program start | none | top-level `let` / `const` |
| `if` consequence or alternative | caller env | bindings declared in that block |
| `for` loop | caller env | loop `let` initializer |
| `for` body, each iteration | loop env | bindings declared in the body |
| Function call | `fn.Env` from the literal | parameters, then body bindings |

Function parameters are stored with `Set`, so they are mutable `let` bindings.

Closures work because a [`Function`](../internal/object/function.go) keeps the environment that was current when the literal was evaluated. A later call extends that captured env.

```mermaid
sequenceDiagram
  participant Caller
  participant Eval
  participant Outer as defining env
  participant Inner as call env
  Caller->>Eval: newAdder(2)
  Eval->>Outer: Function.Env
  Eval->>Inner: enclose Outer, bind x = 2
  Eval->>Eval: evaluate func(y) { x + y }
  Eval-->>Caller: Function with Env = Inner
  Caller->>Eval: addTwo(2)
  Eval->>Inner: enclose Inner, bind y = 2
  Eval->>Inner: Get x walks to captured env
  Eval-->>Caller: Integer 4
```

The VM implements the same closure idea with [`Cell`](../internal/object/cell.go) boxes. See [virtual-machine.md](virtual-machine.md).

## Statements

| AST node | Evaluator result |
|----------|------------------|
| [`RootNode`](../ast/ast.go) | Last statement value, unwrapped `return`, or `Error` |
| [`ExpressionStatement`](../ast/expression_statement.go) | Value of the inner expression |
| [`LetStatement`](../ast/let_statement.go) | `nil` after `env.Set` |
| [`ConstStatement`](../ast/const_statement.go) | `nil` after `env.SetConst` |
| [`AssignStatement`](../ast/assign_statement.go) | Assigned value, or `Error` |
| [`ReturnStatement`](../ast/return_statement.go) | `ReturnValue` wrapping the evaluated expression |
| [`BlockStatement`](../ast/block_statement.go) | Last inner value, or a control / error object |
| [`ForStatement`](../ast/for_statement.go) | `Null` when the loop ends, or a bubbled `return` / `Error` |
| [`BreakStatement`](../ast/break_statement.go) | `Break` singleton |
| [`ContinueStatement`](../ast/continue_statement.go) | `Continue` singleton |
| [`ExportStatement`](../ast/export_statement.go) | Bind the name and record it as exported |
| [`ImportStatement`](../ast/import_statement.go) | Run each source file or library in an isolated environment and lift exports |
| [`UseStatement`](../ast/use_statement.go) | Bind each module name as a const env from [`Context.Modules`](../internal/evaluator/evaluator.go) |
| [`ExternStatement`](../ast/extern_statement.go) | Bind the name as const to an extern marker resolved from the host table |
| [`LibraryStatement`](../ast/meta_statement.go) / [`AppStatement`](../ast/meta_statement.go) / version / author | Record entry metadata on `lib.boq` or `app.boq` |
| [`MemberAssignStatement`](../ast/member_assign_statement.go) | Write a published `env` member |

### `let`, `const`, and assignment

```mermaid
sequenceDiagram
  participant Eval
  participant Env
  Eval->>Eval: Eval right-hand side
  alt let
    Eval->>Env: Set(name, value)
  else const
    Eval->>Env: SetConst(name, value)
  else assign
    Eval->>Env: Get(name)
    alt missing
      Eval-->>Eval: Identifier not found
    else const binding
      Eval-->>Eval: Cannot assign to const
    else mutable
      Eval->>Env: Update(name, value)
      Eval-->>Eval: return value
    end
  end
```

A second `let x = ...` in the same environment overwrites the store entry. `Set` writes the current map and leaves the const flag as it was, so a later `let` on a const name in the same scope can replace the value while `IsConst` still reports true.

Assignment requires an existing binding. `a = 2` with no `a` yields `Identifier not found: a`.

### `return`

`return expr;` evaluates `expr`, then wraps it in `ReturnValue`. Blocks and `for` bodies pass that wrapper upward. Function application and the root unwrap it.

A function body that ends with an expression returns that expression's value. A body that ends with `let` yields Go `nil`.

### `if` expressions

`if` is an [`IfExpression`](../ast/if_expression.go). The condition uses [`isTruthy`](#truthiness). The taken branch evaluates in a fresh enclosed environment, so `let` inside the branch stays inside the branch. A missing `else` yields `Null`.

```mermaid
flowchart TD
  cond["Eval condition"] --> t{"isTruthy?"}
  t -->|yes| cons["Eval consequence in enclosed env"]
  t -->|no| alt{"else present?"}
  alt -->|yes| els["Eval alternative in enclosed env"]
  alt -->|no| n["Null"]
```

### `for`

A [`ForStatement`](../ast/for_statement.go) is C-style: initializer, condition, post, body. The parser requires a `let` or assignment initializer. See [lexing+parsing.md](lexing+parsing.md).

```mermaid
flowchart TD
  start["new loop env"] --> init["Eval Init"]
  init --> cond["Eval Condition"]
  cond --> t{"isTruthy?"}
  t -->|no| done["Null"]
  t -->|yes| body["Eval Body in enclosed env"]
  body --> sig{"body result"}
  sig -->|Return or Error| up["return that object"]
  sig -->|Break| done
  sig -->|Continue or other| post["Eval Post in loop env"]
  post --> cond
```

`continue` leaves the body, then the evaluator still runs the post clause, matching the language rule in [readme.md](readme.md). `break` ends the loop with `Null`. A `let i` in the initializer lives in the loop env and is gone after the loop.

`break` or `continue` outside a loop is an error: `break outside of loop` or `continue outside of loop`. The same messages appear if those signals escape a function body.

## Expressions

| AST node | Result |
|----------|--------|
| [`IntegerLiteral`](../ast/integer_literal.go) | new `Integer` |
| [`FloatLiteral`](../ast/float_literal.go) | new `Float` |
| [`StringLiteral`](../ast/string_literal.go) | new `String` |
| [`Boolean`](../ast/boolean.go) | `True` or `False` singleton |
| [`Identifier`](../ast/identifier.go) | env value, builtin, or `Error` |
| [`PrefixExpression`](../ast/prefix_expression.go) | `!` or unary `-` |
| [`InfixExpression`](../ast/infix_expression.go) | arithmetic, compare, or logical |
| [`PostfixExpression`](../ast/postfix_expression.go) | old numeric value after `++` / `--` |
| [`IfExpression`](../ast/if_expression.go) | branch value or `Null` |
| [`FunctionLiteral`](../ast/function_literal.go) | `Function` capturing current env |
| [`CallExpression`](../ast/call_expression.go) | callee result |
| [`ArrayLiteral`](../ast/array_literal.go) | `Array` of evaluated elements |
| [`HashLiteral`](../ast/hash_literal.go) | `Hash` of evaluated pairs |
| [`IndexExpression`](../ast/index_expression.go) | element, `Null`, or `Error` |
| [`BlockStatement`](../ast/block_statement.go) | last value in the block |
| [`EnvLiteral`](../ast/env_literal.go) | `Env` of exported names from an enclosed environment |
| [`MemberExpression`](../ast/member_expression.go) | published member, or `Error` |

```mermaid
sequenceDiagram
  participant Eval
  participant Left
  participant Right
  Eval->>Left: Eval left operand
  Left-->>Eval: Object or Error
  Eval->>Right: Eval right operand
  Right-->>Eval: Object or Error
  Eval->>Eval: evalInfixExpr
```

`&&` and `||` skip the right operand when the left side already decides the result. See [Operators](#operators).

Argument lists and array elements use [`evalExprs`](../internal/evaluator/evaluator.go): left to right, stop at the first `Error`.

## Functions and closures

Evaluating a [`FunctionLiteral`](../ast/function_literal.go) builds an [`object.Function`](../internal/object/function.go):

- `Parameters`: AST identifiers
- `Body`: AST block, still unevaluated
- `Env`: the environment current at the literal

The body runs later, on call.

```mermaid
sequenceDiagram
  participant Eval
  participant Callee
  participant Args
  participant Fn as Function
  participant BodyEnv as call env
  Eval->>Callee: Eval function expression
  Eval->>Args: evalExprs arguments
  Eval->>Fn: applyFunction
  alt arity mismatch
    Fn-->>Eval: Wrong number of arguments
  else ok
    Fn->>BodyEnv: enclose fn.Env, Set params
    Eval->>Eval: Eval body
    Eval->>Eval: unwrap ReturnValue
  end
```

| Callee | Call behavior |
|--------|----------------|
| `Function` | Arity must match. New env encloses `fn.Env`. Parameters bind left to right. |
| `Builtin` | Go function runs. A Go `nil` result becomes `Null`. |
| `HostFunction` | Host Go function runs after Boq converts arguments to the declared signature. |
| anything else | `Not a function: TYPE` |

[`FunctionLiteral.Name`](../ast/function_literal.go) is filled by the parser for `let name = func...` and `const name = func...`. The compiler reads that field for recursive calls; see [compiler+bytecode.md](compiler+bytecode.md). Function calls in the evaluator resolve the callee by evaluating the function expression.

## Truthiness

The evaluator uses two tests.

### `isTruthy` for `if` and `for`

[`isTruthy`](../internal/evaluator/evaluator.go) matches the evaluator singletons by pointer:

| Value | `isTruthy` |
|-------|------------|
| `Null` singleton | false |
| `False` singleton | false |
| `True` singleton | true |
| every other object, including `0`, `0.0`, `""`, `[]`, `{}` | true |

`if (0) { 10 } else { 20 }` takes the `10` branch under this rule. Boolean literals and comparison results are those same singletons, so `if (false)` takes the alternative.

### `coerceObjToNativeBool` for `&&` and `||`

| Value | Coerced |
|-------|---------|
| `Boolean` | the bool |
| `String` | true when non-empty |
| `Null` | false |
| `Integer` | true when the value differs from `0` |
| `Float` | true when the value differs from `0` |
| `Array` | true when non-empty |
| `Hash` | true when non-empty |
| `Bytes` | true when non-empty |
| anything else | true |

`coerceObjToNativeBool` unwraps a `ReturnValue` first. `isTruthy` reads the object as given.

### `!` bang

| Operand | `!` result |
|---------|------------|
| `True` | `False` |
| `False` | `True` |
| `Null` | `True` |
| anything else | `False` |

`!0` is `false`, because bang treats every value besides the `False` and `Null` singletons as true.

The VM uses the same two-test split: `OpJumpNotTruthy` uses VM `isTruthy`, and `&&` / `||` jumps use coerce. VM `isTruthy` reads a `Boolean` value and a `Null` type. See [virtual-machine.md](virtual-machine.md).

## Operators

### Prefix

| Operator | Operand | Result |
|----------|---------|--------|
| `!` | any | boolean, per bang table |
| `-` | `Integer` | negated integer |
| `-` | `Float` | negated float |
| `-` | other | `Unknown operator: -TYPE` |

### Postfix

[`PostfixExpression`](../ast/postfix_expression.go) stores the identifier in `Token.Literal`. The evaluator looks that name up in the environment.

```mermaid
sequenceDiagram
  participant Eval
  participant Env
  Eval->>Env: Get(name)
  alt missing
    Eval-->>Eval: Token literal is unknown
  else Integer or Float
    alt const
      Eval-->>Eval: Cannot assign to const
    else mutable
      Eval->>Env: Update with value plus or minus 1
      Eval-->>Eval: return old object
    end
  else other type
    Eval-->>Eval: Invalid left-hand side
  end
```

`x++` yields the value from before the update, so `print(x++)` prints the old number. Integers step by `1`. Floats step by `1.0`.

### Infix dispatch

```mermaid
flowchart TD
  ops["left and right values"] --> ii{"both Integer?"}
  ii -->|yes| intops["integer math and compare"]
  ii -->|no| num{"both Integer or Float?"}
  num -->|yes| flops["promote to float"]
  num -->|no| str{"both String?"}
  str -->|yes| strops["concat or equality"]
  str -->|no| eq{"== or != ?"}
  eq -->|yes| ptr["Go pointer equality"]
  eq -->|no| logic{"&& or || ?"}
  logic -->|yes| infixLogic["evalInfixExpr logical cases"]
  logic -->|no| same{"same Type?"}
  same -->|no| mm["Type mismatch"]
  same -->|yes| unk["Unknown operator"]
```

`Eval` sends `&&` and `||` to [`evalLogicalExpr`](../internal/evaluator/evaluator.go) before this dispatch. The `&&` / `||` cases inside `evalInfixExpr` remain in the function as a second copy of the coerce rules.

### Integer infix

| Operator | Result |
|----------|--------|
| `+` `-` `*` | `Integer` |
| `/` | `Integer`, truncated toward zero; `0` divisor is `division by zero` |
| `%` | `Integer`; `0` divisor is `modulo by zero` |
| `<` `>` `<=` `>=` `==` `!=` | `True` or `False` |

`5 / 2` is `2`.

### Mixed and float infix

When both sides are numbers and at least one is `Float`, both convert with `float64`, then:

| Operator | Result |
|----------|--------|
| `+` `-` `*` `/` | `Float`; `/` by `0` is `division by zero` |
| `%` | `Float` via `math.Mod`; `%` by `0` is `modulo by zero` |
| `<` `>` `<=` `>=` `==` `!=` | `True` or `False` |

`5 / 2.0` is `2.5`. `1 == 1.0` is `true`.

### String infix

| Operator | Result |
|----------|--------|
| `+` | concatenated `String` |
| `==` `!=` | boolean by string content |
| other | `Unknown operator: STRING OP STRING` |

### Bytes infix

| Operator | Result |
|----------|--------|
| `+` | concatenated `Bytes` |
| `==` `!=` | boolean by byte content |
| other | `Unknown operator: BYTES OP BYTES` |

### Other equality

When the operands fall outside the number and string cases, `==` and `!=` use Go `==` on the interface values. Evaluator booleans and `Null` are singletons, so `true == true` and `null == null` succeed. Two separately built arrays compare by pointer, so `[1] == [1]` is `false`.

### Logical `&&` and `||`

Both operators always return `True` or `False`.

```mermaid
sequenceDiagram
  participant Eval
  participant Left
  participant Right
  Eval->>Left: Eval left
  alt left is Error
    Eval-->>Eval: return Error
  else && and left coerces false
    Eval-->>Eval: False
  else || and left coerces true
    Eval-->>Eval: True
  else
    Eval->>Right: Eval right
    Eval-->>Eval: boolean of coerced right
  end
```

`false && (x++)` leaves `x` unchanged. `true || (x++)` does the same. Tests in [`evaluator_test.go`](../internal/evaluator/evaluator_test.go) cover that short-circuit.

## Arrays, hashes, and indexing

Array literals evaluate each element and store the objects in order.

Hash literals evaluate each key, require `Hashable`, then evaluate the value.

```mermaid
flowchart TD
  idx["left[index]"] --> left["Eval left"]
  left --> ix["Eval index"]
  ix --> kind{"left type"}
  kind -->|Array and Integer index| arr["bounds check"]
  arr -->|in range| el["element"]
  arr -->|out of range or negative| n1["Null"]
  kind -->|Bytes and Integer index| byt["bounds check"]
  byt -->|in range| bv["byte as Integer"]
  byt -->|out of range or negative| n3["Null"]
  kind -->|Hash| hk{"index Hashable?"}
  hk -->|yes| pair{"key present?"}
  pair -->|yes| hv["pair value"]
  pair -->|no| n2["Null"]
  hk -->|no| e1["Unusable as a hash key"]
  kind -->|other| e2["Index operator not supported"]
```

| Expression | Result |
|------------|--------|
| `[1, 2, 3][1]` | `2` |
| `[1, 2, 3][9]` | `Null` |
| `[1, 2, 3][-1]` | `Null` |
| `{"a": 1}["a"]` | `1` |
| `{"a": 1}["b"]` | `Null` |
| `{1: 2}[1]` | `2` |
| `{true: 5}[true]` | `5` |
| `"hi"[0]` | `Index operator not supported: STRING` |
| `bytes("hi")[0]` | `104` |
| `[1][1.0]` | `Index operator not supported: ARRAY` |

## Control signals and errors

Errors are ordinary objects. Evaluation checks `isError` after sub-expressions and returns the same `Error` upward. The first `Error` stops the current walk and becomes the result of `Eval`.

```mermaid
sequenceDiagram
  participant Root as evalRootNode
  participant Stmt as statement
  participant Expr as expression
  Root->>Stmt: Eval
  Stmt->>Expr: Eval
  Expr-->>Stmt: Error
  Stmt-->>Root: Error
  Root-->>Root: stop and return Error
```

### Evaluator error messages

These messages include a 1-based `Line` from the AST token.

| Situation | Message pattern |
|-----------|-----------------|
| Unknown name | `Line N: Identifier not found: name` |
| Assign or postfix on const | `Line N: Cannot assign to const: name` |
| Postfix name missing | `Line N: Token literal name is unknown` |
| Postfix on non-number | `Line N: Invalid left-hand side expression in postfix operation` |
| Bad prefix | `Line N: Unknown operator: OPTYPE` |
| Mixed types for math | `Line N: Type mismatch: LEFT OP RIGHT` |
| Same type, unsupported op | `Line N: Unknown operator: LEFT OP RIGHT` |
| Divide by zero | `Line N: division by zero` |
| Modulo by zero | `Line N: modulo by zero` |
| Bad index target | `Line N: Index operator not supported: TYPE` |
| Bad hash key | `Line N: Unusable as a hash key: TYPE` |
| Call of non-function | `Line N: Not a function: TYPE` |
| Wrong arity | `Line N: Wrong number of arguments: expected E, got G` |
| `break` / `continue` outside loop | `break outside of loop` / `continue outside of loop` |

When both operands share a type and the operator is unsupported, [`evalInfixExpr`](../internal/evaluator/evaluator.go) also prints `LEFT OP RIGHT` to standard output with `fmt.Printf`, then returns the `Unknown operator` error.

Builtin failures use a separate `newError` in [`builtin.go`](../internal/object/builtin.go) and omit the `Line` prefix. See [Builtins](#builtins).

### Signal objects

| Object | Created by | Consumed by |
|--------|------------|-------------|
| `ReturnValue` | `return` | blocks, `for`, function apply, root unwrap |
| `Break` | `break` | innermost `for` |
| `Continue` | `continue` | innermost `for`, which then runs post |
| `Error` | failed eval | every caller that checks `isError` |

## Host externs

`extern name;` binds `name` as a constant extern marker. Identifier lookup resolves that marker through [`Context.Host`](../internal/evaluator/evaluator.go). A missing host symbol is `unresolved extern <name>`. Imported modules receive the same host table and must declare their own `extern`s. [`EvalWithHost`](../internal/evaluator/evaluator.go) is the entry that supplies the table.

`use("fs")` binds `fs` as a const env from [`Context.Modules`](../internal/evaluator/evaluator.go). A missing module is `unresolved module fs`. Imported files and libraries receive the same module table and still start with a fresh environment, so they write `use("fs")` themselves. [`EvalWithHostModules`](../internal/evaluator/evaluator.go) supplies both the host table and the module table. `import("fs")` when `fs` is a native module is an error that asks for `use("fs")`.

`import("math")` looks up `math` in the library directories given to the evaluator, evaluates that `lib.boq`, and lifts the library's exports. The evaluator loads library source. Bytecode caching stays on the VM and directory-build path.

## Builtins

Builtin implementations live in [`internal/object/builtin.go`](../internal/object/builtin.go) as `object.Builtins`. The evaluator copies them into [`builtinFunctions`](../internal/evaluator/builtins.go) by name. The compiler registers the same slice by index. The VM loads a builtin with `OpGetBuiltin`.

```mermaid
flowchart LR
  slice["object.Builtins"] --> evalmap["evaluator builtinFunctions"]
  slice --> compiler["compiler symbol table"]
  compiler --> vm["VM OpGetBuiltin"]
  evalmap --> evalCall["applyFunction Builtin"]
  vm --> vmCall["VM callBuiltin"]
```

| Name | Arity | Accepts | Result |
|------|-------|---------|--------|
| `len` | 1 | `Array`, `String`, or `Bytes` | `Integer` length |
| `print` | any | any values | prints each `Inspect()` plus newline; call result `Null` |
| `first` | 1 | `Array` | first element, or `Null` if empty |
| `last` | 1 | `Array` | last element, or `Null` if empty |
| `rest` | 1 | `Array` | new array without the first element, or `Null` if empty |
| `push` | 2 | `Array`, any value | new array with the value appended |
| `pop` | 1 | `Array` | new array without the last element, or `Null` if empty |
| `split` | 2 | `String`, `String` | `Array` of `String` pieces |
| `join` | 2 | `Array` of `String`, `String` | joined `String` |
| `bytes` | 0 or 1 | none, `String`, `Bytes`, or `Array` of integers 0-255 | `Bytes` |
| `string` | 1 | `Bytes` or `String` | `String` |

`push`, `pop`, and `rest` allocate a new array and leave the original array in place.

### Builtin errors

| Situation | Message |
|-----------|---------|
| Wrong arity | `Wrong number of arguments. Got: G, Expected: E` |
| `len` on other types | ``Argument to `len` not supported. Got: TYPE`` |
| `first` / `last` / `rest` / `push` / `pop` on non-array | ``Argument to `name` must be an Array. Got: TYPE`` |
| `split` first arg | ``First argument to `split` must be a String. Got: TYPE`` |
| `split` second arg | ``Second argument to `split` must be a String. Got: TYPE`` |
| `join` first arg | ``First argument to `join` must be an Array. Got: TYPE`` |
| `join` second arg | ``Second argument to `join` must be a String. Got: TYPE`` |
| `join` with a non-string element | `You can only join an array of all strings. Illegal type found: TYPE` |

`print` writes through `fmt.Fprintln` to [`object.Output`](../internal/object/builtin.go), which defaults to standard output. Tests replace `Output` to capture program text. A program that only uses `print` still produces `Null` as the evaluator result of that call.

## Compiler and VM

The two engines share objects and builtins, and they implement the same language surface with different runtime machinery.

```mermaid
flowchart TB
  ast["same AST"] --> evaleng["evaluator"]
  ast --> vmeng["compiler + VM"]
  evaleng --> env["Environment chains"]
  evaleng --> fn["object.Function with AST body"]
  vmeng --> slots["globals / locals / free slots"]
  vmeng --> cl["object.Closure with bytecode"]
  env --> shared["Integer Float Boolean Null String Array Hash Builtin Error"]
  cl --> shared
```

| Concern | Evaluator | Compiler + VM |
|---------|-----------|----------------|
| Function value | [`Function`](../internal/object/function.go) holding AST | [`CompiledFunction`](../internal/object/compiled_function.go) wrapped in [`Closure`](../internal/object/closure.go) |
| Bindings | [`Environment`](../internal/object/environment.go) maps | indexed slots; captured names boxed in [`Cell`](../internal/object/cell.go) |
| `if` / `for` tests | `isTruthy` | `OpJumpNotTruthy` |
| `&&` / `||` | `evalLogicalExpr` short-circuit | `OpJumpNotTruthyCoerce` / `OpJumpTruthyCoerce` |
| Errors | `object.Error` returned as a value | Go `error` from `vm.Run` |
| `break` / `continue` | `Break` / `Continue` objects | jump patching in [`compileForStatement`](../internal/compiler/compiler.go) |
| Current driver | tests and `-engine eval` benchmark | [`boqc`](../cmd/boqc/main.go) and the REPL |

Shared behavior includes integer division, float promotion, `math.Mod` for float `%`, out-of-range index as `Null`, hash key rules, postfix returning the old value, and the builtin table.

Details of opcodes, frames, and the fetch loop belong in [compiler+bytecode.md](compiler+bytecode.md) and [virtual-machine.md](virtual-machine.md).

[`todo.md`](../todo.md) still lists the choice of default engine as open work. The current `boqc` path is compiler plus VM.

## Code map

| Path | What to read |
|------|----------------|
| [`internal/evaluator/evaluator.go`](../internal/evaluator/evaluator.go) | `Eval` switch, operators, `if`, `for`, calls, errors |
| [`internal/evaluator/builtins.go`](../internal/evaluator/builtins.go) | name map from evaluator to `object.Builtins` |
| [`internal/evaluator/evaluator_test.go`](../internal/evaluator/evaluator_test.go) | expected values for expressions, scope, loops, builtins, recursion, first-class functions |
| [`internal/evaluator/modules_test.go`](../internal/evaluator/modules_test.go) | `env`, `export`, `import`, `use`, return-inside-env, illegal export, missing import |
| [`internal/evaluator/library_test.go`](../internal/evaluator/library_test.go) | `import("math")` evaluates a library given by path |
| [`internal/object/object_test.go`](../internal/object/object_test.go) | `Type` / `Inspect` for runtime values, `Cell`, `Break`, `Continue`, `Env`; environment const / `Update` / `Has` |
| [`internal/langtest/corpus_test.go`](../internal/langtest/corpus_test.go) | shared programs run on the evaluator and the VM |
| [`internal/object/object.go`](../internal/object/object.go) | `Object` interface and type tags |
| [`internal/object/environment.go`](../internal/object/environment.go) | scopes, const flags, `Update` |
| [`internal/object/builtin.go`](../internal/object/builtin.go) | builtin functions and `object.Builtins` |
| [`internal/object/function.go`](../internal/object/function.go) | tree-walk closure value |
| [`internal/object/hash.go`](../internal/object/hash.go) | `Hashable`, `HashKey`, `Hash` |
| [`internal/object/*.go`](../internal/object/) | one file per runtime type |
| [`ast/`](../ast/) | node structs the evaluator switches on |
| [`cmd/benchmark/main.go`](../cmd/benchmark/main.go) | `-engine eval` or `-engine vm` |
| [`internal/repl/repl.go`](../internal/repl/repl.go) | `evaluate` helper that calls `evaluator.Eval`; `Start` runs the VM |
| [`cmd/boqc/main.go`](../cmd/boqc/main.go) | file and REPL driver on the VM |
| [`docs/lexing+parsing.md`](lexing+parsing.md) | tokens and AST construction |
| [`docs/grammar.md`](grammar.md) | language grammar |
| [`docs/compiler+bytecode.md`](compiler+bytecode.md) | bytecode and compilation |
| [`docs/virtual-machine.md`](virtual-machine.md) | VM execution |
| [`docs/readme.md`](readme.md) | docs index |
