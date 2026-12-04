# Contract: the text each shipped file must and must not contain

This file lists the observable contract the BDD features check. Each phrase is a literal substring the implementation
writes and `/create-tests` asserts with `the file "<path>" should contain "<phrase>"` or `should not contain`. A phrase
must not contain a double quote, because the step syntax forbids it.

Every phrase used with `should contain "<phrase>"` / `should not contain "<phrase>"` is free of double quotes, because
the step pattern `"([^"]*)"` cannot match one. A phrase that has quotes uses the docstring step
`the file "<path>" should contain the text`, which is a substring match (`test/integration/steps/then_files_steps_test.go`
`theFileShouldContainTheText`).

Paths:

- `out/` is a repository generated with `new go --name orders --module github.com/acme/orders --dir out -o json`.
- `sql/` is a repository generated the same way with `--with postgres --dir sql`.
- `{{repo}}` is initializr's own checkout.

## `out/.claude/skills/persistence.md` (core, every repository)

MUST contain:

| Phrase | Requirement |
|---|---|
| `Business logic hides in persistence in five shapes` | FR-001 |
| `BAD 5` | FR-001 |
| `The entity changes itself.` | FR-002 |
| `Atomic changes lock, then save.` | FR-002 |
| `UpdateAll` | FR-002, FR-003 |
| `No operation vocabulary below the domain.` | FR-004 |
| `never after the business event` | FR-004 |
| `### Rule 13: Queries and Log Fields Are Written Inline` | FR-005 |
| `not even when the same condition appears in several methods` | FR-005 |
| `cache key prefixes` | FR-005 (store fragments in scope) |
| `Every write receives entities and stores them` | FR-007 |

MUST NOT contain:

| Phrase | Requirement |
|---|---|
| `Reusable conditions are builder scopes` | FR-006 |
| `Scopes(` | FR-006 |
| `cacheKey :=` | FR-005 (the skill's own examples obey Rule 13) |
| `gorm` (any case is already covered by `@vendor_neutrality`) | FR-013 |

## `sql/.claude/skills/models.md` (sql block only)

MUST contain: `autoUpdateTime:false`, `clause.Locking`, `InTransaction`.
MUST NOT contain: `Scopes(`, `ActiveScope`, `reusable query conditions`.

## `out/.claude/skills/entities.md`

MUST contain:

| Phrase | Requirement |
|---|---|
| `**State changes**` | FR-009 |
| `**Business criteria**` | FR-009 |
| `**Atomic decisions**` | FR-009 |
| `An entity is anemic when **any layer**` | FR-009 |
| `no layer ever transitions, classifies or filters` | FR-009 (allowance narrowed) |

## `out/.claude/skills/pkg-logger.md`

MUST contain: `**Field maps are written inline in the call**` (FR-010).

## `out/.claude/skills/architecture.md`

MUST contain:

- `### 12. Every Line Earns Its Place — Inline Single-Use Names`
- `### 13. Port Behaviour, Never Copy Legacy Code`

Both are FR-011.

## `out/.claude/commands/refactor-diff.md` and `{{repo}}/.claude/commands/refactor-diff.md`

Both files MUST contain the following (FR-012, FR-016):

- `Cross-layer pass (mandatory`
- `even when it finds nothing`
- `**Writes**`
- `**Criteria**`
- `**Transactions**`
- `**Thin entities**`
- `**Inline**`
- `**Legacy shapes**`

## Shipped code (FR-014)

Phrases in the "MUST contain" column contain double quotes, so they are asserted with the existing docstring step
`the file "<path>" should contain the text` followed by a `"""` block holding the phrase. The "MUST NOT" phrases have no
quotes and use `should not contain "<phrase>"`.

| File | MUST NOT match / contain | MUST contain |
|---|---|---|
| `out/pkg/http/client.go` | `request := map[string]any` | `"http request failed", map[string]any{` |
| `cache/internal/integration/persistence/memory/item.go` (`--with redis --dir cache`) | `itemCachePrefix` | `"item:"+id` |
| `sqlcache/internal/integration/persistence/item.go` (`--with postgres,redis --dir sqlcache`) | `itemCachePrefix` | `"item:"+id` |
| `sql/internal/integration/persistence/item.go` | `Updates(map[string]any` | `Select("*").Omit("created_at").Updates(model.NewItem(item))` |
| `sql/internal/integration/persistence/model/item.go` | — | `autoCreateTime:false`, `autoUpdateTime:false` |
| `worker/internal/integration/persistence/job_lock.go` (`--entrypoint api,worker --with redis --dir worker`) | `jobLockPrefix`, `jobLockValue` | `"jobs:lock:"+job` |

The code assertions name specific files because no regex can prove that a value is "used only for logging".
`grep -rnE ':= map\[string\]any' templates/` finds exactly one shipped log-only map, in `pkg/http/client.go`, and
that file is asserted directly.

## Generated repository behaviour (FR-014)

The generated scenario in `templates/go/blocks/sql/test/integration/features/items/items_persistence.feature.tmpl`:

```gherkin
  @persistence_update
  Scenario: Updating an item rewrites its row with the entity's own update time
    Given the "items" table contains
      """
      [{"id": "33333333-3333-3333-3333-333333333333", "name": "Before", "description": "Old", "created_at": "2024-01-01T00:00:00Z", "updated_at": "2024-01-01T00:00:00Z"}]
      """
    And the clock is advanced by "30m"
    When I call "PUT" "/v1/items/33333333-3333-3333-3333-333333333333" with the following payload
      """
      {"name": "After", "description": "New"}
      """
    Then the status returned should be 200
    And I save the response field "updated_at" as "updated_at"
    And the db should contain the "items" with the id "33333333-3333-3333-3333-333333333333" column "name" equal to "After"
    And the db should contain the "items" with the id "33333333-3333-3333-3333-333333333333" column "description" equal to "New"
    When I call "GET" "/v1/items/33333333-3333-3333-3333-333333333333"
    Then the status returned should be 200
    And the response should contain the field "updated_at" equal to "{{updated_at}}"
    And the response should contain the field "created_at" equal to "2024-01-01T00:00:00.000Z"
```

Every step already exists in the generated repository's catalog: `the "…" table contains`, `the clock is advanced
by`, `I call … with the following payload`, `I save the response field`, `the db should contain the … column … equal
to`, and `the response should contain the field … equal to`.
