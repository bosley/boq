# Boq grammar

This document describes the Boq language as the current parser accepts it. Productions come from [`parser/parser.go`](../parser/parser.go), token shapes from [`token/token.go`](../token/token.go) and [`lexer/lexer.go`](../lexer/lexer.go), and examples from parser tests, evaluator tests, and [`examples/`](../examples/).

Scanning details (whitespace, comments, number and string reading) live in [lexing and parsing](lexing+parsing.md). After a tree exists, see [compiler and bytecode](compiler+bytecode.md), [evaluator](evauator.md), and [virtual machine](virtual-machine.md). The project overview is [docs/readme.md](readme.md) and the repository [README](../README.md).

## Contents

- [How a program is parsed](#how-a-program-is-parsed)
- [Tokens the grammar uses](#tokens-the-grammar-uses)
- [Program structure](#program-structure)
- [Statements](#statements)
- [Expressions](#expressions)
- [Operator precedence](#operator-precedence)
- [Literals, names, and collections](#literals-names-and-collections)
- [Calls, grouping, and blocks](#calls-grouping-and-blocks)
- [Functions](#functions)
- [Control flow](#control-flow)
- [Productions](#productions)
- [AST node types](#ast-node-types)
- [Example programs](#example-programs)
- [Parser limits](#parser-limits)

## How a program is parsed

The parser is a Pratt parser. Each statement starts at the current token. Expressions grow by prefix, then by infix operators whose precedence is higher than the caller’s floor. Scanning and AST construction are covered in [lexing and parsing](lexing+parsing.md).

```mermaid
flowchart TD
  src[Source text] --> lex[Lexer tokens]
  lex --> stmt{Current token}
  stmt -->|let| letS[LetStatement]
  stmt -->|const| constS[ConstStatement]
  stmt -->|return| retS[ReturnStatement]
  stmt -->|break| brS[BreakStatement]
  stmt -->|continue| contS[ContinueStatement]
  stmt -->|for| forS[ForStatement]
  stmt -->|export| expS[ExportStatement]
  stmt -->|import| impS[ImportStatement]
  stmt -->|use| useS[UseStatement]
  stmt -->|extern| extS[ExternStatement]
  stmt -->|library / app / version / author| metaS[MetaStatement]
  stmt -->|identifier followed by =| asgS[AssignStatement]
  stmt -->|anything else| exprS[ExpressionStatement]
  exprS --> expr[parseExpr]
  letS --> expr
  constS --> expr
  asgS --> expr
  retS --> expr
  forS --> expr
```

`Parse` in [`parser/parser.go`](../parser/parser.go) returns a [`RootNode`](../ast/ast.go) plus a list of numbered diagnostics. A non-empty error list still yields a partial tree. See [errors](errors.md).

## Tokens the grammar uses

The grammar consumes the token types below. How those tokens are scanned is in [lexing and parsing](lexing+parsing.md). Definitions live in [`token/token.go`](../token/token.go).

### Keywords

| Source | Token | Role in the grammar |
|--------|-------|---------------------|
| `func` | `FUNCTION` | Function literal prefix |
| `let` | `LET` | Mutable binding statement |
| `const` | `CONST` | Constant binding statement |
| `true` | `TRUE` | Boolean literal |
| `false` | `FALSE` | Boolean literal |
| `if` | `IF` | Conditional expression prefix |
| `else` | `ELSE` | Optional alternative of `if` |
| `return` | `RETURN` | Return statement |
| `for` | `FOR` | Loop statement |
| `break` | `BREAK` | Loop exit statement |
| `continue` | `CONTINUE` | Loop skip statement |
| `env` | `ENV` | Inline named-scope expression |
| `export` | `EXPORT` | Publish a binding from a file or `env` body |
| `import` | `IMPORT` | Load files and lift their exports |
| `use` | `USE` | Bind native module environments |
| `extern` | `EXTERN` | Declare a host-injected name |
| `library` | `LIBRARY` | Name a `lib.boq` entry |
| `app` | `APP` | Name an `app.boq` entry |
| `version` | `VERSION` | Record entry version metadata |
| `author` | `AUTHOR` | Record entry author metadata |

Any other letter-run is an `IDENTIFIER`. Names such as `print`, `null`, `while`, and `has_attribute?` are identifiers.

### Operators and delimiters

| Source | Token | Grammar role |
|--------|-------|--------------|
| `=` | `=` | Binding and assignment |
| `+` `-` `*` `/` `%` | arithmetic | Infix; `-` is also prefix |
| `++` `--` | postfix | Identifier increment and decrement |
| `!` | `!` | Prefix |
| `==` `!=` `<` `>` `<=` `>=` | comparison | Infix |
| `&&` `\|\|` | logical | Infix |
| `(` `)` | delimiters | Grouping, calls, `if` / `for` / `func` headers |
| `{` `}` | delimiters | Blocks and hash literals |
| `[` `]` | delimiters | Arrays and index expressions |
| `.` | delimiter | Member access on an `env` namespace or host object |
| `,` | `,` | Separators |
| `:` | `:` | Hash pair separator |
| `;` | `;` | Optional statement terminator; required after a `for` initializer and condition |

A lone `&` or `|` is `ILLEGAL`. See [`lexer.TestIllegalAmpersandAndPipe`](../lexer/lexer_test.go).

### Identifier and literal shapes

| Kind | Shape accepted by the lexer | Examples from tests and fixtures |
|------|-----------------------------|----------------------------------|
| Identifier | One or more of `a-z`, `A-Z`, `_`, `?` | `foobar`, `snake_case_with_question_mark?`, `has_attribute?` |
| Integer | One or more digits | `5`, `10`, `007` |
| Float | Digits with a dot, or a leading dot plus digits | `3.14`, `0.5`, `.5` |
| String | Text between `"` and the next `"` or end of input | `"hello world"`, `"foo bar"` |
| Boolean | `true` or `false` | `true`, `false` |

An identifier uses letters, `_`, and `?`. The input `x1` is the identifier `x` followed by the integer `1`. The input `5.` is integer `5` followed by `PERIOD` `.`. The input `1e2` is integer `1`, identifier `e`, then integer `2`.

## Program structure

A program is a sequence of statements. The empty program is valid. Newlines are whitespace, so these two inputs parse as the same two statements:

```boq
let x = 1
x = 2
```

```boq
let x = 1; x = 2
```

A trailing semicolon on a statement is optional. Two adjacent expressions on one line become two statements: `1 + 2 3 + 4` parses as `(1 + 2)` then `(3 + 4)`. A lone `;` is a parse error.

```mermaid
flowchart TD
  Root[RootNode] --> S1[Statement]
  Root --> S2[Statement]
  Root --> Sn[Statement ...]
  S1 --> Let[LetStatement]
  Let --> Name[Identifier greeting]
  Let --> Val[StringLiteral hello]
```

Source of that tree, from the [README](../README.md):

```boq
let greeting = "hello";
```

## Statements

Statements occupy program and block positions. Expressions produce values and appear on the right-hand side of bindings, inside calls, and as expression statements.

| Form | Kind | AST node | Semicolon |
|------|------|----------|-----------|
| `let name = expr` | Statement | [`LetStatement`](../ast/let_statement.go) | Optional |
| `const name = expr` | Statement | [`ConstStatement`](../ast/const_statement.go) | Optional |
| `name = expr` | Statement | [`AssignStatement`](../ast/assign_statement.go) | Optional |
| `return expr` | Statement | [`ReturnStatement`](../ast/return_statement.go) | Optional |
| `break` | Statement | [`BreakStatement`](../ast/break_statement.go) | Optional |
| `continue` | Statement | [`ContinueStatement`](../ast/continue_statement.go) | Optional |
| `for (init; cond; post) { ... }` | Statement | [`ForStatement`](../ast/for_statement.go) | Header semicolons required |
| `export name = expr` / `export const name = expr` | Statement | [`ExportStatement`](../ast/export_statement.go) | Optional |
| `import("a.boq")` / `import("math")` | Statement | [`ImportStatement`](../ast/import_statement.go) | Optional |
| `use("fs")` / `use("fs", "demo")` | Statement | [`UseStatement`](../ast/use_statement.go) | Optional |
| `extern name` | Statement | [`ExternStatement`](../ast/extern_statement.go) | Optional |
| `library "math"` | Statement | [`LibraryStatement`](../ast/meta_statement.go) | Optional |
| `app "demo"` | Statement | [`AppStatement`](../ast/meta_statement.go) | Optional |
| `version "0.1.0"` | Statement | [`VersionStatement`](../ast/meta_statement.go) | Optional |
| `author "Boq"` | Statement | [`AuthorStatement`](../ast/meta_statement.go) | Optional |
| `expr.name = value` | Statement | [`MemberAssignStatement`](../ast/member_assign_statement.go) | Optional |
| any expression | Statement | [`ExpressionStatement`](../ast/expression_statement.go) | Optional |
| `if (cond) { ... }` | Expression | [`IfExpression`](../ast/if_expression.go) | As part of a surrounding statement |
| `func(...) { ... }` | Expression | [`FunctionLiteral`](../ast/function_literal.go) | As part of a surrounding statement |

Assignment is recognized only when the current token is an identifier and the next token is `=`. `x == 2` is an expression statement. `arr[0] = 1` is a parse error.

`return` always takes an expression. `return;` and `return` at end of input are parse errors.

When a `let` or `const` value is a function literal, the parser copies the binding name onto [`FunctionLiteral.Name`](../ast/function_literal.go). Assignment leaves the name empty:

```boq
let add = func() {};
add = func() {};
```

The first literal is named `add`. The second is anonymous. See [`TestFunctionLiteralWithName`](../parser/parser_test.go).

### Bindings

```boq
let x = 5;
let y = true;
let foobar = y;
const cantChangeMe = "neat";
```

These cases come from [`TestLetStatements`](../parser/parser_test.go), [`TestConstStatements`](../parser/parser_test.go), and [`examples/program.boq`](../examples/program.boq). Both `let` and `const` require an identifier, `=`, and an initializer.

Reassignment uses a bare name:

```boq
let assigned = 1;
assigned = 2;
assigned = 1 + 2;
```

Whether a name may be reassigned is a later check; see [compiler and bytecode](compiler+bytecode.md) and [evaluator](evauator.md). The parser accepts `const x = 1; x = 2;`.

```mermaid
flowchart LR
  subgraph statementForms [Statement forms]
    L["let / const name = expr"]
    A["name = expr"]
    R["return expr"]
    B["break / continue"]
    F["for header + block"]
    E["expression"]
  end
```

## Expressions

An expression is a prefix form followed by zero or more infix operators. Prefix forms registered in [`parser.New`](../parser/parser.go):

| Prefix token | Parse function | AST node |
|--------------|----------------|----------|
| identifier | `parseIdentifier` | [`Identifier`](../ast/identifier.go) or [`PostfixExpression`](../ast/postfix_expression.go) |
| integer | `parseIntegerLiteral` | [`IntegerLiteral`](../ast/integer_literal.go) |
| float | `parseFloatLiteral` | [`FloatLiteral`](../ast/float_literal.go) |
| `!` or `-` | `parsePrefixExpression` | [`PrefixExpression`](../ast/prefix_expression.go) |
| `true` / `false` | `parseBoolean` | [`Boolean`](../ast/boolean.go) |
| `(` | `parseGroupedExpression` | inner expression, grouping discarded |
| `if` | `parseIfExpression` | [`IfExpression`](../ast/if_expression.go) |
| `func` | `parseFunctionLiteral` | [`FunctionLiteral`](../ast/function_literal.go) |
| `env` | `parseEnvLiteral` | [`EnvLiteral`](../ast/env_literal.go) |
| string | `parseStringLiteral` | [`StringLiteral`](../ast/string_literal.go) |
| `[` | `parseArrayLiteral` | [`ArrayLiteral`](../ast/array_literal.go) |
| `{` | `parseHashLiteral` | [`HashLiteral`](../ast/hash_literal.go) |

Infix forms:

| Infix token | Parse function | AST node |
|-------------|----------------|----------|
| `+` `-` `*` `/` `%` `==` `!=` `<` `>` `<=` `>=` `&&` `\|\|` | `parseInfixExpression` | [`InfixExpression`](../ast/infix_expression.go) |
| `(` | `parseCallExpression` | [`CallExpression`](../ast/call_expression.go) |
| `[` | `parseIndexExpr` | [`IndexExpression`](../ast/index_expression.go) |
| `.` | `parseMemberExpr` | [`MemberExpression`](../ast/member_expression.go) |

Postfix `++` and `--` attach only while parsing an identifier. If the peek token is `++` or `--`, [`parseIdentifier`](../parser/parser.go) consumes it and returns a [`PostfixExpression`](../ast/postfix_expression.go) whose token is the identifier.

```mermaid
flowchart TD
  expr["parseExpr(floor)"] --> prefix[Run prefix parse for current token]
  prefix --> left[left expression]
  left --> loop{"peek is ';' ?"}
  loop -->|yes| done[Return left]
  loop -->|no| prec{"floor < peek precedence?"}
  prec -->|no| done
  prec -->|yes| infix{"infix parse exists?"}
  infix -->|no| done
  infix -->|yes| apply[Consume operator and parse right side]
  apply --> left
```

Grouping parentheses disappear from the tree. `((1))` prints as `1`. `(1 + 2)` keeps the infix node because of the operator, and the AST printer adds its own parentheses: `(1 + 2)`.

## Operator precedence

Precedence constants and the operator table live at the top of [`parser/parser.go`](../parser/parser.go). Higher rows bind tighter. Every infix operator in this table is left-associative: the right-hand `parseExpr` call uses the operator’s own precedence, so a second operator of the same level attaches to the left.

| Level | Operators | Associativity | AST |
|------:|-----------|---------------|-----|
| 10 | `[` index, `.` member | Left | [`IndexExpression`](../ast/index_expression.go), [`MemberExpression`](../ast/member_expression.go) |
| 9 | `(` call | Left | [`CallExpression`](../ast/call_expression.go) |
| 8 | prefix `!` `-` | Right, via `parseExpr(Prefix)` | [`PrefixExpression`](../ast/prefix_expression.go) |
| 7 | `%` | Left | [`InfixExpression`](../ast/infix_expression.go) |
| 6 | `*` `/` | Left | [`InfixExpression`](../ast/infix_expression.go) |
| 5 | `+` `-` | Left | [`InfixExpression`](../ast/infix_expression.go) |
| 4 | `<` `>` `<=` `>=` | Left | [`InfixExpression`](../ast/infix_expression.go) |
| 3 | `==` `!=` | Left | [`InfixExpression`](../ast/infix_expression.go) |
| 2 | `&&` `\|\|` | Left, same level | [`InfixExpression`](../ast/infix_expression.go) |
| 1 | lowest floor | | |

Postfix `++` / `--` sit on the identifier before the infix loop runs, so they bind tighter than index, call, and every binary operator.

```mermaid
flowchart BT
  logical["&&  ||"] --> equals["==  !="]
  equals --> cmp["<  >  <=  >="]
  cmp --> sum["+  -"]
  sum --> product["*  /"]
  product --> mod["%"]
  mod --> prefix["prefix !  -"]
  prefix --> fncall["call ( )"]
  fncall --> index["index [ ]"]
  index --> postfix["identifier ++  --"]
```

### Precedence examples

These pairs are taken from [`TestOperatorPrecedenceParsing`](../parser/parser_test.go) and from direct parses of the current table.

| Source | AST `String()` | Reading |
|--------|----------------|---------|
| `-a * b` | `((-a) * b)` | Prefix tighter than `*` |
| `!-a` | `(!(-a))` | Nested prefix |
| `a + b + c` | `((a + b) + c)` | Left-associative `+` |
| `a + b / c` | `(a + (b / c))` | `/` tighter than `+` |
| `a + b * c + d / e - f` | `(((a + (b * c)) + (d / e)) - f)` | Product inside sum |
| `5 > 4 == 3 < 4` | `((5 > 4) == (3 < 4))` | Comparison tighter than equality |
| `a == b && c` | `((a == b) && c)` | Equality tighter than `&&` |
| `a \|\| b == c` | `(a \|\| (b == c))` | Equality tighter than `\|\|` |
| `a && b \|\| c && d` | `(((a && b) \|\| c) && d)` | `&&` and `\|\|` share a level |
| `a \|\| b && c` | `((a \|\| b) && c)` | Same shared level, left to right |
| `1 + (2 + 3) + 4` | `((1 + (2 + 3)) + 4)` | Grouping overrides |
| `(5 + 5) * 2` | `((5 + 5) * 2)` | Grouping overrides |
| `a + add(b * c) + d` | `((a + add((b * c))) + d)` | Call tighter than `+` |
| `a * [1, 2, 3, 4][b * c] * d` | `((a * ([1, 2, 3, 4][(b * c)])) * d)` | Index tighter than `*` |
| `add(a * b[2], b[1], 2 * [1, 2][1])` | `add((a * (b[2])), (b[1]), (2 * ([1, 2][1])))` | Index tighter than `*` |
| `a * b % c` | `(a * (b % c))` | `%` tighter than `*` |
| `a % b * c` | `((a % b) * c)` | `%` tighter than `*` |
| `1 + 2 * 3 % 4` | `(1 + (2 * (3 % 4)))` | `%`, then `*`, then `+` |
| `x++ + 1` | `((x++) + 1)` | Postfix tighter than `+` |
| `-x++` | `(-(x++))` | Postfix on the identifier, then prefix |
| `print(x++)` | `print((x++))` | Postfix is an expression |

`&&` and `||` also short-circuit at runtime. Binding still follows the table above. See [evaluator](evauator.md) and [virtual machine](virtual-machine.md).

## Literals, names, and collections

### Integers, floats, booleans, strings

```boq
5;
3.14;
0.5;
.5;
true;
false;
"hello world";
```

Covered by [`TestIntegerLiteralExpression`](../parser/parser_test.go), [`TestFloatLiteralExpression`](../parser/parser_test.go), [`TestBooleanExpression`](../parser/parser_test.go), and [`TestStringLiteralExpression`](../parser/parser_test.go). Integer values are parsed with `strconv.ParseInt(..., 0, 64)`. Float values use `strconv.ParseFloat`. String tokens keep the raw text between quotes; the lexer copies characters through, including backslashes.

### Identifiers

```boq
foobar;
let has_attribute? = true;
```

From [`TestIdentifierExpression`](../parser/parser_test.go) and [`examples/program.boq`](../examples/program.boq). Keywords are reserved spellings: `let`, `func`, `true`, and the rest of the keyword table.

### Prefix

```boq
!5;
-15;
-1.5;
!true;
-(5 + 5);
!(true == true);
```

From [`TestParsingPrefixExpressions`](../parser/parser_test.go) and the precedence tests. Prefix `+`, prefix `++`, and prefix `--` are parse errors.

### Postfix

```boq
five++;
five--;
print(counted++);
```

From [`TestParsingPostfixExpressions`](../parser/parser_test.go) and [`examples/program.boq`](../examples/program.boq). The operand is a single identifier. These inputs produce parse errors: `(x)++`, `arr[0]++`, `f()++`, `x++++`, `++x`.

```mermaid
flowchart LR
  id[Identifier five] --> peek{"peek ++ or -- ?"}
  peek -->|yes| post["PostfixExpression five++"]
  peek -->|no| ident[Identifier five]
```

### Arrays

```boq
[1, 2 * 2, 3 + 3]
[]
[1, [2, 3]]
[if (true) { 1 }]
```

Elements are expressions separated by commas. A trailing comma is a parse error. Empty `[]` is valid. See [`TestParsingArrayLiterals`](../parser/parser_test.go).

### Hashes

A `{` in expression position starts a hash literal. Keys and values are expressions. Pairs use `:`. A trailing comma after the last pair is accepted.

```boq
{"one": 1, "two": 2, "three": 3}
{}
{"one": 0 + 1, "two": 10 - 8, "three": 15 / 5}
{1: 2, 2: 3}
{true: 5}
{"one": 10 - 9, two: 1 + 1, "thr" + "ee": 6 / 2, 4: 4, true: 5, false: 6}
{1: 2,}
```

Parser tests cover string keys and empty hashes. Evaluator tests cover identifier, concatenated-string, integer, and boolean keys: [`TestHashLiterals`](../internal/evaluator/evaluator_test.go). Runtime hash keys are integers, booleans, and strings; other key values fail later. See [evaluator](evauator.md).

```mermaid
flowchart TD
  hash[HashLiteral] --> p1[Pair]
  hash --> p2[Pair]
  p1 --> k1[StringLiteral one]
  p1 --> v1["Infix 10 - 9"]
  p2 --> k2[Identifier two]
  p2 --> v2["Infix 1 + 1"]
```

### Index

```boq
myArray[1 + 1]
[1, 2, 3, 4][b * c]
{"foo": 5}["foo"]
a[0][1]
f()[0]
a[0]()
```

The left side and the index are expressions. Index binds at the top of the infix table, so `a * b[2]` is `a * (b[2])`. See [`TestParsingIndexExpressions`](../parser/parser_test.go).

## Calls, grouping, and blocks

### Calls

A call is an infix `(` after any expression. Arguments are comma-separated expressions. Empty argument lists and nested calls are valid. A trailing comma is a parse error.

```boq
add(1, 2 * 3, 4 + 5);
add();
add(1);
func() { 1 }();
(func(){1})();
add(1)(2);
print(1, 2, 3);
```

From [`TestCallExpressionParsing`](../parser/parser_test.go), [`TestCallExpressionParameterParsing`](../parser/parser_test.go), and [`TestHashIndexExpressions`](../internal/evaluator/evaluator_test.go). Built-in names (`print`, `len`, `first`, `last`, `rest`, `push`, `pop`, `split`, `join`, `bytes`, `string`) are ordinary identifiers; the compiler and VM resolve them. See [compiler and bytecode](compiler+bytecode.md).

```mermaid
flowchart TD
  callExpr[CallExpression] --> fn[Identifier add]
  callExpr --> a1[Integer 1]
  callExpr --> a2["Infix 2 * 3"]
  callExpr --> a3["Infix 4 + 5"]
```

### Grouping

```boq
(5 + 5) * 2
-(5 + 5)
!(if (false) { 5; })
if ((if (false) { 10 })) { 10 } else { 20 }
```

The grouped form requires a closing `)`. The inner node is returned as-is.

### Blocks

A block is `{` followed by statements and `}`. Blocks appear as `if` branches, function bodies, and `for` bodies. [`BlockStatement`](../ast/block_statement.go) implements the expression interface. The last expression statement in a block is the block’s value at runtime; see [evaluator](evauator.md).

A `{` that begins a statement or expression is a hash, so a bare `{ let x = 1; }` is a parse error. Nested blocks are written through `if`, `func`, or `for`:

```boq
if (true) {
  let scoped = 2;
  const label = "inner";
  print(scoped);
}
```

From [`examples/program.boq`](../examples/program.boq). Bindings inside those blocks stay in those blocks at runtime.

## Functions

```boq
func(x, y) { x + y; }
func() {};
func(x) {};
func(x, y, z) {};
let myFunction = func() { };
const fullName = func(firstName, lastName) {
  return firstName + " " + lastName;
}
```

From [`TestFunctionLiteralParsing`](../parser/parser_test.go), [`TestFunctionParameterParsing`](../parser/parser_test.go), and [`examples/program.boq`](../examples/program.boq).

The header is `func`, `(`, zero or more comma-separated parameters, `)`, then a block. Parameters in tests and examples are identifiers. The current parameter parser copies the current token into an [`Identifier`](../ast/identifier.go), so `func(1) {}` currently parses.

Functions are expressions. They can be bound, returned, stored in arrays, called immediately, and nested:

```boq
let fibonacci = func(x) {
  if (x == 0) {
    0
  } else {
    if (x == 1) {
      return 1;
    } else {
      fibonacci(x - 1) + fibonacci(x - 2);
    }
  }
};
```

From [`examples/fibonacci.boq`](../examples/fibonacci.boq). Closures appear in [`examples/program.boq`](../examples/program.boq) and [`examples/bug-1.boq`](../examples/bug-1.boq).

```mermaid
flowchart TD
  fn["FunctionLiteral"] --> params[Parameters]
  fn --> body[BlockStatement]
  params --> px[Identifier x]
  params --> py[Identifier y]
  body --> st["ExpressionStatement x + y"]
```

## Control flow

### `if` expressions

`if` is an expression. The condition sits in parentheses. Both branches are blocks. `else` is optional and must be followed by `{`.

```boq
if (x < y) { x }
if (x < y) { x } else { y }
if (true && false) {
  print("shouldn't happen");
} else {
  print("should happen");
}
let x = if (true) { 1 } else { 2 };
1 + if (true) { 2 }
```

From [`TestIfExpression`](../parser/parser_test.go), [`TestIfElseExpression`](../parser/parser_test.go), [`examples/program.boq`](../examples/program.boq), and VM tests such as `if ((if (false) { 10 })) { 10 } else { 20 }`.

`else` expects `{`. Nested branching uses an `if` inside the `else` block, as in the Fibonacci example. The spelling `else if` is a parse error.

```mermaid
flowchart TD
  iff[IfExpression] --> cond["Condition: x < y"]
  iff --> cons[Consequence block]
  iff --> alt[Alternative block]
  cons --> cx[ExpressionStatement x]
  alt --> cy[ExpressionStatement y]
```

An `if` with a false condition and no `else` yields `null` at runtime. Truthiness treats `false` and `null` as false and every other value as true. Details: [evaluator](evauator.md).

### `for` statements

`for` is a statement. The header is parenthesized and always has three clauses separated by required semicolons. The body is a block.

| Clause | Accepted forms |
|--------|----------------|
| Init | `let name = expr` or `name = expr` |
| Condition | any expression |
| Post | `name = expr` or an expression statement such as `x++` |

```boq
for (let x = 1; x < 100; x = x + 1) { x }
for (x = 1; x < 3; x++) { x }
for (let i = 0; i < 3; i++) {
  if (i == 1) {
    continue;
  }
  print(i);
}
```

From [`TestForStatement`](../parser/parser_test.go), [`TestForKeyword`](../lexer/lexer_test.go), the [README](../README.md), and [`examples/program.boq`](../examples/program.boq).

`const` as the initializer, a missing header semicolon, an empty condition, a `let` in the post clause, and a missing body brace are parse errors.

```mermaid
flowchart TD
  fors[ForStatement] --> init[Init statement]
  fors --> cond[Condition expression]
  fors --> post[Post statement]
  fors --> body[Body block]
  init --> letI["LetStatement or AssignStatement"]
  post --> postS["AssignStatement or ExpressionStatement"]
```

### `break` and `continue`

```boq
for (let x = 0; x < 3; x++) { break; continue; }
```

The parser accepts `break` and `continue` in any statement position, including the top level. Runtime use outside a loop is an error. `continue` still runs the loop post clause. See [evaluator](evauator.md) and [`examples/program.boq`](../examples/program.boq).

## Productions

Optional pieces use `[ ... ]`. Repetition uses `{ ... }`. Terminals are quoted.

```
program          = { statement } ;

statement        = let_stmt
                 | const_stmt
                 | assign_stmt
                 | return_stmt
                 | break_stmt
                 | continue_stmt
                 | for_stmt
                 | export_stmt
                 | import_stmt
                 | use_stmt
                 | extern_stmt
                 | library_stmt
                 | app_stmt
                 | version_stmt
                 | author_stmt
                 | member_assign
                 | expr_stmt ;

let_stmt         = "let" identifier "=" expression [ ";" ] ;
const_stmt       = "const" identifier "=" expression [ ";" ] ;
assign_stmt      = identifier "=" expression [ ";" ] ;
return_stmt      = "return" expression [ ";" ] ;
break_stmt       = "break" [ ";" ] ;
continue_stmt    = "continue" [ ";" ] ;
expr_stmt        = expression [ ";" ] ;

for_stmt         = "for" "(" for_init ";" expression ";" for_post ")" block ;
for_init         = ( "let" identifier "=" expression
                   | identifier "=" expression ) ;
for_post         = ( identifier "=" expression | expression ) [ ";" ] ;
export_stmt      = "export" [ "const" ] identifier "=" expression [ ";" ] ;
import_stmt      = "import" "(" string { "," string } ")" [ ";" ] ;
use_stmt         = "use" "(" string { "," string } ")" [ ";" ] ;
extern_stmt      = "extern" identifier [ ";" ] ;
library_stmt     = "library" string [ ";" ] ;
app_stmt         = "app" string [ ";" ] ;
version_stmt     = "version" string [ ";" ] ;
author_stmt      = "author" string [ ";" ] ;
member_assign    = expression "." identifier "=" expression [ ";" ] ;

block            = "{" { statement } "}" ;

expression       = prefix { infix } ;
prefix           = postfix_or_ident
                 | integer | float | string
                 | "true" | "false"
                 | ( "!" | "-" ) expression
                 | "(" expression ")"
                 | if_expr
                 | func_lit
                 | env_lit
                 | array_lit
                 | hash_lit ;

postfix_or_ident = identifier [ "++" | "--" ] ;

infix            = infix_op expression
                 | "(" [ arg_list ] ")"
                 | "[" expression "]"
                 | "." identifier ;

infix_op         = "||" | "&&"
                 | "==" | "!="
                 | "<" | ">" | "<=" | ">="
                 | "+" | "-"
                 | "*" | "/"
                 | "%" ;

if_expr          = "if" "(" expression ")" block [ "else" block ] ;
func_lit         = "func" "(" [ param_list ] ")" block ;
env_lit          = "env" "(" block ")" ;
param_list       = identifier { "," identifier } ;
arg_list         = expression { "," expression } ;
array_lit        = "[" [ arg_list ] "]" ;
hash_lit         = "{" [ hash_pair { "," hash_pair } [ "," ] ] "}" ;
hash_pair        = expression ":" expression ;

identifier       = letter { letter } ;
letter           = "a"…"z" | "A"…"Z" | "_" | "?" ;
integer          = digit { digit } ;
float            = digit { digit } "." digit { digit }
                 | "." digit { digit } ;
string           = '"' { character } '"' ;
```

The initializer’s trailing `;` is required. The post clause may omit its semicolon: `for (let i = 0; i < 3; i++)` and `for (let i = 0; i < 3; i++;)` both parse. Infix grouping follows the [operator precedence](#operator-precedence) table.

## AST node types

Every node implements [`Node`](../ast/ast.go). Statements implement `Statement`. Expressions implement `Expression`. [`RootNode`](../ast/ast.go) holds the statement list.

| Node | Interface | Source | Built from |
|------|-----------|--------|------------|
| `RootNode` | program root | [`ast/ast.go`](../ast/ast.go) | `ParseProgram` |
| `LetStatement` | Statement | [`ast/let_statement.go`](../ast/let_statement.go) | `let name = expr` |
| `ConstStatement` | Statement | [`ast/const_statement.go`](../ast/const_statement.go) | `const name = expr` |
| `AssignStatement` | Statement | [`ast/assign_statement.go`](../ast/assign_statement.go) | `name = expr` |
| `ReturnStatement` | Statement | [`ast/return_statement.go`](../ast/return_statement.go) | `return expr` |
| `BreakStatement` | Statement | [`ast/break_statement.go`](../ast/break_statement.go) | `break` |
| `ContinueStatement` | Statement | [`ast/continue_statement.go`](../ast/continue_statement.go) | `continue` |
| `ForStatement` | Statement | [`ast/for_statement.go`](../ast/for_statement.go) | `for (...) { ... }` |
| `ExpressionStatement` | Statement | [`ast/expression_statement.go`](../ast/expression_statement.go) | expression used as a statement |
| `BlockStatement` | Expression | [`ast/block_statement.go`](../ast/block_statement.go) | `{ ... }` bodies |
| `Identifier` | Expression | [`ast/identifier.go`](../ast/identifier.go) | names |
| `IntegerLiteral` | Expression | [`ast/integer_literal.go`](../ast/integer_literal.go) | integers |
| `FloatLiteral` | Expression | [`ast/float_literal.go`](../ast/float_literal.go) | floats |
| `Boolean` | Expression | [`ast/boolean.go`](../ast/boolean.go) | `true` / `false` |
| `StringLiteral` | Expression | [`ast/string_literal.go`](../ast/string_literal.go) | strings |
| `PrefixExpression` | Expression | [`ast/prefix_expression.go`](../ast/prefix_expression.go) | `!expr`, `-expr` |
| `PostfixExpression` | Expression | [`ast/postfix_expression.go`](../ast/postfix_expression.go) | `name++`, `name--` |
| `InfixExpression` | Expression | [`ast/infix_expression.go`](../ast/infix_expression.go) | binary operators |
| `IfExpression` | Expression | [`ast/if_expression.go`](../ast/if_expression.go) | `if` / `else` |
| `FunctionLiteral` | Expression | [`ast/function_literal.go`](../ast/function_literal.go) | `func(...) { ... }` |
| `CallExpression` | Expression | [`ast/call_expression.go`](../ast/call_expression.go) | `expr(...)` |
| `ArrayLiteral` | Expression | [`ast/array_literal.go`](../ast/array_literal.go) | `[...]` |
| `HashLiteral` | Expression | [`ast/hash_literal.go`](../ast/hash_literal.go) | `{ key: value, ... }` |
| `IndexExpression` | Expression | [`ast/index_expression.go`](../ast/index_expression.go) | `expr[expr]` |
| `ExportStatement` | Statement | [`ast/export_statement.go`](../ast/export_statement.go) | `export name = expr` |
| `ImportStatement` | Statement | [`ast/import_statement.go`](../ast/import_statement.go) | `import("file.boq")` or `import("math")` |
| `UseStatement` | Statement | [`ast/use_statement.go`](../ast/use_statement.go) | `use("fs")` or `use("fs", "demo")` |
| `ExternStatement` | Statement | [`ast/extern_statement.go`](../ast/extern_statement.go) | `extern greet` |
| `LibraryStatement` | Statement | [`ast/meta_statement.go`](../ast/meta_statement.go) | `library "math"` |
| `AppStatement` | Statement | [`ast/meta_statement.go`](../ast/meta_statement.go) | `app "demo"` |
| `VersionStatement` | Statement | [`ast/meta_statement.go`](../ast/meta_statement.go) | `version "0.1.0"` |
| `AuthorStatement` | Statement | [`ast/meta_statement.go`](../ast/meta_statement.go) | `author "Boq"` |
| `MemberAssignStatement` | Statement | [`ast/member_assign_statement.go`](../ast/member_assign_statement.go) | `expr.name = value` |
| `EnvLiteral` | Expression | [`ast/env_literal.go`](../ast/env_literal.go) | `env({ ... })` |
| `MemberExpression` | Expression | [`ast/member_expression.go`](../ast/member_expression.go) | `expr.name` |

```mermaid
flowchart TD
  Node --> Statement
  Node --> Expression
  Statement --> LetStatement
  Statement --> ConstStatement
  Statement --> AssignStatement
  Statement --> ReturnStatement
  Statement --> BreakStatement
  Statement --> ContinueStatement
  Statement --> ForStatement
  Statement --> ExternStatement
  Statement --> ExpressionStatement
  Expression --> BlockStatement
  Expression --> Identifier
  Expression --> IntegerLiteral
  Expression --> FloatLiteral
  Expression --> Boolean
  Expression --> StringLiteral
  Expression --> PrefixExpression
  Expression --> PostfixExpression
  Expression --> InfixExpression
  Expression --> IfExpression
  Expression --> FunctionLiteral
  Expression --> CallExpression
  Expression --> ArrayLiteral
  Expression --> HashLiteral
  Expression --> IndexExpression
  ExpressionStatement --> Expression
  LetStatement --> Identifier
  LetStatement --> Expression
```

How these nodes are walked after parsing is covered in [lexing and parsing](lexing+parsing.md), [compiler and bytecode](compiler+bytecode.md), and [evaluator](evauator.md).

## Example programs

### Bindings, a function, and a call

From the [README](../README.md):

```boq
let greeting = "hello";
const n = 3;

let add = func(a, b) {
  return a + b;
};

print(add(1, 2));
print(greeting);
```

### Conditionals and a counted loop

From the [README](../README.md):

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

### Closures and a call-arity error

From [`examples/bug-1.boq`](../examples/bug-1.boq):

```boq
let globalNum = 10;

let sum = func(a, b) {
  let c = a + b;
  c + globalNum;
};

let outer = func() {
  sum(1, 2) + sum(3, 4) + globalNum;
};

print(outer() + globalNum);
sum();
```

### Feature walk-through

[`examples/program.boq`](../examples/program.boq) exercises comments, `const`, modulo, postfix, assignment, `&&` / `||`, block scope, nested `for`, `break`, `continue`, closures, and floats. A short slice:

```boq
let counted = 7;
print(counted++);
print(counted);

print(1 == 1 && 2 == 2);
print(1 == 2 || 3 == 3);

let skipped = 0;
false && (skipped++);
true || (skipped++);
print(skipped);

print(1.5 + 2.5);
print(5 / 2);
print(5 / 2.0);
```

### Recursive Fibonacci

[`examples/fibonacci.boq`](../examples/fibonacci.boq) is a complete program: one `let` of a recursive function, then a call. Nested `if` expressions supply the base cases.

### Library and app entries

[`examples/libs/math/lib.boq`](../examples/libs/math/lib.boq) names a library and re-exports its public functions. [`examples/app/app.boq`](../examples/app/app.boq) names an app and writes `import("math")`. The app build is given `-l examples/libs/math`.

## Parser limits

These notes record what the current parser accepts and which nearby spellings fail, so a reader can write programs the tree builder will take.

| Topic | Current behavior |
|-------|------------------|
| `%` versus `*` `/` | `%` binds tighter: `2 * 3 % 4` is `2 * (3 % 4)` |
| `&&` and `\|\|` | Same precedence, left-associative: `a \|\| b && c` is `(a \|\| b) && c` |
| Postfix | Operand is an identifier: `x++` parses. `(x)++` and `arr[0]++` produce parse errors |
| `else if` | Parse error. Nested branching uses `else { if (...) { ... } }` |
| `{` at expression start | Hash literal. Blocks appear as `if` / `func` / `for` bodies and `env({ ... })` |
| `import` | Statement only. Paths are string literals. A path that ends in `.boq` loads a source file. Any other path is a library name given to the build with `-l` or `Library(path)`, or discovered as an app child directory with `lib.boq`. `let x = import("file.boq")` is a parse error |
| `use` | Statement only. Names are string literals. Each name binds that module’s `env` as a const. `let x = use("fs")` is a parse error |
| `extern` | Statement only. Declares a host name. The binding is constant |
| `library` / `app` / `version` / `author` | Statement only. `library` is legal in `lib.boq`. `app` is legal in `app.boq`. `version` and `author` are legal in either entry file. Each takes one string |
| `.` | Member access on `env` namespaces and host objects. `.5` remains a float |
| Trailing commas | Accepted in hashes. Arrays, calls, and parameter lists treat a trailing comma as a parse error |
| Semicolons | Optional after statements. Required after a `for` initializer and condition. A lone `;` errors |
| Assignment | Statement on a bare identifier. The infix table lists arithmetic, comparison, logical, call, and index operators |
| `return` | Requires an expression |
| `null` | Identifier; runtime `null` is a value described in [evaluator](evauator.md) |
| Strings | Characters between quotes are kept as written, including backslashes. An unterminated string is `E0102` |
| Comments | `//` and `/* */`; an unterminated `/*` is `E0103` |
| Unclosed blocks | `if`, `func`, `for`, and `env` bodies must close with `}`; otherwise `E0208` |
| Function parameters | Tests use identifiers; the parser currently copies the parameter token as-is |

Related implementation pages: [lexing and parsing](lexing+parsing.md), [compiler and bytecode](compiler+bytecode.md), [evaluator](evauator.md), [virtual machine](virtual-machine.md), [docs/readme.md](readme.md).
