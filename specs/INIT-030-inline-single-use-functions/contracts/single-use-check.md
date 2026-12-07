# Contract: the single-use check

Shipped as `test/unit/architecture/single_use_test.go` (package `architecture_test`) in every generated repository
(template `templates/go/base/test/unit/architecture/single_use_test.go.tmpl`, no `[[ ]]` directives, so the rendered
file equals the template). initializr runs the same template source in a copy of its own tree from the
`@single_use_self` scenario; it keeps no copy of the file.

## Tests

- `TestSingleUse` — walks the module root (`../../..` from the test's directory) and calls `t.Errorf` once per
  violation. Passes when there is none.
- `TestSingleUseDetector` — table test over in-memory sources (one or more files per case) proving every rule below:
  each "flagged" and "not flagged" bullet is one case, with the expected number of violations.

## Files

- Every `*.go` file under the module root, production and `_test.go`, except under directories named `vendor`,
  `testdata`, `templates`, or starting with `.` (and the root's own hidden directories).
- Files are grouped into a **package** by directory plus package name with a trailing `_test` removed, so an external
  test package and the package it tests count together.

## Candidates

An unexported top-level function or method declaration (`func name` / `func (r T) name`) except `main`, `init`, `_`,
functions whose name starts with `Test`, `Benchmark`, `Example` or `Fuzz`, and methods whose name is also a method of
an interface type declared in the same package (it may be reached through dynamic dispatch, so it cannot be inlined;
recognised from the interface declaration, no type checker needed).

A candidate with **zero** references is not reported here — unused code is the generated `check-dead-code` target's
job.

## References

Every `*ast.Ident` with the candidate's name inside function bodies and top-level `var`/`const` declarations of the
package, excluding the declaration's own name and the `X` side of a selector — that is: plain calls `f()`, method
selectors `x.f` / `x.f()`, and value uses `g(f)`, `[]T{f}`, `map[...]T{"k": x.f}`. Names are matched by identifier,
not by type; a collision between methods of different types adds references and can only hide a violation, never
create one.

A candidate with exactly **one** reference is single-use.

## Exceptions (a single-use candidate is not reported when any holds)

(a) **Goroutine, defer, recover**: the reference is the call (or the function value) of a `go` or `defer`
statement; or the candidate's body contains a call to the builtin `recover`. A body that merely contains a `defer`
statement is **not** exempt.

(b) **Parallel per-case set**, recognised when one of these holds for the single reference:
  1. it is an element (or key-value value) of a composite literal that has at least one other element referencing a
     package function or method by value;
  2. it is passed as a value argument to a call whose callee name (the identifier, or the selector's `Sel`) is also
     called elsewhere in the package with a different package function or method as a value argument — **except** when
     that callee name is `Handle` (route handlers are always inline closures, FR-001);
  3. its call is an expression statement in a block that holds at least one other expression-statement call to a
     different package function with the same identifier arguments (a registration list such as
     `registerGivenDbSteps(ctx, test)` / `registerThenDbSteps(ctx, test)`);
  4. its call sits in a `case` clause of a `switch` whose other clauses reference at least one other single-use
     package function.

(c) **Nesting**: `site + body >= 3`, where `site` counts the `if`, `for`, `range`, `switch`, type `switch` and
`select` statements enclosing the reference inside its function declaration, and `body` is the deepest nesting of
those statements inside the candidate's body (function literals inside the body are not descended into; function
literals around the reference are not counted).

## Report

One error per violation, sorted by path then line, in the form

```
<path relative to the module root>:<line>: <name> is called from one place; write it inline (architecture.md principle 12)
```

## Dependencies

Standard library only: `fmt`, `go/ast`, `go/parser`, `go/token`, `io/fs`, `path/filepath`, `sort`, `strings`,
`testing` (and `os` if needed). No module dependency is added to any repository.

## Self-compliance

The file itself passes the check (its helpers either inline or fall under an exception) — it is part of the module
it walks.
