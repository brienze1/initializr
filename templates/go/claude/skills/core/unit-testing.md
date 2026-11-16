---
name: Unit Testing (Clean Architecture)
description: This skill should be used when the user asks to "write a unit test", "add unit tests", "test a domain entity", "test a pkg helper", or mentions anything about the test/unit/ folder.
version: 1.0.0
---

# Unit Testing — Golang Clean Architecture

BDD scenarios (see `bdd-testing.md`) are the main test suite: they drive the application from its entrypoint and fake
only the outermost boundary. Unit tests exist for the two places where a fast, isolated test adds value that a
scenario cannot: **pure domain logic** and **reusable `pkg/` helpers**.

---

## Core Rules

### Rule 1: Scope — Domain and pkg/ Only

Unit tests MAY cover:

- Entity methods, value objects and enums in `internal/domain/` (business rules, calculations, predicates).
- Plain-function use cases in `internal/application/usecase/` (pure logic, no I/O).
- Helpers in `pkg/` (errors, time utilities, stores, clients — anything copy-ready and framework-free).

Unit tests MUST NOT cover services, controllers, persistence, webservices, publishers, routers or factories. Those
are exercised end to end by BDD scenarios. A unit test that needs a mock of an inner layer is in the wrong place —
write a scenario instead.

### Rule 2: Location and Package

```
test/
└── unit/
    ├── domain/           ← package domain_test — tests for internal/domain/**
    │   └── item_test.go
    └── pkg/              ← package pkg_test — tests for pkg/**
        └── errs_test.go
```

- One `_test.go` file per subject (`item_test.go` for `entity.Item`).
- Black-box packages (`domain_test`, `pkg_test`): test only the exported API.

### Rule 3: Style — Table-Driven, Standard Library

- Use the standard `testing` package. No assertion frameworks, no mocking libraries.
- Prefer table-driven tests with `t.Run(name, ...)` when only inputs vary.
- Control time through the swappable provider (`timeutils.SetCurrentTimeProvider`) and restore it with `defer`.
- Failure messages state the input, the actual and the expected value.

> **Note:** Comments in code examples are for teaching purposes only. In actual code, follow the comments skill — no
> inline comments inside function bodies (see `comments.md`).

```go
func TestProjectNameIssuePrefix(t *testing.T) {
    cases := []struct {
        value  string
        prefix string
    }{
        {value: "orders-api", prefix: "ORDERS"},
        {value: "a12", prefix: "TASK"},
    }
    for _, c := range cases {
        t.Run(c.value, func(t *testing.T) {
            if got := (entity.ProjectName{Value: c.value}).IssuePrefix(); got != c.prefix {
                t.Fatalf("IssuePrefix(%q) = %q, want %q", c.value, got, c.prefix)
            }
        })
    }
}
```

### Rule 4: No I/O

Unit tests never touch the network, a database, the filesystem outside `t.TempDir()`, or environment variables of the
running process. If the subject needs any of those, it is not a unit — cover it with a scenario.

### Rule 5: Running

- `make unit` runs `go test ./test/unit/...`.
- `make tests` (part of `make validate`) runs unit and BDD tests together for coverage.

---

## Quick Reference Checklist

- [ ] Subject is domain logic, a plain-function use case, or a `pkg/` helper
- [ ] File lives in `test/unit/domain/` or `test/unit/pkg/` with a `_test` package
- [ ] Standard `testing` only, table-driven where inputs vary
- [ ] No I/O, no mocks of inner layers
- [ ] Time controlled through `timeutils` and restored
- [ ] Follows the comments skill — no inline comments, no unnecessary Go doc comments (see comments.md)
