# Data Model: Inline single-use functions

No persisted data and no CLI input/output changes. The "entities" are the concepts the single-use check works with
(see [contracts/single-use-check.md](contracts/single-use-check.md)).

## Package

- **Key**: directory + package name with a trailing `_test` removed.
- **Files**: every `*.go` file in that directory with that package name (production and test).

## Candidate

- **Name**: identifier of an unexported top-level function or method.
- **Position**: file and line of the declaration.
- **Body**: the declaration's block (used for `recover()` detection and body nesting).
- **Excluded names**: `main`, `init`, `_`, and `Test*`, `Benchmark*`, `Example*`, `Fuzz*`.

## Reference

- **Candidate name** it matches.
- **Ancestors**: the chain of AST nodes from the enclosing function declaration down to the identifier; used to
  classify the reference as a call, a `go`/`defer` operand, a value argument (with its callee name), a composite
  literal element, a sibling expression-statement call, or a switch-case member, and to count call-site nesting.

## Violation

- **Path** (relative to the module root), **line**, **name**.
- Produced for a candidate with exactly one reference when none of exceptions (a)–(c) holds.
- **State**: none — every run recomputes from source.

## Inventory decision (planning only)

Per function in research R2/R3: `Inline`, `Inline-when-single` (template renders it inline where the rendered
repository references it once), or `Keep (a|b|c)`.
