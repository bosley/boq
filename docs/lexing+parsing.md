# Lexing and parsing

Boq turns source text into an abstract syntax tree (AST) in two passes: the [lexer](#lexer) scans characters into tokens, and the [parser](#parser) builds tree nodes from those tokens. Later stages walk that tree. See [grammar.md](grammar.md) for the language surface, [compiler+bytecode.md](compiler+bytecode.md) for bytecode generation, [evauator.md](evauator.md) for tree-walking evaluation, and [virtual-machine.md](virtual-machine.md) for running compiled code. The project overview lives in [readme.md](readme.md).

## Contents

- [Pipeline](#pipeline)
- [Object interplay](#object-interplay)
- [Lexer](#lexer)
  - [Input cursor](#input-cursor)
  - [Lexer state machine](#lexer-state-machine)
  - [Whitespace, comments, and line numbers](#whitespace-comments-and-line-numbers)
  - [Identifiers and keywords](#identifiers-and-keywords)
  - [Numbers](#numbers)
  - [Strings](#strings)
  - [Operators and delimiters](#operators-and-delimiters)
- [Token table](#token-table)
- [Parser](#parser)
  - [Parser algorithm](#parser-algorithm)
  - [Statement dispatch](#statement-dispatch)
  - [Expression parsing](#expression-parsing)
  - [Parser functions](#parser-functions)
- [Precedence](#precedence)
- [AST](#ast)
  - [Node interfaces](#node-interfaces)
  - [Statement nodes](#statement-nodes)
  - [Expression nodes](#expression-nodes)
- [Errors and recovery](#errors-and-recovery)
- [Handoff to compiler and evaluator](#handoff-to-compiler-and-evaluator)
- [Tests](#tests)
- [Source map](#source-map)

## Pipeline

A `.boq` file or REPL line enters as a Go string. [`parser.Parse`](../parser/parser.go) constructs a [`lexer.Lexer`](../lexer/lexer.go), wraps it in a [`parser.Parser`](../parser/parser.go), and returns an [`ast.RootNode`](../ast/ast.go) plus a list of numbered diagnostics. See [errors](errors.md).

```mermaid
flowchart LR
  src["Source string"] --> lex["lexer.Lexer"]
  lex --> tok["token.Token stream"]
  tok --> par["parser.Parser"]
  par --> ast["ast.RootNode"]
  ast --> comp["compiler.Compile"]
  ast --> eval["evaluator.Eval"]
  comp --> vm["virtual machine"]
```

```mermaid
sequenceDiagram
  participant Caller
  participant Parse as parser.Parse
  participant Lexer as lexer.Lexer
  participant Parser as parser.Parser
  participant AST as ast.RootNode

  Caller->>Parse: source string
  Parse->>Lexer: lexer.New(input)
  Parse->>Parser: parser.New(lexer)
  Parser->>Lexer: NextToken twice
  Note over Parser: currentToken and peekToken primed
  Parser->>Parser: ParseProgram
  loop until EOF
    Parser->>Lexer: NextToken as needed
    Parser->>AST: append Statement
  end
  Parse-->>Caller: RootNode, diagnostics
```

The CLI and REPL go through [`internal/origin`](../internal/origin/origin.go). File runs through `boq` use [`FromFileWithLibrariesTraceModules`](../internal/origin/file_originator.go); the REPL uses [`FromLine`](../internal/origin/line_originator.go). Directory builds parse `lib.boq` or `app.boq` through [`internal/build`](../internal/build/build.go). Both call `parser.Parse`.

## Object interplay

The lexer owns the character cursor. The parser owns a three-token window and the parse-function tables. Tokens travel by value. AST nodes keep the token that started them so later stages can recover source literals and line numbers.

```mermaid
classDiagram
  class Lexer {
    input []rune
    char rune
    position int
    readPosition int
    line int
    column int
    NextToken() Token
  }
  class Token {
    Type Type
    Literal string
    Line int
    Column int
    Length int
  }
  class Parser {
    lexer *Lexer
    currentToken Token
    peekToken Token
    prevToken Token
    errors []Diagnostic
    prefixParseFuncs
    infixParseFuncs
    postfixParseFuncs
    ParseProgram() RootNode
  }
  class RootNode {
    Statements []Statement
  }
  class Node {
    TokenLiteral() string
    String() string
  }
  Lexer --> Token : emits
  Parser --> Lexer : pulls tokens
  Parser --> Token : current, peek, prev
  Parser --> RootNode : builds
  RootNode --> Node : statements
```

| Object | Package | Role |
|--------|---------|------|
| `Lexer` | [`lexer`](../lexer/lexer.go) | Holds `[]rune` source and emits one `Token` per `NextToken` call |
| `Token` | [`token`](../token/token.go) | `Type`, source `Literal`, 1-based `Line` and `Column`, rune `Length` |
| `Parser` | [`parser`](../parser/parser.go) | Recursive descent for statements, Pratt parsing for expressions |
| `RootNode` | [`ast`](../ast/ast.go) | Program root: a slice of `Statement` values |

## Lexer

[`lexer.New`](../lexer/lexer.go) converts the input string to `[]rune`, sets `line` to `1`, and calls `readChar` once so `char` holds the first character at column `1`.

### Input cursor

The lexer keeps two indexes into `input`:

| Field | Meaning |
|-------|---------|
| `position` | Index of the character currently in `char` |
| `readPosition` | Index of the next character to load |
| `char` | Current rune, or `0` at end of input |
| `line` | 1-based line of `char` |
| `column` | 1-based column of `char` |

```mermaid
flowchart LR
  subgraph input["input runes after lexer.New"]
    a["l"] --- b["e"] --- c["t"] --- d[" "] --- e["x"]
  end
  pos["position / char"] -.-> a
  rp["readPosition"] -.-> b
```

`readChar` copies `input[readPosition]` into `char` (or `0` past the end), then sets `position = readPosition` and increments `readPosition`. `peek` returns `input[readPosition]` and leaves the cursor in place. That one-character lookahead is how the lexer decides `==`, `++`, `//`, `/*`, and floats such as `3.14`.

### Lexer state machine

Each `NextToken` call skips whitespace, then switches on `char`. Multi-character operators consume a second character when `peek` matches. Comments recurse into `NextToken` after they are skipped. Identifiers and numbers return early because `readIdentifier` and `readNumber` already advanced the cursor onto the following character. Every other branch falls through to a final `readChar`.

```mermaid
stateDiagram-v2
  [*] --> SkipWhitespace
  SkipWhitespace --> Dispatch: char ready
  Dispatch --> TwoCharOp: = ! < > + - & | and peek matches
  Dispatch --> SingleChar: delimiter or one-char operator
  Dispatch --> Comment: / and peek is / or *
  Dispatch --> StringScan: char is quote
  Dispatch --> IdentScan: isLetter(char)
  Dispatch --> NumberScan: digit, or . followed by digit
  Dispatch --> Illegal: unknown rune, lone and, lone pipe
  Dispatch --> EmitEOF: char is 0
  TwoCharOp --> EmitToken
  SingleChar --> EmitToken
  StringScan --> EmitToken
  IdentScan --> EmitToken: LookupIdentifier
  NumberScan --> EmitToken: INTEGER or FLOAT
  Illegal --> EmitToken
  Comment --> SkipWhitespace: skip then NextToken again
  EmitToken --> [*]
  EmitEOF --> [*]
```

### Whitespace, comments, and line numbers

`skipWhitespace` consumes space, tab, newline (`\n`), and carriage return (`\r`). `readChar` advances `line` and resets `column` after a `\n`. A `\r` is whitespace and leaves the line unchanged, so `\r\n` still advances the line once.

The lexer discards comment text during scanning:

| Form | Scanner | Line handling |
|------|---------|----------------|
| `// ...` | [`skipSingleLineComment`](../lexer/lexer.go) reads until `\n` or end of input | The following `skipWhitespace` counts the newline |
| `/* ... */` | [`skipMultiLineComment`](../lexer/lexer.go) reads until `*/` or end of input | `readChar` advances `line` on each `\n` inside the comment |

After either comment, `NextToken` calls itself, so comments can sit between any two tokens. An unclosed `/*` comment consumes the rest of the input and records `E0103`. The first `*/` ends a block comment; inner `/*` sequences stay inside the same comment.

Line and column numbers on tokens are 1-based. [`TestLineNumbersStartAtOne`](../lexer/lexer_test.go), [`TestMultiLineCommentCountsNewlines`](../lexer/lexer_test.go), and [`TestTokenColumns`](../lexer/lexer_test.go) lock that in.

### Identifiers and keywords

`isLetter` accepts ASCII `a-z`, `A-Z`, `_`, and `?`. `readIdentifier` keeps consuming while `isLetter` is true. Digits and non-ASCII letters end the scan, so `x1` becomes identifier `x` plus integer `1`, and `café` becomes identifier `caf` plus an `ILLEGAL` `é`.

After the literal is collected, [`token.LookupIdentifier`](../token/token.go) returns a keyword type when the spelling matches, otherwise `IDENTIFIER`.

| Source | Token type | Literal |
|--------|------------|---------|
| `let` | `LET` | `let` |
| `func` | `FUNCTION` | `func` |
| `has_attribute?` | `IDENTIFIER` | `has_attribute?` |
| `_foo` | `IDENTIFIER` | `_foo` |
| `?` | `IDENTIFIER` | `?` |

Keyword lookup is exact and case-sensitive: `Let` is an identifier.

### Numbers

`readNumber` produces `INTEGER` or `FLOAT`:

| Source form | Token | Notes |
|-------------|-------|-------|
| `5`, `10`, `010` | `INTEGER` | One or more decimal digits |
| `3.14`, `0.5`, `5.0` | `FLOAT` | Digits, `.`, then at least one digit after the dot |
| `.5` | `FLOAT` | Leading dot is accepted when the next rune is a digit |
| `5.` | `INTEGER` `5`, then `PERIOD` `.` | A trailing dot stays outside the number |
| `.` | `PERIOD` | Member access, unless the next rune is a digit |
| `1e2` | `INTEGER` `1`, identifier `e`, integer `2` | Scientific notation is scanned as separate tokens |

The lexer stores the original spelling in `Literal`. Conversion to `int64` or `float64` happens later in the parser.

### Strings

A string starts at `"`. [`readString`](../lexer/lexer.go) advances until the next `"` or end of input and returns the runes between the quotes. The token literal omits the surrounding quotes.

A backslash is an ordinary character inside a string. The first `"` ends the literal, so `"a\"b"` scans as string `a\`, identifier `b`, and an empty string. A string may contain a newline; the token keeps the line and column of the opening quote, and later tokens see the updated cursor. An unterminated string yields a `STRING` token whose literal runs to end of input and records `E0102`.

### Operators and delimiters

Single-character tokens are emitted from the current rune. Two-character tokens use `peek`:

| Current | Peek | Token |
|---------|------|-------|
| `=` | `=` | `==` |
| `!` | `=` | `!=` |
| `<` | `=` | `<=` |
| `>` | `=` | `>=` |
| `+` | `+` | `++` |
| `-` | `-` | `--` |
| `&` | `&` | `&&` |
| `\|` | `\|` | `\|\|` |
| `/` | `/` or `*` | comment, skipped |

A lone `&` or `|` becomes `ILLEGAL` with that character as the literal and records `E0101`. Any other unknown rune, including `@`, `#`, and `$`, also becomes `ILLEGAL`. Spaces split operators: `+ +` is two `+` tokens.

## Token table

Types and spellings come from [`token/token.go`](../token/token.go). `Token.Type` is a string alias.

### Special

| Type constant | Type string | Literal |
|---------------|-------------|---------|
| `Illegal` | `ILLEGAL` | The unknown character |
| `EOF` | `EOF` | Empty string |

### Identifiers and literals

| Type constant | Type string | Example literal |
|---------------|-------------|-----------------|
| `Identifier` | `IDENTIFIER` | `foobar` |
| `Integer` | `INTEGER` | `10` |
| `Float` | `FLOAT` | `3.14` |
| `String` | `STRING` | `foo bar` |

### Operators

| Type constant | Type string |
|---------------|-------------|
| `Equal` | `=` |
| `Plus` | `+` |
| `PlusPlus` | `++` |
| `Minus` | `-` |
| `MinusMinus` | `--` |
| `Star` | `*` |
| `Slash` | `/` |
| `Mod` | `%` |
| `Bang` | `!` |
| `EqualEqual` | `==` |
| `Less` | `<` |
| `LessEqual` | `<=` |
| `Greater` | `>` |
| `GreaterEqual` | `>=` |
| `BangEqual` | `!=` |
| `And` | `&&` |
| `Or` | `\|\|` |

### Delimiters

| Type constant | Type string |
|---------------|-------------|
| `Comma` | `,` |
| `Colon` | `:` |
| `Semicolon` | `;` |
| `LeftParen` | `(` |
| `RightParen` | `)` |
| `LeftBrace` | `{` |
| `RightBrace` | `}` |
| `LeftBracket` | `[` |
| `RightBracket` | `]` |
| `Period` | `.` |

### Keywords

| Source | Type constant | Type string |
|--------|---------------|-------------|
| `func` | `Function` | `FUNCTION` |
| `let` | `Let` | `LET` |
| `const` | `Const` | `CONST` |
| `true` | `True` | `TRUE` |
| `false` | `False` | `FALSE` |
| `if` | `If` | `IF` |
| `else` | `Else` | `ELSE` |
| `return` | `Return` | `RETURN` |
| `for` | `For` | `FOR` |
| `break` | `Break` | `BREAK` |
| `continue` | `Continue` | `CONTINUE` |
| `env` | `Env` | `ENV` |
| `export` | `Export` | `EXPORT` |
| `import` | `Import` | `IMPORT` |
| `use` | `Use` | `USE` |
| `extern` | `Extern` | `EXTERN` |
| `library` | `Library` | `LIBRARY` |
| `app` | `App` | `APP` |
| `version` | `Version` | `VERSION` |
| `author` | `Author` | `AUTHOR` |

## Parser

[`parser.New`](../parser/parser.go) stores the lexer, empty error and parse-function maps, registers prefix, infix, and postfix functions, then calls `nextToken` twice so `currentToken` and `peekToken` are both filled. `prevToken` starts as the zero token and is updated on every advance.

`nextToken` shifts the window:

```text
prevToken    <- currentToken
currentToken <- peekToken
peekToken    <- lexer.NextToken()
```

[`parser.Parse`](../parser/parser.go) is the convenience entry: it builds the lexer and parser, then returns `ParseProgram()` and `Errors()`.

### Parser algorithm

Statements use recursive descent keyed on `currentToken`. Expressions use Pratt parsing (top-down operator precedence): a prefix function builds the left-hand side, then a loop attaches infix operators while the next operator binds tighter than the caller’s precedence.

```mermaid
flowchart TD
  PP["ParseProgram"] --> PS["parseStatement"]
  PS --> LET["parseLetStatement"]
  PS --> CONST["parseConstStatement"]
  PS --> RET["parseReturnStatement"]
  PS --> BRK["parseBreakStatement"]
  PS --> CONT["parseContinueStatement"]
  PS --> FOR["parseForStatement"]
  PS --> ASG["parseAssignStatement"]
  PS --> ES["parseExprStatement"]
  LET --> PE["parseExpr"]
  CONST --> PE
  RET --> PE
  ASG --> PE
  ES --> PE
  FOR --> PE
  PE --> PRE["prefixParseFuncs currentToken"]
  PRE --> ID["parseIdentifier"]
  PRE --> LIT["literals, prefix, group, if, func, array, hash"]
  ID --> POST["postfix ++ or -- on identifier"]
  PE --> LOOP{"peek is infix and binds tighter?"}
  LOOP -->|yes| INF["infixParseFuncs: binary, call, index"]
  INF --> PE
  LOOP -->|no| DONE["return left expression"]
```

```mermaid
sequenceDiagram
  participant PE as parseExpr
  participant Pre as prefix func
  participant Inf as infix func

  PE->>Pre: currentToken prefix
  Pre-->>PE: leftExpr
  loop peek tighter than caller precedence
    PE->>PE: nextToken onto operator
    PE->>Inf: infix(leftExpr)
    Inf->>PE: parseExpr(operator precedence) for right side
    Inf-->>PE: new leftExpr
  end
  PE-->>PE: leftExpr
```

### Statement dispatch

[`parseStatement`](../parser/parser.go) chooses a statement parser from `currentToken`:

| Current token | Extra lookahead | Parser | AST node |
|---------------|-----------------|--------|----------|
| `LET` | next must be identifier, then `=` | `parseLetStatement` | `LetStatement` |
| `CONST` | next must be identifier, then `=` | `parseConstStatement` | `ConstStatement` |
| `RETURN` | none | `parseReturnStatement` | `ReturnStatement` |
| `BREAK` | none | `parseBreakStatement` | `BreakStatement` |
| `CONTINUE` | none | `parseContinueStatement` | `ContinueStatement` |
| `FOR` | next must be `(` | `parseForStatement` | `ForStatement` |
| `EXPORT` | next is identifier or `const` | `parseExportStatement` | `ExportStatement` |
| `IMPORT` | next must be `(` | `parseImportStatement` | `ImportStatement` |
| `USE` | next must be `(` | `parseUseStatement` | `UseStatement` |
| `EXTERN` | next must be identifier | `parseExternStatement` | `ExternStatement` |
| `LIBRARY` | next must be a string | `parseLibraryStatement` | `LibraryStatement` |
| `APP` | next must be a string | `parseAppStatement` | `AppStatement` |
| `VERSION` | next must be a string | `parseVersionStatement` | `VersionStatement` |
| `AUTHOR` | next must be a string | `parseAuthorStatement` | `AuthorStatement` |
| `IDENTIFIER` | peek is `=` | `parseAssignStatement` | `AssignStatement` |
| `IDENTIFIER` | peek is anything else | `parseExprStatement` | `ExpressionStatement` or `MemberAssignStatement` |
| any other token | none | `parseExprStatement` | `ExpressionStatement` or `MemberAssignStatement` |

Assignment is a statement of the form `name = value`. The parser recognizes it when the current token is an identifier and the peek token is `=`. `x == 2` parses as an infix expression statement. Index assignment such as `a[0] = 1` parses as an index expression followed by a separate `=` token.

A trailing `;` is consumed when present. `let x = 1` and `let x = 1;` both parse. After `let x = 1`, a following `let y = 2` starts a new statement.

`let` and `const` copy the binding name onto a `FunctionLiteral` when the right-hand side is a function, so `let add = func(x) { x }` stores `Name = "add"`. Assignment leaves `FunctionLiteral.Name` empty.

`if` is an expression, so `if (x < y) { x }` becomes an `ExpressionStatement` whose expression is an `IfExpression`. An `else` branch must be a `{ ... }` block. `else if` is a parse error; `else { if ... }` nests a second `if` expression inside the alternative block.

A `for` loop is C-style: `for (<init>; <condition>; <post>) { ... }`. Init must be a `let` binding or an assignment. Post may be an assignment or an expression statement, which is how `x++` appears in the tests. `const` init and a bare expression init are parse errors.

`parseBlockStatement` collects statements until `}` or `EOF`. An unclosed block that hits end of input records `E0208`.

### Expression parsing

[`parseExpr`](../parser/parser.go) looks up `prefixParseFuncs[currentToken.Type]`. A missing prefix function records `E0202` (`expected expression`) and returns `nil`.

After the prefix result, the loop continues while peek is a token other than `;` and `peek` precedence is strictly greater than the caller’s precedence. When peek lacks an infix function, the loop stops and returns the left expression.

`parseIdentifier` checks `postfixParseFuncs` on the peek token. `++` and `--` attach in `parseIdentifier`, so postfix applies to identifiers. `parsePostfixExpression` builds a `PostfixExpression` whose `Token` is `prevToken` (the identifier) and whose `Operator` is `++` or `--`. After that, `parseExpr` can still attach infix call or index, so `x++ + 1` and `(x++)(1)` parse.

Registered prefix, infix, and postfix tokens:

| Kind | Tokens | Handler |
|------|--------|---------|
| Prefix | `IDENTIFIER` | `parseIdentifier` |
| Prefix | `INTEGER` | `parseIntegerLiteral` |
| Prefix | `FLOAT` | `parseFloatLiteral` |
| Prefix | `!`, `-` | `parsePrefixExpression` |
| Prefix | `TRUE`, `FALSE` | `parseBoolean` |
| Prefix | `(` | `parseGroupedExpression` |
| Prefix | `IF` | `parseIfExpression` |
| Prefix | `FUNCTION` | `parseFunctionLiteral` |
| Prefix | `STRING` | `parseStringLiteral` |
| Prefix | `[` | `parseArrayLiteral` |
| Prefix | `{` | `parseHashLiteral` |
| Infix | `+ - * / % == != < > <= >= && \|\|` | `parseInfixExpression` |
| Infix | `(` | `parseCallExpression` |
| Infix | `[` | `parseIndexExpr` |
| Postfix | `++`, `--` | `parsePostfixExpression` |

Integer literals convert with `strconv.ParseInt(literal, 0, 64)`. Base `0` lets a leading zero select octal, so the token literal `010` becomes the value `8`, `007` becomes `7`, and `08` is a parse error. Float literals convert with `strconv.ParseFloat(literal, 64)`. The AST `String()` methods still print the original token literal.

Grouped expressions parse the inner expression at `Lowest` and require a closing `)`. Function calls and array literals share [`parseExprList`](../parser/parser.go). Hash literals parse `key: value` pairs into `map[Expression]Expression` and require `}`. Empty `{}`, `[]`, and `f()` are valid. Arrays, calls, and parameter lists treat a trailing comma as a parse error. Hash literals accept a trailing comma after the last pair.

Function parameter lists copy each current token into an `Identifier` using that token’s literal. The parser currently accepts `func(1, 2) { 1 }` with an empty error list.

`parseCallArguments` exists on the parser and is unused; calls go through `parseExprList`.

### Parser functions

| Function | File | Builds |
|----------|------|--------|
| `Parse` | [`parser/parser.go`](../parser/parser.go) | Full parse of a source string |
| `New` | [`parser/parser.go`](../parser/parser.go) | Parser with registered parse functions |
| `ParseProgram` | [`parser/parser.go`](../parser/parser.go) | `RootNode` |
| `parseStatement` | [`parser/parser.go`](../parser/parser.go) | One statement |
| `parseLetStatement` | [`parser/parser.go`](../parser/parser.go) | `LetStatement` |
| `parseConstStatement` | [`parser/parser.go`](../parser/parser.go) | `ConstStatement` |
| `parseAssignStatement` | [`parser/parser.go`](../parser/parser.go) | `AssignStatement` |
| `parseReturnStatement` | [`parser/parser.go`](../parser/parser.go) | `ReturnStatement` |
| `parseBreakStatement` | [`parser/parser.go`](../parser/parser.go) | `BreakStatement` |
| `parseContinueStatement` | [`parser/parser.go`](../parser/parser.go) | `ContinueStatement` |
| `parseForStatement` | [`parser/parser.go`](../parser/parser.go) | `ForStatement` |
| `parseExprStatement` | [`parser/parser.go`](../parser/parser.go) | `ExpressionStatement` |
| `parseBlockStatement` | [`parser/parser.go`](../parser/parser.go) | `BlockStatement` |
| `parseExpr` | [`parser/parser.go`](../parser/parser.go) | Pratt expression loop |
| `parseIdentifier` | [`parser/parser.go`](../parser/parser.go) | `Identifier` or postfix |
| `parseIntegerLiteral` | [`parser/parser.go`](../parser/parser.go) | `IntegerLiteral` |
| `parseFloatLiteral` | [`parser/parser.go`](../parser/parser.go) | `FloatLiteral` |
| `parseBoolean` | [`parser/parser.go`](../parser/parser.go) | `Boolean` |
| `parseStringLiteral` | [`parser/parser.go`](../parser/parser.go) | `StringLiteral` |
| `parsePrefixExpression` | [`parser/parser.go`](../parser/parser.go) | `PrefixExpression` |
| `parseInfixExpression` | [`parser/parser.go`](../parser/parser.go) | `InfixExpression` |
| `parsePostfixExpression` | [`parser/parser.go`](../parser/parser.go) | `PostfixExpression` |
| `parseGroupedExpression` | [`parser/parser.go`](../parser/parser.go) | Inner expression |
| `parseIfExpression` | [`parser/parser.go`](../parser/parser.go) | `IfExpression` |
| `parseFunctionLiteral` | [`parser/parser.go`](../parser/parser.go) | `FunctionLiteral` |
| `parseFunctionParameters` | [`parser/parser.go`](../parser/parser.go) | Parameter identifiers |
| `parseCallExpression` | [`parser/parser.go`](../parser/parser.go) | `CallExpression` |
| `parseExprList` | [`parser/parser.go`](../parser/parser.go) | Call args or array elements |
| `parseArrayLiteral` | [`parser/parser.go`](../parser/parser.go) | `ArrayLiteral` |
| `parseHashLiteral` | [`parser/parser.go`](../parser/parser.go) | `HashLiteral` |
| `parseIndexExpr` | [`parser/parser.go`](../parser/parser.go) | `IndexExpression` |
| `parseExportStatement` | [`parser/parser.go`](../parser/parser.go) | `ExportStatement` |
| `parseImportStatement` | [`parser/parser.go`](../parser/parser.go) | `ImportStatement` |
| `parseUseStatement` | [`parser/parser.go`](../parser/parser.go) | `UseStatement` |
| `parseExternStatement` | [`parser/parser.go`](../parser/parser.go) | `ExternStatement` |
| `parseLibraryStatement` | [`parser/parser.go`](../parser/parser.go) | `LibraryStatement` |
| `parseAppStatement` | [`parser/parser.go`](../parser/parser.go) | `AppStatement` |
| `parseVersionStatement` | [`parser/parser.go`](../parser/parser.go) | `VersionStatement` |
| `parseAuthorStatement` | [`parser/parser.go`](../parser/parser.go) | `AuthorStatement` |
| `parseEnvLiteral` | [`parser/parser.go`](../parser/parser.go) | `EnvLiteral` |
| `parseMemberExpr` | [`parser/parser.go`](../parser/parser.go) | `MemberExpression` |

## Precedence

Precedence constants live in [`parser/parser.go`](../parser/parser.go). Higher numbers bind tighter. Tokens missing from the table use `Lowest`.

| Level | Constant | Value | Operators / tokens |
|-------|----------|-------|--------------------|
| 1 | `Lowest` | 1 | Default for unknown peek tokens; start of `parseExpr` |
| 2 | `Logical` | 2 | `&&`, `\|\|` |
| 3 | `Equals` | 3 | `==`, `!=` |
| 4 | `LessGreater` | 4 | `<`, `>`, `<=`, `>=` |
| 5 | `Sum` | 5 | `+`, `-` |
| 6 | `Product` | 6 | `*`, `/` |
| 7 | `Mod` | 7 | `%` |
| 8 | `Prefix` | 8 | `-x`, `!x` (right-hand parse precedence) |
| 9 | `Call` | 9 | `(` as infix call |
| 10 | `Index` | 10 | `[` as infix index, `.` as infix member |

```mermaid
flowchart BT
  L["Lowest"] --> LOG["Logical: and, or"]
  LOG --> EQ["Equals: == !="]
  EQ --> CMP["LessGreater: < > <= >="]
  CMP --> SUM["Sum: + -"]
  SUM --> PROD["Product: * /"]
  PROD --> MOD["Mod: %"]
  MOD --> PRE["Prefix: unary - !"]
  PRE --> CALL["Call"]
  CALL --> IDX["Index / member"]
```

Infix operators are left-associative: `parseInfixExpression` parses the right-hand side at the operator’s own precedence, so `a + b + c` becomes `((a + b) + c)`. Prefix operators parse the right-hand side at `Prefix`, so `-a * b` becomes `((-a) * b)`.

`%` uses precedence 7; `*` and `/` use precedence 6, so `a * b % c` becomes `(a * (b % c))`. `&&` and `||` share precedence 2; `==` and `!=` use precedence 3, so `a == b && c` becomes `((a == b) && c)`, and `a && b || c && d` becomes `(((a && b) || c) && d)`. Comparisons chain left-associatively: `1 < 2 < 3` becomes `((1 < 2) < 3)`.

Index and member use precedence 10 and call uses precedence 9, so `f(x)[0]` is an index of a call, `obj.name` is member access, and `[1, 2, 3, 4][b * c]` is an index of an array literal. [`TestOperatorPrecedenceParsing`](../parser/parser_test.go) checks these shapes through `RootNode.String()`.

## AST

Every node implements [`ast.Node`](../ast/ast.go): `TokenLiteral()` and `String()`. `String()` is the debug form used by parser tests. Infix, prefix, postfix, and index nodes wrap themselves in parentheses.

```mermaid
flowchart TD
  Root["RootNode"] --> S1["Statement"]
  Root --> S2["Statement"]
  S1 --> Let["LetStatement"]
  Let --> Name["Identifier"]
  Let --> Val["Expression"]
  S2 --> ES["ExpressionStatement"]
  ES --> Inf["InfixExpression"]
  Inf --> L["Left Expression"]
  Inf --> R["Right Expression"]
```

### Node interfaces

| Interface | Extra method | Meaning in this tree |
|-----------|--------------|----------------------|
| `Node` | `TokenLiteral`, `String` | Any AST node |
| `Statement` | `statementNode` | Program, block, and loop pieces |
| `Expression` | `expressionNode` | Nodes that the language treats as values |

`RootNode` implements `Node`. `BlockStatement` implements `Expression` and holds a slice of statements.

### Statement nodes

| Node | File | Fields |
|------|------|--------|
| `RootNode` | [`ast/ast.go`](../ast/ast.go) | `Statements []Statement` |
| `LetStatement` | [`ast/let_statement.go`](../ast/let_statement.go) | `Token`, `Name *Identifier`, `Value Expression` |
| `ConstStatement` | [`ast/const_statement.go`](../ast/const_statement.go) | `Token`, `Name *Identifier`, `Value Expression` |
| `AssignStatement` | [`ast/assign_statement.go`](../ast/assign_statement.go) | `Token` (left identifier), `Name *Identifier`, `Value Expression` |
| `ReturnStatement` | [`ast/return_statement.go`](../ast/return_statement.go) | `Token`, `ReturnValue Expression` |
| `ExpressionStatement` | [`ast/expression_statement.go`](../ast/expression_statement.go) | `Token` (first token of the expression), `Expression` |
| `ForStatement` | [`ast/for_statement.go`](../ast/for_statement.go) | `Token`, `Init Statement`, `Condition Expression`, `Post Statement`, `Body *BlockStatement` |
| `BreakStatement` | [`ast/break_statement.go`](../ast/break_statement.go) | `Token` |
| `ContinueStatement` | [`ast/continue_statement.go`](../ast/continue_statement.go) | `Token` |
| `ExportStatement` | [`ast/export_statement.go`](../ast/export_statement.go) | `Token`, `Name`, `Value`, `Constant` |
| `ImportStatement` | [`ast/import_statement.go`](../ast/import_statement.go) | `Token`, `Paths []*StringLiteral` |
| `UseStatement` | [`ast/use_statement.go`](../ast/use_statement.go) | `Token`, `Names []*StringLiteral` |
| `ExternStatement` | [`ast/extern_statement.go`](../ast/extern_statement.go) | `Token`, `Name *Identifier` |
| `LibraryStatement` | [`ast/meta_statement.go`](../ast/meta_statement.go) | `Token`, `Name string` |
| `AppStatement` | [`ast/meta_statement.go`](../ast/meta_statement.go) | `Token`, `Name string` |
| `VersionStatement` | [`ast/meta_statement.go`](../ast/meta_statement.go) | `Token`, `Value string` |
| `AuthorStatement` | [`ast/meta_statement.go`](../ast/meta_statement.go) | `Token`, `Value string` |
| `MemberAssignStatement` | [`ast/member_assign_statement.go`](../ast/member_assign_statement.go) | `Token`, `Object`, `Member`, `Value` |

### Expression nodes

| Node | File | Fields |
|------|------|--------|
| `Identifier` | [`ast/identifier.go`](../ast/identifier.go) | `Token`, `Value string` |
| `IntegerLiteral` | [`ast/integer_literal.go`](../ast/integer_literal.go) | `Token`, `Value int64` |
| `FloatLiteral` | [`ast/float_literal.go`](../ast/float_literal.go) | `Token`, `Value float64` |
| `StringLiteral` | [`ast/string_literal.go`](../ast/string_literal.go) | `Token`, `Value string` |
| `Boolean` | [`ast/boolean.go`](../ast/boolean.go) | `Token`, `Value bool` |
| `PrefixExpression` | [`ast/prefix_expression.go`](../ast/prefix_expression.go) | `Token`, `Operator`, `Right Expression` |
| `InfixExpression` | [`ast/infix_expression.go`](../ast/infix_expression.go) | `Token`, `Left`, `Operator`, `Right` |
| `PostfixExpression` | [`ast/postfix_expression.go`](../ast/postfix_expression.go) | `Token` (the identifier), `Operator` |
| `IfExpression` | [`ast/if_expression.go`](../ast/if_expression.go) | `Token`, `Condition`, `Consequence *BlockStatement`, `Alternative *BlockStatement` |
| `BlockStatement` | [`ast/block_statement.go`](../ast/block_statement.go) | `Token` (`{`), `Statements []Statement` |
| `FunctionLiteral` | [`ast/function_literal.go`](../ast/function_literal.go) | `Token`, `Parameters []*Identifier`, `Body *BlockStatement`, `Name string` |
| `CallExpression` | [`ast/call_expression.go`](../ast/call_expression.go) | `Token` (`(`), `Function Expression`, `Arguments []Expression` |
| `ArrayLiteral` | [`ast/array_literal.go`](../ast/array_literal.go) | `Token` (`[`), `Elements []Expression` |
| `IndexExpression` | [`ast/index_expression.go`](../ast/index_expression.go) | `Token` (`[`), `Left Expression`, `Index Expression` |
| `EnvLiteral` | [`ast/env_literal.go`](../ast/env_literal.go) | `Token`, `Body *BlockStatement` |
| `MemberExpression` | [`ast/member_expression.go`](../ast/member_expression.go) | `Token` (`.`), `Object`, `Member *Identifier` |
| `HashLiteral` | [`ast/hash_literal.go`](../ast/hash_literal.go) | `Token` (`{`), `Pairs map[Expression]Expression` |

Hash `String()` sorts pair renderings so tests stay stable. Keys may be any expression, including integers and nested hashes.

## Errors and recovery

The lexer always emits a token. Unknown characters become `ILLEGAL` and record `E0101`. The parser skips `ILLEGAL` tokens so one bad character does not also produce `E0202`.

The parser appends diagnostics to `Parser.errors` and keeps going. [`ParseProgram`](../parser/parser.go) and [`parseBlockStatement`](../parser/parser.go) advance one token after each statement and start the next statement from there. [`Parser.Errors`](../parser/parser.go) returns lexer diagnostics followed by parse diagnostics.

Several statement parsers return a typed `nil` pointer on failure (`parseLetStatement`, `parseConstStatement`, `parseAssignStatement`, `parseForStatement`). In Go that pointer stored in a `Statement` interface is a non-nil interface value, so `ParseProgram` can still append it. Callers that treat a non-empty `Errors()` list as failure, including [`origin.Ast`](../internal/origin/file_originator.go), discard the tree.

| Situation | Code |
|-----------|------|
| Unexpected character | `E0101` |
| Unterminated string | `E0102` |
| Unterminated block comment | `E0103` |
| Peek token has the wrong type | `E0201` |
| Missing expression | `E0202` |
| Invalid integer or float literal | `E0203` / `E0204` |
| `for` init is neither `let` nor assignment | `E0205` |
| Unclosed `}`, `)`, or `]` | `E0208` |

Examples of current parse results:

| Source | Result |
|--------|--------|
| `let x = ;` | `E0202` expected expression |
| `x = ;` | Error list non-empty |
| `&` | `E0101` unexpected character |
| `5++` | `E0202` or leftover `++` |
| `+5` | `E0202` expected expression |
| `08` | `E0203` invalid integer |
| `if (true) { 1` | `E0208` unclosed `}` |
| `return;` | `E0202` expected expression |
| `for (x < 2; x++) { x }` | `E0205`, then further errors as leftover tokens are parsed as statements |

The REPL and `boqc` render diagnostics with a source caret. See [errors](errors.md).

## Handoff to compiler and evaluator

Successful trees leave the parser as `*ast.RootNode`. Two consumers walk that tree:

```mermaid
flowchart TD
  src["Source"] --> parse["parser.Parse"]
  parse --> errs{"errors empty?"}
  errs -->|no| stop["origin returns nil AST / empty bytecode"]
  errs -->|yes| root["ast.RootNode"]
  root --> cli["boqc / REPL: compiler.Compile"]
  root --> bench["benchmark -engine eval: evaluator.Eval"]
  cli --> bc["compiler.Bytecode"]
  bc --> vm["vm.Run"]
```

| Path | Parse entry | Next step |
|------|-------------|-----------|
| [`cmd/boqc`](../cmd/boqc/main.go) file run or `-c` | [`boq.Program`](../program.go) → [`origin.FromFileWithLibrariesTraceModules`](../internal/origin/file_originator.go) → `parser.Parse` | [`compiler.Compile`](../internal/compiler/compiler.go) then [`vm.Run`](../internal/vm/vm.go) |
| REPL [`internal/repl`](../internal/repl/repl.go) | [`origin.FromLine`](../internal/origin/line_originator.go) → `parser.Parse` | `compiler.NewWithState` then VM; last popped value is printed |
| [`cmd/benchmark`](../cmd/benchmark/main.go) `-engine vm` | [`boq.New().Source`](../builder.go) | compile then VM through `boq.Program` |
| benchmark `-engine eval` | same parse | [`evaluator.Eval`](../internal/evaluator/evaluator.go) |
| evaluator / compiler / VM tests | `lexer.New` + `parser.New` | compile or eval the returned tree |

`compiler.Compile` type-switches on `ast.Node`, starting at `*ast.RootNode` and visiting each statement. `evaluator.Eval` uses the same node types. Details of those walks belong in [compiler+bytecode.md](compiler+bytecode.md) and [evauator.md](evauator.md).

Originators stop when `parser.Parse` returns any error. `ParseProgram` can still produce a partial `RootNode`. Direct test helpers that call `ParseProgram` themselves may receive that partial tree.

## Tests

| File | What it covers |
|------|----------------|
| [`lexer/lexer_test.go`](../lexer/lexer_test.go) | Token types, literals, 1-based lines, comments, `for` / `break` / `continue`, floats, illegal `&` and `\|`, unterminated strings, `5.`, identifier `x1` |
| [`parser/parser_test.go`](../parser/parser_test.go) | Statements, expressions, precedence strings, arrays, hashes, indexes, calls, `Parse` helper errors, documented invalid syntax, and `library` / `app` / `version` / `author` |
| [`ast/ast_test.go`](../ast/ast_test.go) | `TokenLiteral` and `String` for each node type, including `env`, `export`, `import`, `use`, metadata, and member nodes |
| [`internal/origin/origin_test.go`](../internal/origin/origin_test.go) | File load, parse errors, compile errors such as assigning to a `const`, successful AST and bytecode |

Run them with `go test ./lexer ./parser ./ast ./internal/origin` or `make test`. Full-program coverage lives in [`internal/langtest`](../internal/langtest/corpus_test.go): a shared corpus on the VM and evaluator, golden runs of [`examples/`](../examples/), and a `.boqc` round trip. CLI subprocess tests are in [`cmd/boqc/main_test.go`](../cmd/boqc/main_test.go). The REPL session is in [`internal/repl/repl_test.go`](../internal/repl/repl_test.go).

## Source map

| Path | Contents |
|------|----------|
| [`token/token.go`](../token/token.go) | Token types, `Token` struct, keyword map, `LookupIdentifier` |
| [`lexer/lexer.go`](../lexer/lexer.go) | Cursor, `NextToken`, identifiers, numbers, strings, comments |
| [`parser/parser.go`](../parser/parser.go) | Pratt parser, statement descent, precedence table, error helpers |
| [`ast/`](../ast/ast.go) | Node interfaces and one file per node type |
| [`internal/origin/`](../internal/origin/origin.go) | File and line originators that call `parser.Parse` |
| [`docs/grammar.md`](grammar.md) | Language grammar |
| [`docs/errors.md`](errors.md) | Numbered diagnostics and terminal display |
| [`docs/compiler+bytecode.md`](compiler+bytecode.md) | AST to bytecode |
| [`docs/evauator.md`](evauator.md) | Tree-walking evaluator |
| [`docs/virtual-machine.md`](virtual-machine.md) | Bytecode VM |
| [`docs/readme.md`](readme.md) | Docs index |
