# Data Model: Shipped skills gain a row-locking rule

No runtime data. The "entities" are the shapes Rule 14 tells a generated service to build, and the shipped check.

## Lock port — `usecase.Lock`

- Location: `internal/application/usecase/lock.go` (generated service, added when the first lock is needed).
- One method per lockable table: `<Table>(ctx context.Context, ids ...string) error`, or one per exact unique or
  composite index: `<Rows>Of<Key>(ctx context.Context, <key columns in index order> ...) error`.
- Each method carries a one-line doc comment: competing writer; for a non-PK method also the exact index.
- Returns only `error`; no rows found is not an error.

## Lock adapter and implementation

- `adapter.LockPersistence` (`internal/integration/adapter/lock_persistence.go`) embeds `usecase.Lock`.
- `lockPersistence` (`internal/integration/persistence/lock.go`), `NewLockPersistence(db) adapter.LockPersistence`.
- The only file using the query builder's locking clause; always exclusive (`FOR UPDATE`); selects the primary key,
  orders by it, filters by primary key or an exact index match; joins the caller's transaction via `conn(ctx, p.db)`;
  logs Started/Finished at debug; wraps errors with `errs.DbError`.

## Locking transaction

```
InTransaction(ctx, func(ctx) error {
    lock call(s)          ← leading run, nothing before
    plain find(s)         ← FindById / FindAllByIds, no locking clause
    entity changes itself ← entity methods / pure domain functions
    Update / UpdateAll    ← persistence stores the entities
})
```

Rows known only by criteria: ids read **before** `InTransaction` with a plain find; inside: lock by those ids, plain
find by ids, entity method re-checks the criterion and skips rows that no longer match.

## Lock-first check — `test/unit/application/lock_first_test.go`

- Shipped in every generated repository. Input: every non-test `.go` file under `internal/application/`.
- Lock call: a call expression whose function is `<x>.lock.<Method>` (selector on a field named `lock`).
- Violations: (a) inside a function literal passed to a call of a method named `InTransaction`, a top-level statement
  containing a lock call follows a top-level statement that contains none; (b) a lock call not inside any such
  function literal.
- See `contracts/lock-first-check.md`.
