# Contract: `scripts/lockfiles` (run from the repo root)

```
go run ./scripts/lockfiles [-upgrade] [-govulncheck <path>] [-report <file>]
```

| Flag | Default | Meaning |
|---|---|---|
| `-upgrade` | off | Upgrade direct requires per atom (spec D1/D2) and run govulncheck per atom (D4). |
| `-govulncheck` | `govulncheck` | govulncheck binary. Used only with `-upgrade`. |
| `-report` | empty (none) | Write the Markdown report to this file. Written only on success. |

Make targets:

- `make templates-gomod` → `go run ./scripts/lockfiles`
- `make templates-refresh` → `go run ./scripts/lockfiles -upgrade -govulncheck $(GOBIN_DIR)/govulncheck`, plus
  `-report $(REFRESH_REPORT)` when `REFRESH_REPORT` is set.

Exit status: 0 on success. 1 on any failure, after restoring `templates/go/modules/` and
`templates/go/base/go.mod.tmpl` (D4a). A called vulnerability prints
`atom <key> calls vulnerable code:` followed by the govulncheck output.

Stdout lines (in addition to today's `locked …`, `corrected …`, `verified …`):

- `upgraded <atom>` after an atom's upgrade step
- `held back <module> <version>: <reason>`
- `seed <module> <from> => <to>`
- `vulncheck ok <atom>`

Report format (`-report`):

```markdown
## Template dependency refresh

### Upgraded seeds
| Module | From | To |
|---|---|---|
| github.com/redis/go-redis/v9 | v9.23.0 | v9.24.1 |

### Held back
| Module | Kept | Reason |
|---|---|---|
| example.com/x | v1.2.0 | requires go >= 1.27.0 |
```

Sections with no rows say `None.` instead of a table.
