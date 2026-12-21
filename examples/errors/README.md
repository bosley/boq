# Error examples

Each file is written to fail at lex, parse, or compile time with one primary diagnostic. Run them with `boqc`:

```sh
go run ./cmd/boqc examples/errors/assign_const.boq
```

| File | Code | What it shows |
|------|------|----------------|
| [`unexpected_character.boq`](unexpected_character.boq) | `E0101` | Unknown source character |
| [`unterminated_string.boq`](unterminated_string.boq) | `E0102` | String with no closing quote |
| [`expected_expression.boq`](expected_expression.boq) | `E0202` | Missing value after `=` |
| [`unclosed_block.boq`](unclosed_block.boq) | `E0208` | `if` body with no `}` |
| [`undefined_variable.boq`](undefined_variable.boq) | `E0301` | Name used before it is bound |
| [`assign_const.boq`](assign_const.boq) | `E0302` | Assignment to a `const` |
| [`break_outside_loop.boq`](break_outside_loop.boq) | `E0308` | `break` with no enclosing `for` |
| [`import_missing.boq`](import_missing.boq) | `E0314` | `import` of a file that is not there |

Runtime failures such as [`../bug-1.boq`](../bug-1.boq) stay outside this numbered set. See [docs/errors.md](../../docs/errors.md) for the full catalog.
