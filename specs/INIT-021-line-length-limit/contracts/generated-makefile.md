# Contract: generated repository — Makefile, .editorconfig and docs

Applies to every generated Go repository, every block/option combination.

## Makefile (`templates/go/base/Makefile.tmpl`)

`.PHONY` contains `wrap-lines` (right after `sort-imports`).

`setup` installs golines after goimports:

```make
setup:
	go install golang.org/x/tools/cmd/goimports@v0.52.0
	go install github.com/segmentio/golines@v0.13.0
	go install github.com/dkorunic/betteralign/cmd/betteralign@v0.16.1
	…
```

`validate` order:

```make
validate:
	$(MAKE) sort-imports
	$(MAKE) wrap-lines
	$(MAKE) fix-struct-alignment
	…
```

New target, placed right after `sort-imports`:

```make
wrap-lines:
	$(GOBIN_DIR)/golines -w -m 150 --base-formatter="$(GOBIN_DIR)/goimports -local $(shell go list -m)" ./cmd ./internal ./pkg ./test
```

Behaviour: rewrites files in place, exits 0 when it could wrap (or leave) every line; lines it cannot split (a single
long string literal) are left as they are and do not fail the target.

## Clean-on-arrival guarantee

For every gated combination: commit the fresh repository, run `make setup` and `make validate` → exit 0 and
`git diff --exit-code` → exit 0.

## `.editorconfig` (`templates/go/base/.editorconfig`, verbatim)

```ini
root = true

[*.go]
indent_style = tab
indent_size = 4
max_line_length = 150
```

## Documentation

- `CLAUDE.md` "Build, run, test":
  - `make setup` row: `installs the tools (goimports, golines, betteralign, deadcode, govulncheck) and downloads modules`
  - new row after `make validate`: `| \`make wrap-lines\` | wraps Go lines longer than 150 characters (golines); a long string literal stays on one line |`
  - `make validate` row: `the full quality gate (imports, line wrapping at 150, alignment, vet, import boundaries, dead code, vulnerabilities, tests, coverage) — must be green before every push`
- `README.md` "Validate": `make validate        # imports, line wrapping (150), struct alignment, vet, import boundaries, dead code, vulnerability check, tests, coverage >= 65%`
- `.claude/skills/makefile.md`: step `### 1b. \`make wrap-lines\`` after step 1 — wraps lines over **150** characters
  with golines (pinned in `make setup`), goimports as base formatter, fixes in place; golines cannot split a long
  string literal — leave it on one line, never extract it into a constant to satisfy the limit; struct tags are
  aligned in columns. The skill's example Makefile gains the same `wrap-lines` target and validate step.
