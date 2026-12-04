---
name: Locking on MySQL (Clean Architecture)
description: This skill should be used when the user asks to "lock a row", "add a lock", "avoid a race", "fix a deadlock", or adds a method to internal/integration/persistence/lock.go in a repository that uses MySQL.
version: 1.0.0
---

# Locking on MySQL — Golang Clean Architecture

`persistence.md` Rule 14 is the rule; `models.md` shows how `lock.go` builds the lock. This skill adds only what
MySQL (InnoDB) does differently.

- **Isolation**: InnoDB runs REPEATABLE READ by default. The first plain (non-locking) read of a transaction fixes its
  snapshot, so a find before the lock makes every later read in the transaction stale — Rule 14 part 2 is not
  optional here. A locking read always sees the latest committed row, and the plain find that follows it then reads
  the snapshot taken after the lock.
- **What a lock locks**: InnoDB locks every index record it scans plus the gaps between them (next-key locks), not
  the rows it returns. A filter that walks a one-column index locks every row behind that key; `LIKE`, joins and
  subqueries lock far more. `EXPLAIN` the lock's `SELECT … FOR UPDATE` against the production schema: `type` must be
  `const` or `eq_ref` (primary key or a full unique index), `key` must be the index the doc comment names, and `rows`
  must be the rows you mean to lock.
- **Missed inserts (Rule 14 part 3)**: an exact-index lock is a next-key lock, and its gap lock blocks a concurrent
  insert of that key until the transaction ends. When a row inserted between reading the ids and locking would change
  the outcome, lock the exact index key (`LiveActionsOfCreatorOnAd(ctx, adId, creatorId)`) instead of only the ids.
- **Deadlocks**: InnoDB detects them and rolls one transaction back with error 1213; the caller sees a database error.
  Lock in primary-key order inside a method (`Order("id")`), keep transactions short, and never hold a lock across an
  outbound call. A generic retry in `InTransaction` is not part of this architecture.
