# Contract: the shipped lock-first check

File: `templates/go/base/test/unit/application/lock_first_test.go.tmpl` → `test/unit/application/lock_first_test.go`
in every generated repository (no `[[if]]` guard — every selection gets it).

## Shape

- `package application_test`; imports only the standard library (`fmt`, `go/ast`, `go/parser`, `go/token`, `io/fs`,
  `path/filepath`, `strings`, `testing`). No template actions; the source contains no `[[`.
- Two test functions:
  - `TestLockFirst` — walks `../../../internal/application` (`filepath.WalkDir`), parses every `.go` file that is not
    `_test.go` with `go/parser` (mode 0), collects violations for each, and reports each with `t.Errorf`. A walk or
    parse error is `t.Fatalf`.
  - `TestLockFirstDetector` — table-driven (`name`, `source`, `want` violation count); parses each inline `source`
    with `parser.ParseFile(fset, "case.go", source, 0)` and compares the number of violations.
- Helper functions only (no exported names, no package-level vars): one returns the violations of a file
  (`lockViolations(fset *token.FileSet, file *ast.File) []string`), plus small predicates. Each violation string is
  `<file>:<line>: <message>` built from `fset.Position`.

## Definitions

- **Lock call**: a `*ast.CallExpr` whose `Fun` is a `*ast.SelectorExpr` `X.Method` where `X` is itself a
  `*ast.SelectorExpr` with `Sel.Name == "lock"` (e.g. `s.lock.Orders(ctx, id)`).
- **Transaction body**: the body of a `*ast.FuncLit` passed as an argument to a call whose `Fun` is a selector with
  `Sel.Name == "InTransaction"`.
- A top-level statement of a transaction body **contains a lock call** when `ast.Inspect` over it finds one.

## Violations

1. `lock after another statement in InTransaction` — in a transaction body, a top-level statement that contains a lock
   call comes after a top-level statement that contains none. Reported at the late lock call's statement.
2. `lock outside InTransaction` — a lock call that is not inside any transaction body (any depth).

A transaction body with no lock call is fine. Several leading lock statements are fine.

A transaction body passed as a method value or named function is not a function literal, so the locks inside it are
reported by violation 2 — Rule 14 requires inline function literals.

## Detector cases (`TestLockFirstDetector`)

| name | source (body of a service method) | want |
|---|---|---|
| lock first | `InTransaction(ctx, func…{ if err := s.lock.Orders(ctx, id); err != nil {…}; order, err := s.findOrder.FindById(ctx, id); …; return s.updateOrder.Update(ctx, order) })` | 0 |
| several leading locks | two `if err := s.lock.X(…)` statements, then the find | 0 |
| no lock | transaction with only find + update | 0 |
| find before lock | find statement, then `if err := s.lock.Orders(…)` | 1 |
| lock inside a later if | find, then `if order.IsOpen() { if err := s.lock.Orders(…) … }` | 1 |
| lock outside transaction | `if err := s.lock.Orders(ctx, id); err != nil {…}` in a method with no `InTransaction` | 1 |
| method value body | `s.transaction.InTransaction(ctx, s.cancel)` plus a method `cancel` that locks first | 1 |

## Formatting

Must already be stable under the generated `make validate`: goimports with `-local <module>`, golines at 150, betteralign
(the case struct's fields ordered `name string`, `source string`, `want int`), `go vet`, `deadcode -test`.

## End-to-end behaviour (asserted by `lock_first_gate.feature`)

| Repository state | `go test ./test/unit/application/ -count=1` |
|---|---|
| freshly generated | exit 0 |
| + `internal/application/service/cancel_order.go` finding before locking | non-zero; output contains `cancel_order.go` and `lock after another statement in InTransaction` |
| + `internal/application/service/touch_order.go` locking outside a transaction | non-zero; output contains `lock outside InTransaction` |
| + `internal/application/service/archive_order.go` passing a method value to `InTransaction` whose method locks | non-zero; output contains `archive_order.go` and `lock outside InTransaction` |
| + `internal/application/service/cancel_order.go` with two leading locks then a find | exit 0 |

The added files need not compile — the check only parses them, and `go test` builds only the test package (stdlib).
