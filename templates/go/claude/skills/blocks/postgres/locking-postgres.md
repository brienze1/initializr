---
name: Locking on PostgreSQL (Clean Architecture)
description: This skill should be used when the user asks to "lock a row", "add a lock", "avoid a race", "fix a deadlock", or adds a method to internal/integration/persistence/lock.go in a repository that uses PostgreSQL.
version: 1.0.0
---

# Locking on PostgreSQL — Golang Clean Architecture

`persistence.md` Rule 14 is the rule; `models.md` shows how `lock.go` builds the lock. This skill adds only what
PostgreSQL does differently.

- **Isolation**: PostgreSQL runs READ COMMITTED by default. Each statement reads the latest committed data, so a find
  before the lock is stale by the time the lock is granted — Rule 14 part 2 still applies: lock first, then the
  plain find reads the row as it is under the lock.
- **What a lock locks**: `FOR UPDATE` locks only the rows the statement returns, but the statement still has to find
  them: a filter the index does not cover reads the table and can wait on unrelated locked rows. `EXPLAIN` the lock's
  `SELECT … FOR UPDATE` against the production schema: it must be an `Index Scan` (or `Index Only Scan`) on the
  primary key or on the unique index the doc comment names, with the row estimate you mean to lock.
- **Missed inserts (Rule 14 part 3)**: there are no gap locks, so an exact-index lock does not block a concurrent
  insert of that key. When a row inserted between reading the ids and locking would change the outcome,
  lock a parent row by primary key that both the inserting path and the deciding path lock first (for example the ad
  when actions of an ad are inserted and decided), or let a unique constraint reject the duplicate insert.
- **Deadlocks**: PostgreSQL detects them and aborts one transaction (SQLSTATE `40P01`); the caller sees a database
  error. Lock in primary-key order inside a method (`Order("id")`), keep transactions short, and never hold a lock
  across an outbound call. A generic retry in `InTransaction` is not part of this architecture.
