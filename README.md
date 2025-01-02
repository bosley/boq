# Origin

Started with the MIT licensed [monkey implementation by bradford hamilton](https://github.com/bradford-hamilton/monkey-lang)

Since its golang and I plan on ripping everything up I figured best just start with a new git

- There may be stray monkeys around the code base, this is why


Testing:

OBV Go Tests are useful, so are:

```bash
go run _rt-ts/exec.go --compiler ./boq --suite _rt-ts/suite/rta
```

Every suiote in the suites will be a dir with `N-name-CODE.boq` where N is the Nth test to run in the suite
and CODE is the expected result code of the execution of the program

# Previously (old author readme):

Extemded Monkey programming language designed in [_Writing An Interpreter In Go_](https://interpreterbook.com) and [_Writing a Compiler in Go_](https://compilerbook.com) by [Thorsten Ball](https://github.com/mrnugget). I **_highly_** recommend picking up a copy of his books.

I'll formally document the language and it's features at some point, but for now I'm keeping a list of the additional functionality I've added on top of original design.

All additional features (where applicable) have been implemented for both the interpreter and the compiler:

1. Ability to execute Monkey files (.mo file ext) in addition to the interactive console. This is now the default behavior. Add `--console` flag when executing to drop into the REPL instead.
2. Both file execution and console usage respond to an `--engine=` flag where you can choose to use the evaluator or the VM.
3. Logical operators `&&` and `||`
4. Single line comments starting with `//`
5. Multi line comments using `/* */`
6. `const` variable declaration (although it only mocks let at this point until I add variable reassignment)
7. Modulo operator `%`
8. Postfix operators `++` and `--`
9. Comparison operators `>=` and `<=`
10. String comparisons using `!=` and `==`
11. Line numbers throughout the tokens/lexer/parsing/evaluator used for better errors.
12. Ability to have question marks in identifiers. Ex: `has_attribute?`
13. Additional builtin functions:
      | Type        | Builtin       |
      |-------------|---------------|
      | Array       | `pop`, `join` |
      | String      | `split`       |
14. [VS Code syntax highlighting extension](https://github.com/bradford-hamilton/vscode-monkeylang-syntax). Not yet published, but working and provides basic syntax highlighting.
15. Add installation support through [brew](https://brew.sh)
16. Add roughly +20% code coverage
